package commands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/thehunmonkgroup/bluelobster-cli/api"
	"gopkg.in/yaml.v3"
)

type launchTemplate struct {
	Region       *string           `yaml:"region"`
	InstanceType *string           `yaml:"instanceType"`
	Username     *string           `yaml:"username"`
	Name         *string           `yaml:"name"`
	SSHKey       *string           `yaml:"sshKey"`
	SSHKeyFile   *string           `yaml:"sshKeyFile"`
	Password     *string           `yaml:"password"`
	TemplateName *string           `yaml:"templateName"`
	ISOURL       *string           `yaml:"isoURL"`
	Metadata     map[string]string `yaml:"metadata"`
}

type launchOptions struct {
	region       string
	instanceType string
	username     string
	name         string
	sshKey       string
	sshKeyFile   string
	password     string
	templateName string
	isoURL       string
	metadata     map[string]string
	templatePath string
}

var (
	instancesCmd = &cobra.Command{
		Use:   "instances",
		Short: "Manage instances",
	}
	instancesListCmd          = &cobra.Command{Use: "list", Short: "List instances", RunE: listInstances}
	instancesInfoCmd          = &cobra.Command{Use: "info instance_id_or_name", Short: "Get instance details", Args: cobra.ExactArgs(1), RunE: infoInstance}
	instancesAvailableCmd     = &cobra.Command{Use: "available", Short: "List available instance types", RunE: listAvailableInstances}
	instancesTemplatesCmd     = &cobra.Command{Use: "templates", Short: "List available VM templates", RunE: listTemplates}
	instancesLaunchCmd        = &cobra.Command{Use: "launch", Short: "Launch a standard instance", RunE: launchInstance}
	instancesDeleteCmd        = &cobra.Command{Use: "delete instance_id_or_name", Short: "Delete an instance", Args: cobra.ExactArgs(1), RunE: deleteInstance}
	instancesRenameCmd        = &cobra.Command{Use: "rename instance_id_or_name", Short: "Rename an instance", Args: cobra.ExactArgs(1), RunE: renameInstance}
	instancesRebootCmd        = &cobra.Command{Use: "reboot instance_id_or_name", Short: "Reboot an instance", Args: cobra.ExactArgs(1), RunE: rebootInstance}
	instancesShutdownCmd      = &cobra.Command{Use: "shutdown instance_id_or_name", Short: "Shutdown an instance", Args: cobra.ExactArgs(1), RunE: shutdownInstance}
	instancesForceShutdownCmd = &cobra.Command{Use: "force-shutdown instance_id_or_name", Short: "Force shutdown an instance", Args: cobra.ExactArgs(1), RunE: forceShutdownInstance}
	instancesPowerOnCmd       = &cobra.Command{Use: "power-on instance_id_or_name", Short: "Power on an instance", Args: cobra.ExactArgs(1), RunE: powerOnInstance}
	instancesPowerCycleCmd    = &cobra.Command{Use: "power-cycle instance_id_or_name", Short: "Power cycle an instance", Args: cobra.ExactArgs(1), RunE: powerCycleInstance}
	instancesStatsCmd         = &cobra.Command{Use: "stats instance_id_or_name", Short: "Get instance statistics", Args: cobra.ExactArgs(1), RunE: statsInstance}
	instancesLogCmd           = &cobra.Command{Use: "log", Short: "Query instance logs", RunE: logInstances}
	instancesConsoleCmd       = &cobra.Command{Use: "console instance_id_or_name", Short: "Get console ticket", Args: cobra.ExactArgs(1), RunE: consoleInstance}
	instancesSSHCmd           = &cobra.Command{Use: "ssh instance_id_or_name", Short: "Launch an SSH session with an instance", Args: cobra.ExactArgs(1), RunE: sshInstance}

	instancesBackupsCmd        = &cobra.Command{Use: "backups", Short: "Manage instance backups"}
	instancesBackupsListCmd    = &cobra.Command{Use: "list instance_id_or_name", Short: "List backups for an instance", Args: cobra.ExactArgs(1), RunE: listInstanceBackups}
	instancesBackupsCreateCmd  = &cobra.Command{Use: "create instance_id_or_name", Short: "Create a backup for an instance", Args: cobra.ExactArgs(1), RunE: createInstanceBackup}
	instancesBackupsRestoreCmd = &cobra.Command{Use: "restore instance_id_or_name", Short: "Restore an instance from a backup", Args: cobra.ExactArgs(1), RunE: restoreInstance}

	instancesFirewallCmd            = &cobra.Command{Use: "firewall", Short: "Manage instance firewall"}
	instancesFirewallGetCmd         = &cobra.Command{Use: "get instance_id_or_name", Short: "Get firewall status", Args: cobra.ExactArgs(1), RunE: getFirewall}
	instancesFirewallSetCmd         = &cobra.Command{Use: "set instance_id_or_name", Short: "Update firewall options", Args: cobra.ExactArgs(1), RunE: setFirewall}
	instancesFirewallRulesCmd       = &cobra.Command{Use: "rules", Short: "Manage firewall rules"}
	instancesFirewallRulesAddCmd    = &cobra.Command{Use: "add instance_id_or_name", Short: "Add firewall rule", Args: cobra.ExactArgs(1), RunE: addFirewallRule}
	instancesFirewallRulesGetCmd    = &cobra.Command{Use: "get instance_id_or_name pos", Short: "Get firewall rule", Args: cobra.ExactArgs(2), RunE: getFirewallRule}
	instancesFirewallRulesDeleteCmd = &cobra.Command{Use: "delete instance_id_or_name pos", Short: "Delete firewall rule", Args: cobra.ExactArgs(2), RunE: deleteFirewallRule}

	instancesIPsCmd        = &cobra.Command{Use: "ips", Short: "Manage instance IPs"}
	instancesIPsListCmd    = &cobra.Command{Use: "list instance_id_or_name", Short: "List instance IPs", Args: cobra.ExactArgs(1), RunE: listInstanceIPs}
	instancesIPsAssignCmd  = &cobra.Command{Use: "assign instance_id_or_name", Short: "Assign an additional IP", Args: cobra.ExactArgs(1), RunE: assignInstanceIP}
	instancesIPsReleaseCmd = &cobra.Command{Use: "release instance_id_or_name ip_address", Short: "Release an IP", Args: cobra.ExactArgs(2), RunE: releaseInstanceIP}

	instancesBackupScheduleCmd       = &cobra.Command{Use: "backup-schedule", Short: "Manage backup schedules"}
	instancesBackupScheduleGetCmd    = &cobra.Command{Use: "get instance_id_or_name", Short: "Get backup schedule", Args: cobra.ExactArgs(1), RunE: getBackupSchedule}
	instancesBackupScheduleSetCmd    = &cobra.Command{Use: "set instance_id_or_name", Short: "Set backup schedule", Args: cobra.ExactArgs(1), RunE: setBackupSchedule}
	instancesBackupScheduleDeleteCmd = &cobra.Command{Use: "delete instance_id_or_name", Short: "Delete backup schedule", Args: cobra.ExactArgs(1), RunE: deleteBackupSchedule}
)

func init() {
	addWaitFlags(instancesLaunchCmd.Flags())
	addWaitFlags(instancesDeleteCmd.Flags())
	addWaitFlags(instancesShutdownCmd.Flags())
	addWaitFlags(instancesForceShutdownCmd.Flags())
	addWaitFlags(instancesPowerOnCmd.Flags())
	addWaitFlags(instancesPowerCycleCmd.Flags())
	addWaitFlags(instancesBackupsCreateCmd.Flags())
	addWaitFlags(instancesBackupsRestoreCmd.Flags())

	instancesLaunchCmd.Flags().String("region", "", "Region where the instance will be deployed")
	instancesLaunchCmd.Flags().String("instanceType", "", "Instance type")
	instancesLaunchCmd.Flags().String("username", "", "Username for the instance")
	instancesLaunchCmd.Flags().String("name", "", "Custom instance name")
	instancesLaunchCmd.Flags().String("sshKey", "", "SSH public key content")
	instancesLaunchCmd.Flags().String("sshKeyFile", "", "Path to an SSH public key file")
	instancesLaunchCmd.Flags().String("password", "", "Password for the instance")
	instancesLaunchCmd.Flags().String("template", "", "Launch template name from the template directory")
	instancesLaunchCmd.Flags().String("templateName", "", "Template name")
	instancesLaunchCmd.Flags().String("isoURL", "", "URL to an ISO image")
	instancesLaunchCmd.Flags().StringArray("metadata", nil, "Metadata in key=value form")

	instancesBackupsRestoreCmd.Flags().String("backupVolid", "", "Backup volume ID to restore from")
	_ = instancesBackupsRestoreCmd.MarkFlagRequired("backupVolid")

	instancesRenameCmd.Flags().String("name", "", "New instance display name")
	_ = instancesRenameCmd.MarkFlagRequired("name")

	instancesSSHCmd.Flags().String("bin", "ssh", "Name of SSH client executable")
	instancesSSHCmd.Flags().String("sshUser", "", "SSH user account to use for login")
	instancesSSHCmd.Flags().String("extraFlags", "", "Extra flags to pass to the SSH client")

	instancesLogCmd.Flags().String("startTime", "", "Start time in RFC3339 format")
	instancesLogCmd.Flags().String("endTime", "", "End time in RFC3339 format")
	_ = instancesLogCmd.MarkFlagRequired("startTime")
	_ = instancesLogCmd.MarkFlagRequired("endTime")

	instancesFirewallSetCmd.Flags().Bool("enable", false, "Enable firewall")
	instancesFirewallSetCmd.Flags().Bool("disable", false, "Disable firewall")
	instancesFirewallSetCmd.Flags().String("policyIn", "", "Inbound policy ACCEPT or DROP")
	instancesFirewallSetCmd.Flags().String("policyOut", "", "Outbound policy ACCEPT or DROP")

	instancesFirewallRulesAddCmd.Flags().String("type", "", "Rule direction: in or out")
	instancesFirewallRulesAddCmd.Flags().String("action", "", "Action: ACCEPT, DROP, or REJECT")
	instancesFirewallRulesAddCmd.Flags().String("source", "", "Source IP/CIDR")
	instancesFirewallRulesAddCmd.Flags().String("dest", "", "Destination IP/CIDR")
	instancesFirewallRulesAddCmd.Flags().String("proto", "", "Protocol")
	instancesFirewallRulesAddCmd.Flags().String("dport", "", "Destination port or range")
	instancesFirewallRulesAddCmd.Flags().String("sport", "", "Source port or range")
	instancesFirewallRulesAddCmd.Flags().String("comment", "", "Rule comment")
	instancesFirewallRulesAddCmd.Flags().Bool("enable", false, "Enable rule")
	instancesFirewallRulesAddCmd.Flags().Bool("disable", false, "Disable rule")
	_ = instancesFirewallRulesAddCmd.MarkFlagRequired("type")
	_ = instancesFirewallRulesAddCmd.MarkFlagRequired("action")

	instancesBackupScheduleSetCmd.Flags().String("frequency", "", "Schedule frequency: daily, weekly, monthly")
	instancesBackupScheduleSetCmd.Flags().Int("hourUTC", -1, "Hour in UTC (0-23)")
	instancesBackupScheduleSetCmd.Flags().Int("dayOfWeek", -1, "Day of week (0-6)")
	instancesBackupScheduleSetCmd.Flags().Int("dayOfMonth", -1, "Day of month (1-31)")
	_ = instancesBackupScheduleSetCmd.MarkFlagRequired("frequency")
	_ = instancesBackupScheduleSetCmd.MarkFlagRequired("hourUTC")

	instancesCmd.AddCommand(
		instancesListCmd,
		instancesInfoCmd,
		instancesAvailableCmd,
		instancesTemplatesCmd,
		instancesLaunchCmd,
		instancesDeleteCmd,
		instancesRenameCmd,
		instancesRebootCmd,
		instancesShutdownCmd,
		instancesForceShutdownCmd,
		instancesPowerOnCmd,
		instancesPowerCycleCmd,
		instancesStatsCmd,
		instancesLogCmd,
		instancesConsoleCmd,
		instancesSSHCmd,
	)

	instancesBackupsCmd.AddCommand(instancesBackupsListCmd, instancesBackupsCreateCmd, instancesBackupsRestoreCmd)
	instancesFirewallRulesCmd.AddCommand(instancesFirewallRulesAddCmd, instancesFirewallRulesGetCmd, instancesFirewallRulesDeleteCmd)
	instancesFirewallCmd.AddCommand(instancesFirewallGetCmd, instancesFirewallSetCmd, instancesFirewallRulesCmd)
	instancesIPsCmd.AddCommand(instancesIPsListCmd, instancesIPsAssignCmd, instancesIPsReleaseCmd)
	instancesBackupScheduleCmd.AddCommand(instancesBackupScheduleGetCmd, instancesBackupScheduleSetCmd, instancesBackupScheduleDeleteCmd)
	instancesCmd.AddCommand(instancesBackupsCmd, instancesFirewallCmd, instancesIPsCmd, instancesBackupScheduleCmd)
	rootCmd.AddCommand(instancesCmd)
}

func addWaitFlags(flags *pflag.FlagSet) {
	flags.Bool("wait", false, "Wait for asynchronous completion when a task is returned")
	flags.Duration("pollInterval", 3*time.Second, "Polling interval when waiting")
	flags.Duration("timeout", 10*time.Minute, "Maximum wait duration")
}

func listInstances(cmd *cobra.Command, args []string) error {
	instances, err := client.ListInstances(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(instances); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"ID", "Name", "Region", "IP", "Type", "CPU", "RAM", "Storage", "GPU", "Power", "Created"})
	for _, instance := range instances {
		t.AppendRow(table.Row{
			instance.UUID,
			instance.Name,
			instance.Region,
			instance.IPAddress,
			instance.InstanceType,
			instance.CPUCores,
			instance.Memory,
			instance.Storage,
			formatGPU(instance.GPUCount, instance.GPUModel),
			instance.PowerStatus,
			instance.CreatedAt,
		})
	}
	t.Render()
	return nil
}

func infoInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	instance, err := client.GetInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(instance); handled || err != nil {
		return err
	}

	rows := []table.Row{
		{"ID", instance.UUID},
		{"Name", instance.Name},
		{"Host", instance.HostID},
		{"Region", instance.Region},
		{"IP Address", instance.IPAddress},
		{"Internal IP", instance.InternalIP},
		{"Power", instance.PowerStatus},
		{"CPU Cores", instance.CPUCores},
		{"Memory (GB)", instance.Memory},
		{"Storage (GB)", instance.Storage},
		{"GPU", formatGPU(instance.GPUCount, instance.GPUModel)},
		{"Instance Type", instance.InstanceType},
		{"Price / hr", formatPriceCentsPerHour(instance.PriceCentsPerHour)},
		{"Access Type", instance.AccessType},
		{"Template", firstNonEmpty(instance.TemplateDisplayName, instance.TemplateName)},
		{"OS Type", instance.OSType},
		{"Username", instance.VMUsername},
		{"Team ID", instance.TeamID},
		{"Team Name", instance.TeamName},
		{"Created", instance.CreatedAt},
	}
	if metadata := formatMetadata(instance.Metadata); metadata != "" {
		rows = append(rows, table.Row{"Metadata", metadata})
	}
	printKeyValueTable(rows)
	return nil
}

func listAvailableInstances(cmd *cobra.Command, args []string) error {
	response, err := client.GetAvailableInstances(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"ID", "Type", "Description", "GPU", "vCPU", "RAM", "Storage", "Price/hr", "Regions"})
	for _, item := range response.Data {
		regions := make([]string, 0, len(item.RegionsWithCapacityAvailable))
		for _, region := range item.RegionsWithCapacityAvailable {
			regions = append(regions, region.Name)
		}
		t.AppendRow(table.Row{
			item.ID,
			item.InstanceType.Name,
			item.InstanceType.Description,
			firstNonEmpty(item.InstanceType.GPUDescription, item.InstanceType.Specs.GPUModel.String()),
			item.InstanceType.Specs.VCPUs,
			item.InstanceType.Specs.MemoryGiB,
			item.InstanceType.Specs.StorageGiB,
			fmt.Sprintf("$%.2f", float64(item.InstanceType.PriceCentsPerHour)/100),
			strings.Join(regions, ", "),
		})
	}
	t.Render()
	return nil
}

func listTemplates(cmd *cobra.Command, args []string) error {
	response, err := client.ListTemplates(cmd.Context())
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Name", "Display Name", "OS", "VMID", "NVIDIA"})
	for _, template := range response.Templates {
		t.AppendRow(table.Row{
			template.Name,
			template.DisplayName,
			template.OSType,
			template.VMID,
			template.HasNVIDIA,
		})
	}
	t.Render()
	return nil
}

func launchInstance(cmd *cobra.Command, args []string) error {
	options, err := resolveLaunchOptions(cmd)
	if err != nil {
		return err
	}
	if strings.TrimSpace(options.region) == "" {
		return errors.New("region is required")
	}
	if strings.TrimSpace(options.instanceType) == "" {
		return errors.New("instanceType is required")
	}
	if strings.TrimSpace(options.username) == "" {
		return errors.New("username is required")
	}

	sshKey, err := resolveSSHKeyValues(options.sshKey, options.sshKeyFile)
	if err != nil {
		return err
	}
	if options.templateName != "" && options.isoURL != "" {
		return errors.New("--templateName and --isoURL are mutually exclusive")
	}

	request := api.LaunchInstanceRequest{}
	request.Region = options.region
	request.InstanceType = options.instanceType
	request.Username = options.username
	request.Name = options.name
	request.Password = options.password
	request.TemplateName = options.templateName
	request.ISOURL = options.isoURL
	request.SSHKey = sshKey
	if len(options.metadata) > 0 {
		request.Metadata = options.metadata
	}

	response, err := client.LaunchInstance(cmd.Context(), request)
	if err != nil {
		return err
	}
	return renderLaunchResponse(cmd, response)
}

func restoreInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	backupVolid, _ := cmd.Flags().GetString("backupVolid")

	response, err := client.RestoreInstance(cmd.Context(), instanceID, api.InstanceRestoreRequest{BackupVolID: backupVolid})
	if err != nil {
		return err
	}
	return renderActionMapResponse(cmd, response)
}

func deleteInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.DeleteInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func renameInstance(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	if err := validateInstanceName(name); err != nil {
		return err
	}

	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.RenameInstance(cmd.Context(), instanceID, api.RenameInstanceRequest{Name: name})
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func rebootInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.RebootInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func shutdownInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.ShutdownInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func forceShutdownInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.ForceShutdownInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func powerOnInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.PowerOnInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func powerCycleInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.PowerCycleInstance(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func statsInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	stats, err := client.GetInstanceStats(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(stats); handled || err != nil {
		return err
	}

	rows := []table.Row{
		{"Instance ID", stats.InstanceID},
		{"Status", stats.Status},
		{"CPU Usage %", stats.CPU.UsagePercent},
	}
	rows = append(rows,
		table.Row{"Memory Used", formatBytes(stats.Memory.UsedBytes)},
		table.Row{"Memory Total", formatBytes(stats.Memory.TotalBytes)},
		table.Row{"Memory Usage %", stats.Memory.UsagePercent},
		table.Row{"Disk Read/s", formatBytes(stats.Disk.ReadBytesSec)},
		table.Row{"Disk Write/s", formatBytes(stats.Disk.WriteBytesSec)},
		table.Row{"Network In/s", formatBytes(stats.Network.InBytesSec)},
		table.Row{"Network Out/s", formatBytes(stats.Network.OutBytesSec)},
		table.Row{"Uptime (s)", stats.UptimeSeconds},
	)
	printKeyValueTable(rows)
	return nil
}

func logInstances(cmd *cobra.Command, args []string) error {
	startTime, _ := cmd.Flags().GetString("startTime")
	endTime, _ := cmd.Flags().GetString("endTime")

	start, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		return fmt.Errorf("invalid --startTime: %w", err)
	}
	end, err := time.Parse(time.RFC3339, endTime)
	if err != nil {
		return fmt.Errorf("invalid --endTime: %w", err)
	}
	if !start.Before(end) {
		return errors.New("startTime must be before endTime")
	}
	if end.Sub(start) > 90*24*time.Hour {
		return errors.New("maximum time range is 90 days")
	}

	response, err := client.GetInstanceLog(cmd.Context(), api.InstanceLogRequest{StartTime: startTime, EndTime: endTime})
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"UUID", "Created", "Status", "Host", "IP", "CPU", "RAM", "Disk", "GPUs", "Updated"})
	for _, item := range response.Instances {
		t.AppendRow(table.Row{item.UUID, item.CreatedTime, item.Status, item.ProxmoxHost, item.IPAddress, item.CPUCores, item.MemoryGB, item.DiskGB, item.GPUCount, item.LastUpdated})
	}
	t.Render()
	return nil
}

func consoleInstance(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.GetConsoleTicket(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	printKeyValueTable([]table.Row{
		{"Instance ID", response.InstanceID},
		{"Host", response.Host},
		{"Port", response.Port},
		{"Node", response.Node},
		{"Type", response.Type},
		{"Ticket", response.Ticket},
		{"WebSocket URL", response.WebSocketURL},
	})
	return nil
}

func sshInstance(cmd *cobra.Command, args []string) error {
	commandDebugf("preparing ssh session for instance target=%s", args[0])

	instance, err := resolveInstanceByTarget(cmd, args[0])
	if err != nil {
		return err
	}

	address := normalizeSSHAddress(instance.IPAddress)
	if address == "" {
		return errors.New("instance does not have a public IP address")
	}

	flags := cmd.Flags()
	bin, err := flags.GetString("bin")
	if err != nil {
		return err
	}
	user, err := flags.GetString("sshUser")
	if err != nil {
		return err
	}
	extraFlags, err := flags.GetString("extraFlags")
	if err != nil {
		return err
	}

	bin = strings.TrimSpace(bin)
	if bin == "" {
		return errors.New("ssh client executable cannot be empty")
	}
	user = strings.TrimSpace(resolveSSHUser(cmd, user))
	if user == "" {
		return errors.New("ssh user cannot be empty")
	}

	argv := append(strings.Fields(extraFlags), fmt.Sprintf("%s@%s", user, address))
	commandDebugf("launching ssh bin=%q user=%q destination=%q extra_arg_count=%d", bin, user, address, len(argv)-1)

	sshCmd := exec.CommandContext(cmd.Context(), bin, argv...)
	sshCmd.Stdin = os.Stdin
	sshCmd.Stdout = os.Stdout
	sshCmd.Stderr = os.Stderr

	return sshCmd.Run()
}

func listInstanceBackups(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.ListInstanceBackups(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"VolID", "Created", "Size", "Format", "Notes"})
	for _, backup := range response.Backups {
		t.AppendRow(table.Row{
			backup.VolID,
			backup.CreatedAt,
			firstNonEmpty(backup.SizeHuman, formatBytes(backup.SizeBytes)),
			backup.Format,
			backup.Notes,
		})
	}
	t.Render()
	return nil
}

func createInstanceBackup(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.CreateInstanceBackup(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	return renderActionResponse(cmd, response)
}

func getFirewall(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.GetFirewall(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	printKeyValueTable([]table.Row{
		{"Enabled", response.Enabled},
		{"Policy In", response.PolicyIn},
		{"Policy Out", response.PolicyOut},
	})
	if len(response.Rules) > 0 {
		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"Pos", "Type", "Action", "Proto", "DPort", "Source", "Comment", "Enabled"})
		for _, rule := range response.Rules {
			enabled := ""
			if rule.Enable != nil {
				enabled = fmt.Sprintf("%d", *rule.Enable)
			}
			t.AppendRow(table.Row{rule.Pos, rule.Type, rule.Action, rule.Proto, rule.DPort, rule.Source, rule.Comment, enabled})
		}
		t.Render()
	}
	return nil
}

func setFirewall(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	enable, _ := cmd.Flags().GetBool("enable")
	disable, _ := cmd.Flags().GetBool("disable")
	if enable && disable {
		return errors.New("--enable and --disable are mutually exclusive")
	}

	request := api.FirewallOptions{}
	changed := false
	if enable || disable {
		value := enable
		request.Enable = &value
		if disable {
			value = false
			request.Enable = &value
		}
		changed = true
	}
	request.PolicyIn, _ = cmd.Flags().GetString("policyIn")
	request.PolicyOut, _ = cmd.Flags().GetString("policyOut")
	if request.PolicyIn != "" {
		if err := validateEnum("policyIn", request.PolicyIn, "ACCEPT", "DROP"); err != nil {
			return err
		}
		changed = true
	}
	if request.PolicyOut != "" {
		if err := validateEnum("policyOut", request.PolicyOut, "ACCEPT", "DROP"); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return errors.New("at least one firewall option must be provided")
	}

	response, err := client.UpdateFirewall(cmd.Context(), instanceID, request)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func addFirewallRule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	enable, _ := cmd.Flags().GetBool("enable")
	disable, _ := cmd.Flags().GetBool("disable")
	if enable && disable {
		return errors.New("--enable and --disable are mutually exclusive")
	}

	ruleType, _ := cmd.Flags().GetString("type")
	action, _ := cmd.Flags().GetString("action")
	if err := validateEnum("type", ruleType, "in", "out"); err != nil {
		return err
	}
	if err := validateEnum("action", action, "ACCEPT", "DROP", "REJECT"); err != nil {
		return err
	}

	request := api.FirewallRule{
		Type:    ruleType,
		Action:  action,
		Source:  getStringFlag(cmd, "source"),
		Dest:    getStringFlag(cmd, "dest"),
		Proto:   getStringFlag(cmd, "proto"),
		DPort:   getStringFlag(cmd, "dport"),
		SPort:   getStringFlag(cmd, "sport"),
		Comment: getStringFlag(cmd, "comment"),
	}
	if enable || disable {
		value := 1
		if disable {
			value = 0
		}
		request.Enable = &value
	}

	response, err := client.AddFirewallRule(cmd.Context(), instanceID, request)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func getFirewallRule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	pos, err := parseNonNegativeInt(args[1], "pos")
	if err != nil {
		return err
	}

	response, err := client.GetFirewallRule(cmd.Context(), instanceID, pos)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printKeyValueTable([]table.Row{
		{"Pos", response.Pos},
		{"Type", response.Type},
		{"Action", response.Action},
		{"Source", response.Source},
		{"Dest", response.Dest},
		{"Proto", response.Proto},
		{"DPort", response.DPort},
		{"SPort", response.SPort},
		{"Comment", response.Comment},
		{"Enable", derefInt(response.Enable)},
	})
	return nil
}

func deleteFirewallRule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	pos, err := parseNonNegativeInt(args[1], "pos")
	if err != nil {
		return err
	}

	response, err := client.DeleteFirewallRule(cmd.Context(), instanceID, pos)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func listInstanceIPs(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	ips, raw, err := client.ListInstanceIPs(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if jsonOutput {
		if len(raw) > 0 {
			var payload interface{}
			if err := json.Unmarshal(raw, &payload); err != nil {
				return err
			}
			return printJSON(payload)
		}
		return printJSON(ips)
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"IP", "Internal IP", "Interface", "Primary", "Bridge", "MAC", "Assigned"})
	for _, ip := range ips {
		t.AppendRow(table.Row{
			firstNonEmpty(ip.IPAddress, ip.InternalIP),
			ip.InternalIP,
			ip.InterfaceName,
			ip.IsPrimary,
			ip.Bridge,
			ip.MACAddress,
			ip.AssignedAt,
		})
	}
	t.Render()

	if len(ips) == 0 && len(raw) > 0 {
		return errors.New("instance IP response did not include any recognizable IP entries; rerun with --json or --debug to inspect the payload")
	}
	return nil
}

func assignInstanceIP(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.AssignInstanceIP(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func releaseInstanceIP(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.ReleaseInstanceIP(cmd.Context(), instanceID, args[1])
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func getBackupSchedule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.GetBackupSchedule(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func setBackupSchedule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	frequency, _ := cmd.Flags().GetString("frequency")
	hourUTC, _ := cmd.Flags().GetInt("hourUTC")
	dayOfWeek, _ := cmd.Flags().GetInt("dayOfWeek")
	dayOfMonth, _ := cmd.Flags().GetInt("dayOfMonth")

	frequency = strings.ToLower(strings.TrimSpace(frequency))
	if err := validateEnum("frequency", frequency, "daily", "weekly", "monthly"); err != nil {
		return err
	}
	if hourUTC < 0 || hourUTC > 23 {
		return errors.New("hourUTC must be between 0 and 23")
	}

	request := api.BackupScheduleCreate{
		Frequency: frequency,
		HourUTC:   hourUTC,
	}

	switch frequency {
	case "daily":
		if dayOfWeek != -1 || dayOfMonth != -1 {
			return errors.New("daily schedules do not accept dayOfWeek or dayOfMonth")
		}
	case "weekly":
		if dayOfWeek < 0 || dayOfWeek > 6 {
			return errors.New("weekly schedules require dayOfWeek between 0 and 6")
		}
		if dayOfMonth != -1 {
			return errors.New("weekly schedules do not accept dayOfMonth")
		}
		request.DayOfWeek = &dayOfWeek
	case "monthly":
		if dayOfMonth < 1 || dayOfMonth > 31 {
			return errors.New("monthly schedules require dayOfMonth between 1 and 31")
		}
		if dayOfWeek != -1 {
			return errors.New("monthly schedules do not accept dayOfWeek")
		}
		request.DayOfMonth = &dayOfMonth
	}

	response, err := client.SetBackupSchedule(cmd.Context(), instanceID, request)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func deleteBackupSchedule(cmd *cobra.Command, args []string) error {
	instanceID, err := resolveInstanceIDByTarget(cmd, args[0])
	if err != nil {
		return err
	}
	response, err := client.DeleteBackupSchedule(cmd.Context(), instanceID)
	if err != nil {
		return err
	}
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	return nil
}

func parseMetadataFlags(flags *pflag.FlagSet) (map[string]string, error) {
	values, err := flags.GetStringArray("metadata")
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, nil
	}

	metadata := make(map[string]string, len(values))
	for _, value := range values {
		parts := strings.SplitN(value, "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, fmt.Errorf("invalid metadata %q: expected key=value", value)
		}
		metadata[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return metadata, nil
}

func resolveLaunchOptions(cmd *cobra.Command) (launchOptions, error) {
	flags := cmd.Flags()

	options := launchOptions{}
	templateName, err := flags.GetString("template")
	if err != nil {
		return launchOptions{}, err
	}
	if templateName != "" {
		template, templatePath, err := loadLaunchTemplate(templateName)
		if err != nil {
			return launchOptions{}, err
		}
		options.templatePath = templatePath
		if err := applyLaunchTemplate(&options, template, filepath.Dir(templatePath)); err != nil {
			return launchOptions{}, err
		}
	}

	if err := applyLaunchFlagOverrides(flags, &options); err != nil {
		return launchOptions{}, err
	}

	return options, nil
}

func loadLaunchTemplate(name string) (launchTemplate, string, error) {
	resolvedName, err := validateTemplateName(name)
	if err != nil {
		return launchTemplate{}, "", err
	}

	dir, err := resolveTemplateDir(templateDir)
	if err != nil {
		return launchTemplate{}, "", err
	}

	templatePath := filepath.Join(dir, resolvedName+".yml")
	raw, err := os.ReadFile(templatePath)
	if err != nil {
		return launchTemplate{}, "", err
	}

	var template launchTemplate
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&template); err != nil {
		return launchTemplate{}, "", fmt.Errorf("invalid launch template %q: %w", resolvedName, err)
	}

	return template, templatePath, nil
}

func validateTemplateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("template name cannot be empty")
	}
	if strings.ContainsAny(name, `/\`) {
		return "", errors.New("template name must not include path separators")
	}
	if filepath.Ext(name) != "" {
		return "", errors.New("template name must not include a file extension")
	}

	return name, nil
}

func applyLaunchTemplate(options *launchOptions, template launchTemplate, templateDir string) error {
	if template.Region != nil {
		options.region = *template.Region
	}
	if template.InstanceType != nil {
		options.instanceType = *template.InstanceType
	}
	if template.Username != nil {
		options.username = *template.Username
	}
	if template.Name != nil {
		options.name = *template.Name
	}
	if template.SSHKey != nil {
		options.sshKey = *template.SSHKey
	}
	if template.SSHKeyFile != nil {
		resolvedPath, err := resolveTemplateRelativePath(templateDir, *template.SSHKeyFile)
		if err != nil {
			return err
		}
		options.sshKeyFile = resolvedPath
	}
	if template.Password != nil {
		options.password = *template.Password
	}
	if template.TemplateName != nil {
		options.templateName = *template.TemplateName
	}
	if template.ISOURL != nil {
		options.isoURL = *template.ISOURL
	}
	if template.Metadata != nil {
		options.metadata = mapsClone(template.Metadata)
	}

	return nil
}

func applyLaunchFlagOverrides(flags *pflag.FlagSet, options *launchOptions) error {
	if flags.Changed("region") {
		value, err := flags.GetString("region")
		if err != nil {
			return err
		}
		options.region = value
	}
	if flags.Changed("instanceType") {
		value, err := flags.GetString("instanceType")
		if err != nil {
			return err
		}
		options.instanceType = value
	}
	if flags.Changed("username") {
		value, err := flags.GetString("username")
		if err != nil {
			return err
		}
		options.username = value
	}
	if flags.Changed("name") {
		value, err := flags.GetString("name")
		if err != nil {
			return err
		}
		options.name = value
	}
	if flags.Changed("sshKey") {
		value, err := flags.GetString("sshKey")
		if err != nil {
			return err
		}
		options.sshKey = value
	}
	if flags.Changed("sshKeyFile") {
		value, err := flags.GetString("sshKeyFile")
		if err != nil {
			return err
		}
		options.sshKeyFile = value
	}
	if flags.Changed("password") {
		value, err := flags.GetString("password")
		if err != nil {
			return err
		}
		options.password = value
	}
	if flags.Changed("templateName") {
		value, err := flags.GetString("templateName")
		if err != nil {
			return err
		}
		options.templateName = value
	}
	if flags.Changed("isoURL") {
		value, err := flags.GetString("isoURL")
		if err != nil {
			return err
		}
		options.isoURL = value
	}
	if flags.Changed("metadata") {
		metadata, err := parseMetadataFlags(flags)
		if err != nil {
			return err
		}
		options.metadata = metadata
	}

	return nil
}

func resolveSSHKeyValues(sshKey string, sshKeyFile string) (string, error) {
	if sshKey != "" && sshKeyFile != "" {
		return "", errors.New("--sshKey and --sshKeyFile are mutually exclusive")
	}
	if sshKeyFile != "" {
		resolvedPath, err := expandPath(sshKeyFile)
		if err != nil {
			return "", err
		}
		data, err := os.ReadFile(resolvedPath)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(data)), nil
	}
	return strings.TrimSpace(sshKey), nil
}

func resolveTemplateRelativePath(templateDir string, value string) (string, error) {
	value, err := expandPath(value)
	if err != nil {
		return "", err
	}
	if value == "" || filepath.IsAbs(value) {
		return value, nil
	}

	return filepath.Join(templateDir, value), nil
}

func expandPath(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}

	if value == "~" || strings.HasPrefix(value, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if value == "~" {
			value = homeDir
		} else {
			value = filepath.Join(homeDir, value[2:])
		}
	}

	return os.ExpandEnv(value), nil
}

func mapsClone(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}

	cloned := make(map[string]string, len(values))
	for key, value := range values {
		cloned[key] = value
	}

	return cloned
}

func resolveInstanceByTarget(cmd *cobra.Command, target string) (*api.VMInstance, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, errors.New("instance target cannot be empty")
	}

	instances, err := client.ListInstances(cmd.Context())
	if err != nil {
		return nil, err
	}

	for i := range instances {
		if instances[i].UUID == target {
			commandDebugf("resolved instance target=%q as instance id", target)
			return &instances[i], nil
		}
	}

	matches := make([]*api.VMInstance, 0, 1)
	for i := range instances {
		if strings.TrimSpace(instances[i].Name) == target {
			matches = append(matches, &instances[i])
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no instance found matching %q; use `bluelobster-cli instances list` to find the instance ID or exact name", target)
	case 1:
		commandDebugf("resolved instance target=%q as instance name id=%s", target, matches[0].UUID)
		return matches[0], nil
	default:
		return nil, fmt.Errorf("multiple instances share the name %q; use `bluelobster-cli instances list` and retry with the instance ID", target)
	}
}

func resolveInstanceIDByTarget(cmd *cobra.Command, target string) (string, error) {
	instance, err := resolveInstanceByTarget(cmd, target)
	if err != nil {
		return "", err
	}
	return instance.UUID, nil
}

func resolveSSHUser(cmd *cobra.Command, flagValue string) string {
	if cmd != nil && cmd.Flags().Changed("sshUser") {
		return flagValue
	}

	return viper.GetString("sshUser")
}

func normalizeSSHAddress(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if slash := strings.Index(value, "/"); slash >= 0 {
		return strings.TrimSpace(value[:slash])
	}
	return value
}

func validateInstanceName(name string) error {
	name = strings.TrimSpace(name)
	if len(name) < 3 || len(name) > 64 {
		return errors.New("name must be between 3 and 64 characters")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(name) {
		return errors.New("name must contain only alphanumeric characters, hyphens, or underscores")
	}
	return nil
}

func renderLaunchResponse(cmd *cobra.Command, response *api.LaunchResponse) error {
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	if response == nil {
		return errors.New("launch response was empty")
	}
	if len(response.InstanceIDs) == 0 && response.TaskID == "" && response.AssignedIP == "" && response.Status == "" && response.Timestamp == "" {
		return errors.New("launch completed but the API response did not include any recognizable launch fields; rerun with --json or --debug to inspect the payload")
	}

	printKeyValueTable([]table.Row{
		{"Instance IDs", strings.Join(response.InstanceIDs, ", ")},
		{"Task ID", response.TaskID},
		{"Assigned IP", response.AssignedIP},
		{"Status", response.Status},
		{"Timestamp", response.Timestamp},
	})

	return maybeWaitForTask(cmd, response.TaskID)
}

func renderActionResponse(cmd *cobra.Command, response *api.ActionResponse) error {
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}

	rows := make([]table.Row, 0, 7)
	if response.Status != "" {
		rows = append(rows, table.Row{"Status", response.Status})
	}
	if response.Message != "" {
		rows = append(rows, table.Row{"Message", response.Message})
	}
	if response.TaskID != "" {
		rows = append(rows, table.Row{"Task ID", response.TaskID})
	}
	if response.InstanceID != "" {
		rows = append(rows, table.Row{"Instance ID", response.InstanceID})
	}
	if response.Host != "" {
		rows = append(rows, table.Row{"Host", response.Host})
	}
	if response.DurationMS != 0 {
		rows = append(rows, table.Row{"Duration (ms)", response.DurationMS})
	}
	if response.NewName != "" {
		rows = append(rows, table.Row{"New Name", response.NewName})
	}
	printKeyValueTable(rows)

	return maybeWaitForTask(cmd, response.TaskID)
}

func renderActionMapResponse(cmd *cobra.Command, response map[string]interface{}) error {
	if handled, err := maybePrintJSON(response); handled || err != nil {
		return err
	}
	printMapAsTable(response)
	taskID, _ := response["task_id"].(string)
	return maybeWaitForMapTask(cmd, taskID)
}

func maybeWaitForTask(cmd *cobra.Command, taskID string) error {
	if strings.TrimSpace(taskID) == "" {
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
	printKeyValueTable([]table.Row{{"Wait Result", "completed"}, {"Task ID", task.TaskID}, {"Status", task.Status}, {"Message", task.Message}})
	return nil
}

func validateEnum(name string, value string, allowed ...string) error {
	normalized := strings.TrimSpace(value)
	for _, candidate := range allowed {
		if strings.EqualFold(normalized, candidate) {
			return nil
		}
	}
	sort.Strings(allowed)
	return fmt.Errorf("%s must be one of %s", name, strings.Join(allowed, ", "))
}

func parseNonNegativeInt(value string, name string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q", name, value)
	}
	if parsed < 0 {
		return 0, fmt.Errorf("%s cannot be negative", name)
	}
	return parsed, nil
}

func getStringFlag(cmd *cobra.Command, name string) string {
	value, _ := cmd.Flags().GetString(name)
	return value
}

func formatGPU(count int, model string) string {
	if count <= 0 {
		return "0"
	}
	if model == "" {
		return fmt.Sprintf("%d", count)
	}
	return fmt.Sprintf("%s x%d", model, count)
}

func derefInt(value *int) interface{} {
	if value == nil {
		return ""
	}
	return *value
}
