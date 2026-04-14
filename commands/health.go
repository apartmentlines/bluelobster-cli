package commands

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "Check API health",
	RunE:  healthCheck,
}

func init() {
	rootCmd.AddCommand(healthCmd)
}

func healthCheck(cmd *cobra.Command, args []string) error {
	health, err := client.Health(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(health); handled || err != nil {
		return err
	}

	rows := []table.Row{
		{"Status", health.Status},
	}
	if health.Timestamp != "" {
		rows = append(rows, table.Row{"Timestamp", health.Timestamp})
	}
	if health.PostgreSQL != "" {
		rows = append(rows, table.Row{"PostgreSQL", health.PostgreSQL})
	}
	if health.HostsConfigured != 0 {
		rows = append(rows, table.Row{"Hosts Configured", health.HostsConfigured})
	}
	for name, state := range health.Components {
		rows = append(rows, table.Row{"Component " + name, state})
	}
	printKeyValueTable(rows)
	return nil
}
