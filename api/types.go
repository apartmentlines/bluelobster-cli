package api

import (
	"encoding/json"
	"strconv"
	"strings"
)

type HealthResponse struct {
	Status          string            `json:"status"`
	Timestamp       string            `json:"timestamp,omitempty"`
	PostgreSQL      string            `json:"postgresql,omitempty"`
	HostsConfigured int               `json:"hosts_configured,omitempty"`
	Components      map[string]string `json:"components,omitempty"`
}

type APIErrorEnvelope struct {
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
	Status  int    `json:"status,omitempty"`
}

type APIDetailEnvelope struct {
	Detail APIErrorEnvelope `json:"detail"`
}

type ValidationError struct {
	Loc  []interface{} `json:"loc"`
	Msg  string        `json:"msg"`
	Type string        `json:"type"`
}

type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}

type Task struct {
	TaskID           string                 `json:"task_id"`
	Status           string                 `json:"status"`
	Operation        string                 `json:"operation"`
	Params           map[string]interface{} `json:"params,omitempty"`
	CreatedAt        string                 `json:"created_at"`
	UpdatedAt        string                 `json:"updated_at"`
	Message          string                 `json:"message,omitempty"`
	AccountID        string                 `json:"account_id,omitempty"`
	AuthTokenPartial string                 `json:"auth_token_partial,omitempty"`
	ClientIP         string                 `json:"client_ip,omitempty"`
}

type TaskListResponse struct {
	Tasks []Task `json:"tasks"`
	Total int    `json:"total"`
	Limit int    `json:"limit"`
	Days  int    `json:"days"`
}

type VMInstance struct {
	UUID                string            `json:"uuid"`
	Name                string            `json:"name"`
	HostID              string            `json:"host_id"`
	Region              string            `json:"region,omitempty"`
	IPAddress           string            `json:"ip_address,omitempty"`
	InternalIP          string            `json:"internal_ip,omitempty"`
	CPUCores            int               `json:"cpu_cores"`
	Memory              int               `json:"memory"`
	Storage             int               `json:"storage"`
	GPUCount            int               `json:"gpu_count"`
	GPUModel            string            `json:"gpu_model,omitempty"`
	PowerStatus         string            `json:"power_status,omitempty"`
	CreatedAt           string            `json:"created_at"`
	Metadata            map[string]string `json:"metadata,omitempty"`
	InstanceType        string            `json:"instance_type,omitempty"`
	PriceCentsPerHour   *int              `json:"price_cents_per_hour,omitempty"`
	TeamID              string            `json:"team_id,omitempty"`
	TeamName            string            `json:"team_name,omitempty"`
	AccessType          string            `json:"access_type,omitempty"`
	TemplateName        string            `json:"template_name,omitempty"`
	TemplateDisplayName string            `json:"template_display_name,omitempty"`
	OSType              string            `json:"os_type,omitempty"`
	VMUsername          string            `json:"vm_username,omitempty"`
}

type AvailableInstanceResponse struct {
	Data []AvailableInstance `json:"data"`
}

type AvailableInstance struct {
	ID                           string                    `json:"id"`
	InstanceType                 AvailableInstanceType     `json:"instance_type"`
	RegionsWithCapacityAvailable []AvailableInstanceRegion `json:"regions_with_capacity_available"`
}

type AvailableInstanceType struct {
	Name              string                 `json:"name"`
	Description       string                 `json:"description"`
	GPUDescription    string                 `json:"gpu_description"`
	PriceCentsPerHour int                    `json:"price_cents_per_hour"`
	Specs             AvailableInstanceSpecs `json:"specs"`
}

type AvailableInstanceSpecs struct {
	VCPUs      int             `json:"vcpus"`
	MemoryGiB  int             `json:"memory_gib"`
	StorageGiB int             `json:"storage_gib"`
	GPUs       int             `json:"gpus"`
	GPUModel   StringOrStrings `json:"gpu_model,omitempty"`
}

type StringOrStrings []string

func (value *StringOrStrings) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		if single == "" {
			*value = nil
			return nil
		}
		*value = []string{single}
		return nil
	}

	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*value = append((*value)[:0], list...)
		return nil
	}

	return json.Unmarshal(data, new(interface{}))
}

func (value StringOrStrings) String() string {
	return strings.Join(value, ", ")
}

type AvailableInstanceRegion struct {
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Location    AvailableInstanceLocation `json:"location"`
}

type AvailableInstanceLocation struct {
	City    string `json:"city"`
	State   string `json:"state"`
	Country string `json:"country"`
}

type TemplateListResponse struct {
	Templates []Template `json:"templates"`
	Total     int        `json:"total"`
}

type Template struct {
	Name        string `json:"name"`
	VMID        int    `json:"vmid"`
	DisplayName string `json:"display_name"`
	OSType      string `json:"os_type"`
	HasNVIDIA   bool   `json:"has_nvidia"`
}

type LaunchInstanceRequest struct {
	Region       string            `json:"region"`
	InstanceType string            `json:"instance_type"`
	SSHKey       string            `json:"ssh_key,omitempty"`
	Password     string            `json:"password,omitempty"`
	Username     string            `json:"username"`
	Name         string            `json:"name,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	TemplateName string            `json:"template_name,omitempty"`
	ISOURL       string            `json:"iso_url,omitempty"`
}

type CreateVMRequest struct {
	Name              string            `json:"name"`
	InstanceType      string            `json:"instance_type"`
	PriceCentsPerHour *int              `json:"price_cents_per_hour,omitempty"`
	Host              string            `json:"host"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	Cores             int               `json:"cores"`
	Memory            int               `json:"memory"`
	DiskSize          int               `json:"disk_size"`
	TemplateName      string            `json:"template_name,omitempty"`
	ISOURL            string            `json:"iso_url,omitempty"`
	GPUCount          int               `json:"gpu_count"`
	GPUType           string            `json:"gpu_type,omitempty"`
	Username          string            `json:"username"`
	Password          string            `json:"password,omitempty"`
	SSHKey            string            `json:"ssh_key,omitempty"`
}

type LaunchResponseEnvelope struct {
	Data LaunchResponse `json:"data"`
}

type LaunchResponse struct {
	InstanceIDs []string               `json:"instance_ids"`
	TaskID      string                 `json:"task_id"`
	AssignedIP  string                 `json:"assigned_ip,omitempty"`
	Status      string                 `json:"status"`
	Timestamp   string                 `json:"timestamp,omitempty"`
	NextSteps   map[string]interface{} `json:"next_steps,omitempty"`
}

func (response *LaunchResponse) UnmarshalJSON(data []byte) error {
	type launchAlias struct {
		InstanceIDs []string               `json:"instance_ids"`
		VMUUIDs     []string               `json:"vm_uuids"`
		InstanceID  string                 `json:"instance_id"`
		VMUUID      string                 `json:"vm_uuid"`
		TaskID      string                 `json:"task_id"`
		AssignedIP  string                 `json:"assigned_ip"`
		IPAddress   string                 `json:"ip_address"`
		Status      string                 `json:"status"`
		Timestamp   string                 `json:"timestamp"`
		CreatedAt   string                 `json:"created_at"`
		Message     string                 `json:"message"`
		NextSteps   map[string]interface{} `json:"next_steps"`
		Task        struct {
			ID     string `json:"id"`
			TaskID string `json:"task_id"`
			Status string `json:"status"`
		} `json:"task"`
	}

	decode := func(raw []byte, target *launchAlias) error {
		return json.Unmarshal(raw, target)
	}

	var topLevel map[string]json.RawMessage
	if err := json.Unmarshal(data, &topLevel); err == nil {
		if nested, ok := topLevel["data"]; ok && len(nested) > 0 && string(nested) != "null" {
			data = nested
		}
	}

	var parsed launchAlias
	if err := decode(data, &parsed); err != nil {
		return err
	}

	response.InstanceIDs = append(response.InstanceIDs[:0], parsed.InstanceIDs...)
	if len(response.InstanceIDs) == 0 && len(parsed.VMUUIDs) > 0 {
		response.InstanceIDs = append(response.InstanceIDs, parsed.VMUUIDs...)
	}
	if len(response.InstanceIDs) == 0 && parsed.InstanceID != "" {
		response.InstanceIDs = []string{parsed.InstanceID}
	}
	if len(response.InstanceIDs) == 0 && parsed.VMUUID != "" {
		response.InstanceIDs = []string{parsed.VMUUID}
	}

	response.TaskID = firstNonEmpty(parsed.TaskID, parsed.Task.TaskID, parsed.Task.ID)
	response.AssignedIP = firstNonEmpty(parsed.AssignedIP, parsed.IPAddress)
	response.Status = firstNonEmpty(parsed.Status, parsed.Task.Status, parsed.Message)
	response.Timestamp = firstNonEmpty(parsed.Timestamp, parsed.CreatedAt)
	response.NextSteps = parsed.NextSteps

	return nil
}

type ActionResponse struct {
	Status     string `json:"status,omitempty"`
	Message    string `json:"message,omitempty"`
	TaskID     string `json:"task_id,omitempty"`
	InstanceID string `json:"instance_id,omitempty"`
	Host       string `json:"host,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	NewName    string `json:"new_name,omitempty"`
}

type RenameInstanceRequest struct {
	Name string `json:"name"`
}

type InstanceLogRequest struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type InstanceLogResponse struct {
	TotalRecords int                 `json:"total_records"`
	TimeRange    map[string]string   `json:"time_range"`
	Instances    []InstanceLogRecord `json:"instances"`
}

type InstanceLogRecord struct {
	UUID        string `json:"uuid"`
	CreatedTime string `json:"created_time"`
	Status      string `json:"status"`
	ProxmoxHost string `json:"proxmox_host"`
	IPAddress   string `json:"ip_address"`
	CPUCores    int    `json:"cpu_cores"`
	MemoryGB    int    `json:"memory_gb"`
	DiskGB      int    `json:"disk_gb"`
	GPUCount    int    `json:"gpu_count"`
	LastUpdated string `json:"last_updated"`
}

type InstanceStats struct {
	InstanceID    string              `json:"instance_id"`
	Status        string              `json:"status"`
	CPU           InstanceStatsCPU    `json:"cpu"`
	Memory        InstanceStatsMemory `json:"memory"`
	Disk          InstanceStatsDisk   `json:"disk"`
	Network       InstanceStatsNet    `json:"network"`
	UptimeSeconds int64               `json:"uptime_seconds"`
}

func (stats *InstanceStats) UnmarshalJSON(data []byte) error {
	type instanceStatsAlias struct {
		InstanceID    string              `json:"instance_id"`
		Status        string              `json:"status"`
		CPU           InstanceStatsCPU    `json:"cpu"`
		Memory        InstanceStatsMemory `json:"memory"`
		Disk          InstanceStatsDisk   `json:"disk"`
		Network       InstanceStatsNet    `json:"network"`
		UptimeSeconds int64               `json:"uptime_seconds"`
		Stats         struct {
			CPUPercent    float64 `json:"cpu_percent"`
			DiskRead      int64   `json:"disk_read"`
			DiskWrite     int64   `json:"disk_write"`
			MemoryPercent float64 `json:"memory_percent"`
			MemoryTotal   int64   `json:"memory_total"`
			MemoryUsed    int64   `json:"memory_used"`
			NetIn         int64   `json:"net_in"`
			NetOut        int64   `json:"net_out"`
			Status        string  `json:"status"`
			Uptime        int64   `json:"uptime"`
		} `json:"stats"`
	}

	var parsed instanceStatsAlias
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	stats.InstanceID = parsed.InstanceID
	stats.Status = firstNonEmpty(parsed.Status, parsed.Stats.Status)
	stats.CPU = parsed.CPU
	stats.Memory = parsed.Memory
	stats.Disk = parsed.Disk
	stats.Network = parsed.Network
	stats.UptimeSeconds = parsed.UptimeSeconds

	if stats.CPU.UsagePercent == 0 {
		stats.CPU.UsagePercent = parsed.Stats.CPUPercent
	}
	if stats.Memory.UsedBytes == 0 {
		stats.Memory.UsedBytes = parsed.Stats.MemoryUsed
	}
	if stats.Memory.TotalBytes == 0 {
		stats.Memory.TotalBytes = parsed.Stats.MemoryTotal
	}
	if stats.Memory.UsagePercent == 0 {
		stats.Memory.UsagePercent = parsed.Stats.MemoryPercent
	}
	if stats.Disk.ReadBytesSec == 0 {
		stats.Disk.ReadBytesSec = parsed.Stats.DiskRead
	}
	if stats.Disk.WriteBytesSec == 0 {
		stats.Disk.WriteBytesSec = parsed.Stats.DiskWrite
	}
	if stats.Network.InBytesSec == 0 {
		stats.Network.InBytesSec = parsed.Stats.NetIn
	}
	if stats.Network.OutBytesSec == 0 {
		stats.Network.OutBytesSec = parsed.Stats.NetOut
	}
	if stats.UptimeSeconds == 0 {
		stats.UptimeSeconds = parsed.Stats.Uptime
	}

	return nil
}

type InstanceStatsCPU struct {
	UsagePercent float64 `json:"usage_percent"`
	Cores        int     `json:"cores"`
}

type InstanceStatsMemory struct {
	UsedBytes    int64   `json:"used_bytes"`
	TotalBytes   int64   `json:"total_bytes"`
	UsagePercent float64 `json:"usage_percent"`
}

type InstanceStatsDisk struct {
	ReadBytesSec  int64 `json:"read_bytes_sec"`
	WriteBytesSec int64 `json:"write_bytes_sec"`
}

type InstanceStatsNet struct {
	InBytesSec  int64 `json:"in_bytes_sec"`
	OutBytesSec int64 `json:"out_bytes_sec"`
}

type ConsoleTicket struct {
	InstanceID   string `json:"instance_id"`
	Ticket       string `json:"ticket"`
	Port         string `json:"port"`
	Host         string `json:"host"`
	ExpiresAt    string `json:"expires_at"`
	Node         string `json:"node,omitempty"`
	Type         string `json:"type,omitempty"`
	WebSocketURL string `json:"websocket_url,omitempty"`
}

func (ticket *ConsoleTicket) UnmarshalJSON(data []byte) error {
	type consoleFields struct {
		Host         string `json:"host"`
		Node         string `json:"node"`
		Port         string `json:"port"`
		PVEAPIToken  string `json:"pve_api_token"`
		Ticket       string `json:"ticket"`
		Type         string `json:"type"`
		WebSocketURL string `json:"websocket_url"`
		ExpiresAt    string `json:"expires_at"`
	}
	type consoleAlias struct {
		InstanceID string        `json:"instance_id"`
		Ticket     string        `json:"ticket"`
		Port       interface{}   `json:"port"`
		Host       string        `json:"host"`
		ExpiresAt  string        `json:"expires_at"`
		Console    consoleFields `json:"console"`
	}

	var parsed consoleAlias
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	ticket.InstanceID = parsed.InstanceID
	ticket.Host = firstNonEmpty(parsed.Host, parsed.Console.Host)
	ticket.Ticket = firstNonEmpty(parsed.Ticket, parsed.Console.Ticket)
	ticket.ExpiresAt = firstNonEmpty(parsed.ExpiresAt, parsed.Console.ExpiresAt)
	ticket.Node = parsed.Console.Node
	ticket.Type = parsed.Console.Type
	ticket.WebSocketURL = parsed.Console.WebSocketURL

	switch value := parsed.Port.(type) {
	case string:
		ticket.Port = value
	case float64:
		ticket.Port = strconv.FormatInt(int64(value), 10)
	}
	if ticket.Port == "" {
		ticket.Port = parsed.Console.Port
	}

	return nil
}

type BackupListResponse struct {
	InstanceID string       `json:"instance_id"`
	Storage    string       `json:"storage"`
	Backups    []BackupItem `json:"backups"`
	Total      int          `json:"total"`
}

type AccountBackupListResponse struct {
	Backups []BackupItem `json:"backups"`
	Total   int          `json:"total"`
}

type BackupStorageUsage struct {
	TotalBytes           int64   `json:"total_bytes"`
	TotalGB              float64 `json:"total_gb"`
	TotalFormatted       string  `json:"total_formatted"`
	TotalHuman           string  `json:"total_human,omitempty"`
	FreeTierBytes        int64   `json:"free_tier_bytes"`
	FreeTierGB           float64 `json:"free_tier_gb"`
	FreeTierFormatted    string  `json:"free_tier_formatted,omitempty"`
	FreeBytes            int64   `json:"free_bytes,omitempty"`
	FreeHuman            string  `json:"free_human,omitempty"`
	BillableBytes        int64   `json:"billable_bytes"`
	BillableGB           float64 `json:"billable_gb"`
	BillableFormatted    string  `json:"billable_formatted,omitempty"`
	BillableHuman        string  `json:"billable_human,omitempty"`
	BackupCount          int     `json:"backup_count"`
	MonthlyCostCents     int     `json:"monthly_cost_cents"`
	MonthlyCostFormatted string  `json:"monthly_cost_formatted"`
	IsFree               bool    `json:"is_free"`
	UsagePercent         float64 `json:"usage_percent"`
}

type BackupItem struct {
	VolID        string `json:"volid"`
	InstanceID   string `json:"instance_id,omitempty"`
	InstanceName string `json:"instance_name,omitempty"`
	VMUUID       string `json:"vm_uuid,omitempty"`
	VMName       string `json:"vm_name,omitempty"`
	SizeBytes    int64  `json:"size_bytes"`
	Size         int64  `json:"size,omitempty"`
	SizeHuman    string `json:"size_human"`
	CreatedAt    string `json:"created_at"`
	Format       string `json:"format"`
	Notes        string `json:"notes,omitempty"`
	SourceName   string `json:"source_name,omitempty"`
}

type BackupNotesUpdate struct {
	Notes string `json:"notes"`
}

type InstanceRestoreRequest struct {
	BackupVolID string `json:"backup_volid"`
}

type BackupScheduleCreate struct {
	Frequency  string `json:"frequency"`
	HourUTC    int    `json:"hour_utc"`
	DayOfWeek  *int   `json:"day_of_week,omitempty"`
	DayOfMonth *int   `json:"day_of_month,omitempty"`
}

type FirewallOptions struct {
	Enable    *bool  `json:"enable,omitempty"`
	PolicyIn  string `json:"policy_in,omitempty"`
	PolicyOut string `json:"policy_out,omitempty"`
}

type FirewallRule struct {
	Pos     int    `json:"pos,omitempty"`
	Type    string `json:"type"`
	Action  string `json:"action"`
	Source  string `json:"source,omitempty"`
	Dest    string `json:"dest,omitempty"`
	Proto   string `json:"proto,omitempty"`
	DPort   string `json:"dport,omitempty"`
	SPort   string `json:"sport,omitempty"`
	Comment string `json:"comment,omitempty"`
	Enable  *int   `json:"enable,omitempty"`
}

type FirewallStatus struct {
	Enabled   bool           `json:"enabled"`
	PolicyIn  string         `json:"policy_in"`
	PolicyOut string         `json:"policy_out"`
	Rules     []FirewallRule `json:"rules"`
}

type IPAddress struct {
	IPAddress     string `json:"ip_address,omitempty"`
	InternalIP    string `json:"internal_ip,omitempty"`
	InterfaceName string `json:"interface_name,omitempty"`
	IsPrimary     bool   `json:"is_primary,omitempty"`
	Bridge        string `json:"bridge,omitempty"`
	MACAddress    string `json:"mac_address,omitempty"`
	AssignedAt    string `json:"assigned_at,omitempty"`
}

type IPAddressesResponse struct {
	InstanceID string          `json:"instance_id,omitempty"`
	IPCount    int             `json:"ip_count,omitempty"`
	IPs        []IPAddress     `json:"ips,omitempty"`
	Data       []IPAddress     `json:"data,omitempty"`
	Items      []IPAddress     `json:"items,omitempty"`
	Raw        json.RawMessage `json:"-"`
}
