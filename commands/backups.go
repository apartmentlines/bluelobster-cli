package commands

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/thehunmonkgroup/bluelobster-cli/api"
)

var (
	backupsCmd = &cobra.Command{
		Use:   "backups",
		Short: "Manage account backups",
	}
	backupsListCmd = &cobra.Command{
		Use:   "list",
		Short: "List backups across the account",
		RunE:  listBackups,
	}
	backupsStorageCmd = &cobra.Command{
		Use:   "storage",
		Short: "Show backup storage usage and billing",
		RunE:  getBackupStorageUsage,
	}
	backupsDeleteCmd = &cobra.Command{
		Use:   "delete",
		Short: "Delete a backup",
		RunE:  deleteBackup,
	}
	backupsRestoreCmd = &cobra.Command{
		Use:   "restore",
		Short: "Restore a backup to an instance",
		RunE:  restoreBackup,
	}
	backupsNotesSetCmd = &cobra.Command{
		Use:   "notes set",
		Short: "Update backup notes",
		RunE:  setBackupNotes,
	}
)

func init() {
	addWaitFlags(backupsDeleteCmd.Flags())
	addWaitFlags(backupsRestoreCmd.Flags())

	backupsDeleteCmd.Flags().String("volid", "", "Backup volume ID")
	backupsDeleteCmd.Flags().Bool("yes", false, "Skip interactive confirmation")
	_ = backupsDeleteCmd.MarkFlagRequired("volid")

	backupsRestoreCmd.Flags().String("volid", "", "Backup volume ID")
	backupsRestoreCmd.Flags().String("targetInstanceId", "", "Target instance ID")
	backupsRestoreCmd.Flags().String("newName", "", "Optional new instance name")
	backupsRestoreCmd.Flags().Bool("addRestorePrefix", false, "Add RESTORE prefix to the instance name")
	backupsRestoreCmd.Flags().String("backupSourceName", "", "Source VM name from backup")
	_ = backupsRestoreCmd.MarkFlagRequired("volid")
	_ = backupsRestoreCmd.MarkFlagRequired("targetInstanceId")

	backupsNotesSetCmd.Flags().String("volid", "", "Backup volume ID")
	backupsNotesSetCmd.Flags().String("notes", "", "Notes content")
	_ = backupsNotesSetCmd.MarkFlagRequired("volid")
	_ = backupsNotesSetCmd.MarkFlagRequired("notes")

	backupsCmd.AddCommand(backupsListCmd, backupsStorageCmd, backupsDeleteCmd, backupsRestoreCmd, backupsNotesSetCmd)
	rootCmd.AddCommand(backupsCmd)
}

func listBackups(cmd *cobra.Command, args []string) error {
	response, err := client.ListBackups(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"VolID", "Instance", "Created", "Size", "Notes"})
	for _, backup := range response.Backups {
		t.AppendRow(table.Row{
			backup.VolID,
			firstNonEmpty(backup.InstanceName, backup.VMName, backup.InstanceID, backup.VMUUID),
			backup.CreatedAt,
			firstNonEmpty(backup.SizeHuman, formatBytes(firstNonZero(backup.SizeBytes, backup.Size))),
			backup.Notes,
		})
	}
	t.Render()
	return nil
}

func getBackupStorageUsage(cmd *cobra.Command, args []string) error {
	response, err := client.GetBackupStorageUsage(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	freeTierBytes := firstNonZero(response.FreeTierBytes, response.FreeBytes)
	totalFormatted := firstNonEmpty(response.TotalFormatted, response.TotalHuman, formatBytes(response.TotalBytes))
	freeTierFormatted := firstNonEmpty(response.FreeTierFormatted, response.FreeHuman, formatBytes(freeTierBytes))
	billableFormatted := firstNonEmpty(response.BillableFormatted, response.BillableHuman, formatBytes(response.BillableBytes))
	monthlyCostFormatted := response.MonthlyCostFormatted
	if monthlyCostFormatted == "" {
		monthlyCostFormatted = fmt.Sprintf("$%.2f/mo", float64(response.MonthlyCostCents)/100)
	}
	usagePercent := response.UsagePercent
	if usagePercent == 0 && freeTierBytes > 0 {
		usagePercent = float64(response.TotalBytes) / float64(freeTierBytes) * 100
	}

	printKeyValueTable([]table.Row{
		{"Total Storage", totalFormatted},
		{"Free Tier", freeTierFormatted},
		{"Billable Storage", billableFormatted},
		{"Usage %", fmt.Sprintf("%.1f", usagePercent)},
		{"Backup Count", response.BackupCount},
		{"Monthly Cost", monthlyCostFormatted},
	})
	return nil
}

func deleteBackup(cmd *cobra.Command, args []string) error {
	volid, _ := cmd.Flags().GetString("volid")
	yes, _ := cmd.Flags().GetBool("yes")
	if !yes {
		if err := confirmDestructiveAction(fmt.Sprintf("Delete backup %s", volid)); err != nil {
			return err
		}
	}

	response, err := client.DeleteBackup(cmd.Context(), volid)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	taskID, _ := response["task_id"].(string)
	return maybeWaitForMapTask(cmd, taskID)
}

func restoreBackup(cmd *cobra.Command, args []string) error {
	volid, _ := cmd.Flags().GetString("volid")
	targetInstanceID, _ := cmd.Flags().GetString("targetInstanceId")
	newName, _ := cmd.Flags().GetString("newName")
	addRestorePrefix, _ := cmd.Flags().GetBool("addRestorePrefix")
	backupSourceName, _ := cmd.Flags().GetString("backupSourceName")

	response, err := client.RestoreBackup(cmd.Context(), volid, targetInstanceID, newName, addRestorePrefix, backupSourceName)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	taskID, _ := response["task_id"].(string)
	return maybeWaitForMapTask(cmd, taskID)
}

func setBackupNotes(cmd *cobra.Command, args []string) error {
	volid, _ := cmd.Flags().GetString("volid")
	notes, _ := cmd.Flags().GetString("notes")

	response, err := client.UpdateBackupNotes(cmd.Context(), volid, api.BackupNotesUpdate{Notes: notes})
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func confirmDestructiveAction(action string) error {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	if stat.Mode()&os.ModeCharDevice == 0 {
		return errors.New("refusing destructive action without --yes in non-interactive mode")
	}

	fmt.Printf("%s? [y/N]: ", action)
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(response)) {
	case "y", "yes":
		return nil
	default:
		return errors.New("aborted")
	}
}

func maybeWaitForMapTask(cmd *cobra.Command, taskID string) error {
	if taskID == "" {
		return nil
	}
	wait, _ := cmd.Flags().GetBool("wait")
	if !wait {
		return nil
	}
	pollInterval, _ := cmd.Flags().GetDuration("pollInterval")
	timeout, _ := cmd.Flags().GetDuration("timeout")
	task, err := waitForTask(cmd, taskID, pollInterval, timeout)
	if err != nil {
		return err
	}
	if jsonOutput {
		return printJSON(task)
	}
	fmt.Println()
	printKeyValueTable([]table.Row{
		{"Wait Result", "completed"},
		{"Task ID", task.TaskID},
		{"Status", task.Status},
		{"Message", task.Message},
	})
	return nil
}
