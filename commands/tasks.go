package commands

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/thehunmonkgroup/bluelobster-cli/api"
)

var (
	tasksCmd = &cobra.Command{
		Use:   "tasks",
		Short: "Inspect asynchronous tasks",
	}
	tasksListCmd = &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		RunE:  listTasks,
	}
	tasksGetCmd = &cobra.Command{
		Use:   "get task_id",
		Short: "Get task details",
		Args:  cobra.ExactArgs(1),
		RunE:  getTask,
	}
	tasksWaitCmd = &cobra.Command{
		Use:   "wait task_id",
		Short: "Wait for a task to reach a terminal status",
		Args:  cobra.ExactArgs(1),
		RunE:  waitTaskCommand,
	}
)

func init() {
	tasksListCmd.Flags().Int("limit", 50, "Maximum number of tasks to return")
	tasksListCmd.Flags().Int("days", 1, "Number of days to look back")
	tasksListCmd.Flags().String("status", "", "Status filter")

	tasksWaitCmd.Flags().Duration("pollInterval", 3*time.Second, "Polling interval")
	tasksWaitCmd.Flags().Duration("timeout", 10*time.Minute, "Maximum wait time")

	tasksCmd.AddCommand(tasksListCmd, tasksGetCmd, tasksWaitCmd)
	rootCmd.AddCommand(tasksCmd)
}

func listTasks(cmd *cobra.Command, args []string) error {
	limit, _ := cmd.Flags().GetInt("limit")
	days, _ := cmd.Flags().GetInt("days")
	status, _ := cmd.Flags().GetString("status")

	response, err := client.ListTasks(cmd.Context(), limit, days, status)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Task ID", "Status", "Operation", "Created", "Updated", "Message"})
	for _, task := range response.Tasks {
		t.AppendRow(table.Row{task.TaskID, task.Status, task.Operation, task.CreatedAt, task.UpdatedAt, task.Message})
	}
	t.Render()
	return nil
}

func getTask(cmd *cobra.Command, args []string) error {
	task, err := client.GetTask(cmd.Context(), args[0])
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(task); handled || err != nil {
		return err
	}

	rows := []table.Row{
		{"Task ID", task.TaskID},
		{"Status", task.Status},
		{"Operation", task.Operation},
		{"Created", task.CreatedAt},
		{"Updated", task.UpdatedAt},
	}
	if task.Message != "" {
		rows = append(rows, table.Row{"Message", task.Message})
	}
	if len(task.Params) > 0 {
		rows = append(rows, table.Row{"Params", fmt.Sprintf("%v", task.Params)})
	}
	printKeyValueTable(rows)
	return nil
}

func waitTaskCommand(cmd *cobra.Command, args []string) error {
	pollInterval, _ := cmd.Flags().GetDuration("pollInterval")
	timeout, _ := cmd.Flags().GetDuration("timeout")
	task, err := waitForTask(cmd, args[0], pollInterval, timeout)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(task); handled || err != nil {
		return err
	}

	rows := []table.Row{
		{"Task ID", task.TaskID},
		{"Status", task.Status},
		{"Operation", task.Operation},
		{"Message", task.Message},
	}
	printKeyValueTable(rows)
	return nil
}

func waitForTask(cmd *cobra.Command, taskID string, pollInterval time.Duration, timeout time.Duration) (*api.Task, error) {
	ctx := cmd.Context()
	deadline := time.Now().Add(timeout)

	for {
		task, err := client.GetTask(ctx, taskID)
		if err != nil {
			return nil, err
		}

		status := strings.ToUpper(strings.TrimSpace(task.Status))
		switch status {
		case "COMPLETED":
			return task, nil
		case "FAILED", "CANCELLED":
			return nil, fmt.Errorf("task %s ended with status %s: %s", taskID, task.Status, task.Message)
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timed out waiting for task %s", taskID)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
