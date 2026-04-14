package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/thehunmonkgroup/bluelobster-cli/debugutil"
)

const (
	ClientVersion         = "0.1.0"
	defaultHTTPTimeout    = 120 * time.Second
	maxResponseBodyBytes  = 2 << 20
	maxResponseErrorBytes = 4 << 10
)

type Client struct {
	BaseURL    string
	APIToken   string
	Debug      bool
	HTTPClient *http.Client
}

func NewClient(baseURL string, apiToken string, debug bool) (*Client, error) {
	return &Client{
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIToken:   apiToken,
		Debug:      debug,
		HTTPClient: newHTTPClient(),
	}, nil
}

func ValidateBaseURL(rawBaseURL string, allowInsecureHTTP bool) (string, error) {
	trimmed := strings.TrimSpace(rawBaseURL)
	if trimmed == "" {
		return "", errors.New("service URL cannot be empty")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid service URL %q: %w", rawBaseURL, err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", fmt.Errorf("service URL must use http or https: %q", rawBaseURL)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("service URL must include a host: %q", rawBaseURL)
	}
	if parsed.User != nil {
		return "", errors.New("service URL must not include user credentials")
	}
	if parsed.Scheme == "http" && !allowInsecureHTTP {
		return "", errors.New("refusing insecure service URL without allowInsecureHTTP enabled")
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawFragment = ""
	parsed.Fragment = ""

	return parsed.String(), nil
}

func newHTTPClient() *http.Client {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Client{Timeout: defaultHTTPTimeout}
	}

	return &http.Client{
		Timeout:   defaultHTTPTimeout,
		Transport: transport.Clone(),
	}
}

func (client *Client) request(ctx context.Context, method string, endpoint string, query map[string]string, body interface{}, out interface{}) error {
	raw, err := client.do(ctx, method, endpoint, query, body)
	if err != nil {
		return err
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		debugutil.Logf(client.Debug, "api decode failed method=%s endpoint=%s response_bytes=%d err=%v", method, endpoint, len(raw), err)
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func (client *Client) do(ctx context.Context, method string, endpoint string, query map[string]string, body interface{}) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var requestBody io.Reader
	var bodyBytes []byte
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyBytes = raw
		requestBody = bytes.NewReader(raw)
	}

	requestURL, err := client.endpointURL(endpoint, query)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), requestBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-API-Key", client.APIToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", fmt.Sprintf("bluelobster-cli/%s", ClientVersion))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	debugutil.Logf(
		client.Debug,
		"api request method=%s endpoint=%s url=%s query=%s body_bytes=%d body=%s",
		method,
		endpoint,
		debugutil.RedactURL(req.URL.String()),
		debugutil.FormatStringMap(query),
		len(bodyBytes),
		debugutil.RedactJSONBytes(bodyBytes),
	)

	httpClient := client.HTTPClient
	if httpClient == nil {
		httpClient = newHTTPClient()
	}

	startedAt := time.Now()
	res, err := httpClient.Do(req)
	if err != nil {
		debugutil.Logf(client.Debug, "api transport error method=%s endpoint=%s url=%s duration=%s err=%v", method, endpoint, debugutil.RedactURL(req.URL.String()), time.Since(startedAt), err)
		return nil, normalizeTransportError(err)
	}
	defer res.Body.Close()

	raw, err := readLimitedBody(res.Body, maxResponseBodyBytes)
	if err != nil {
		return nil, err
	}

	debugutil.Logf(client.Debug, "api response method=%s endpoint=%s status=%s duration=%s response=%s", method, endpoint, res.Status, time.Since(startedAt), debugutil.RedactJSONBytes(raw))

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if len(raw) == 0 {
			return nil, fmt.Errorf("api request failed with status %s", res.Status)
		}
		return nil, fmt.Errorf("api request failed with status %s: %s", res.Status, truncateForError(apiErrorMessage(raw), maxResponseErrorBytes))
	}

	if err := apiErrorFromBody(raw); err != nil {
		return nil, err
	}

	return raw, nil
}

func (client *Client) endpointURL(endpoint string, query map[string]string) (*url.URL, error) {
	baseURL, err := url.Parse(client.BaseURL)
	if err != nil {
		return nil, err
	}

	baseURL.Path = path.Join(baseURL.Path, endpoint)
	values := baseURL.Query()
	for key, value := range query {
		if strings.TrimSpace(value) == "" {
			continue
		}
		values.Set(key, value)
	}
	baseURL.RawQuery = values.Encode()

	return baseURL, nil
}

func readLimitedBody(body io.Reader, maxBytes int64) ([]byte, error) {
	limited := io.LimitReader(body, maxBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > maxBytes {
		return nil, fmt.Errorf("response body exceeds %d bytes", maxBytes)
	}

	return raw, nil
}

func apiErrorFromBody(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}

	var detail APIDetailEnvelope
	if err := json.Unmarshal(raw, &detail); err == nil {
		if msg := firstNonEmpty(detail.Detail.Message, detail.Detail.Error); msg != "" {
			return errors.New(truncateForError(msg, maxResponseErrorBytes))
		}
	}

	var basic APIErrorEnvelope
	if err := json.Unmarshal(raw, &basic); err == nil {
		if msg := firstNonEmpty(basic.Message, basic.Error); msg != "" && basic.Status >= 400 {
			return errors.New(truncateForError(msg, maxResponseErrorBytes))
		}
	}

	var validation HTTPValidationError
	if err := json.Unmarshal(raw, &validation); err == nil && len(validation.Detail) > 0 {
		parts := make([]string, 0, len(validation.Detail))
		for _, item := range validation.Detail {
			parts = append(parts, item.Msg)
		}
		return errors.New(truncateForError(strings.Join(parts, "; "), maxResponseErrorBytes))
	}

	return nil
}

func apiErrorMessage(raw []byte) string {
	if err := apiErrorFromBody(raw); err != nil {
		return err.Error()
	}

	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return "upstream returned an empty error response"
	}

	return trimmed
}

func truncateForError(value string, maxBytes int) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) <= maxBytes {
		return trimmed
	}
	if maxBytes < 4 {
		return trimmed[:maxBytes]
	}

	return trimmed[:maxBytes-3] + "..."
}

func isTimeoutError(err error) bool {
	type timeout interface{ Timeout() bool }
	var netErr timeout
	return errors.As(err, &netErr) && netErr.Timeout()
}

func normalizeTransportError(err error) error {
	if err == nil {
		return nil
	}
	if isTimeoutError(err) {
		return fmt.Errorf("request timed out: %w", err)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("request timed out: %w", err)
	}

	return err
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func (client *Client) Health(ctx context.Context) (*HealthResponse, error) {
	var response HealthResponse
	if err := client.request(ctx, http.MethodGet, "health", nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ListTasks(ctx context.Context, limit int, days int, status string) (*TaskListResponse, error) {
	query := map[string]string{}
	if limit > 0 {
		query["limit"] = fmt.Sprintf("%d", limit)
	}
	if days > 0 {
		query["days"] = fmt.Sprintf("%d", days)
	}
	if status != "" {
		query["status"] = status
	}
	var response TaskListResponse
	if err := client.request(ctx, http.MethodGet, "tasks", query, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetTask(ctx context.Context, taskID string) (*Task, error) {
	var response Task
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("tasks/%s", taskID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ListInstances(ctx context.Context) ([]VMInstance, error) {
	var response []VMInstance
	if err := client.request(ctx, http.MethodGet, "instances", nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) GetInstance(ctx context.Context, instanceID string) (*VMInstance, error) {
	var response VMInstance
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetAvailableInstances(ctx context.Context) (*AvailableInstanceResponse, error) {
	var response AvailableInstanceResponse
	if err := client.request(ctx, http.MethodGet, "instances/available", nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ListTemplates(ctx context.Context) (*TemplateListResponse, error) {
	var response TemplateListResponse
	if err := client.request(ctx, http.MethodGet, "instances/templates", nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) LaunchInstance(ctx context.Context, request LaunchInstanceRequest) (*LaunchResponse, error) {
	var response LaunchResponse
	if err := client.request(ctx, http.MethodPost, "instances/launch-instance", nil, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) LaunchCustomInstance(ctx context.Context, request CreateVMRequest) (*LaunchResponse, error) {
	var response LaunchResponse
	if err := client.request(ctx, http.MethodPost, "instances/launch-custom", nil, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) DeleteInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodDelete, fmt.Sprintf("instances/%s", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) RenameInstance(ctx context.Context, instanceID string, request RenameInstanceRequest) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPut, fmt.Sprintf("instances/%s/rename", instanceID), nil, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) RebootInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/reboot", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ShutdownInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/shutdown", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ForceShutdownInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/force-shutdown", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) PowerOnInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/power-on", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) PowerCycleInstance(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/power-cycle", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetInstanceLog(ctx context.Context, request InstanceLogRequest) (*InstanceLogResponse, error) {
	var response InstanceLogResponse
	if err := client.request(ctx, http.MethodPost, "instances/log", nil, request, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetInstanceStats(ctx context.Context, instanceID string) (*InstanceStats, error) {
	var response InstanceStats
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s/stats", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetConsoleTicket(ctx context.Context, instanceID string) (*ConsoleTicket, error) {
	var response ConsoleTicket
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/console", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) CreateInstanceBackup(ctx context.Context, instanceID string) (*ActionResponse, error) {
	var response ActionResponse
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/backup", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) ListInstanceBackups(ctx context.Context, instanceID string) (*BackupListResponse, error) {
	var response BackupListResponse
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s/backups", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) GetFirewall(ctx context.Context, instanceID string) (*FirewallStatus, error) {
	var response FirewallStatus
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s/firewall", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) UpdateFirewall(ctx context.Context, instanceID string, request FirewallOptions) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPut, fmt.Sprintf("instances/%s/firewall", instanceID), nil, request, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) AddFirewallRule(ctx context.Context, instanceID string, request FirewallRule) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/firewall/rules", instanceID), nil, request, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) GetFirewallRule(ctx context.Context, instanceID string, pos int) (*FirewallRule, error) {
	var response FirewallRule
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s/firewall/rules/%d", instanceID, pos), nil, nil, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (client *Client) DeleteFirewallRule(ctx context.Context, instanceID string, pos int) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodDelete, fmt.Sprintf("instances/%s/firewall/rules/%d", instanceID, pos), nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) ListInstanceIPs(ctx context.Context, instanceID string) ([]IPAddress, json.RawMessage, error) {
	raw, err := client.do(ctx, http.MethodGet, fmt.Sprintf("instances/%s/ips", instanceID), nil, nil)
	if err != nil {
		return nil, nil, err
	}

	var direct []string
	if err := json.Unmarshal(raw, &direct); err == nil {
		ips := make([]IPAddress, 0, len(direct))
		for _, ip := range direct {
			ips = append(ips, IPAddress{IPAddress: ip})
		}
		return ips, raw, nil
	}

	var wrapped IPAddressesResponse
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		switch {
		case len(wrapped.IPs) > 0:
			return wrapped.IPs, raw, nil
		case len(wrapped.Data) > 0:
			return wrapped.Data, raw, nil
		case len(wrapped.Items) > 0:
			return wrapped.Items, raw, nil
		}
	}

	return nil, raw, nil
}

func (client *Client) AssignInstanceIP(ctx context.Context, instanceID string) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/ips", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) ReleaseInstanceIP(ctx context.Context, instanceID string, ipAddress string) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodDelete, fmt.Sprintf("instances/%s/ips/%s", instanceID, url.PathEscape(ipAddress)), nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) GetBackupSchedule(ctx context.Context, instanceID string) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodGet, fmt.Sprintf("instances/%s/backup-schedule", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) SetBackupSchedule(ctx context.Context, instanceID string, request BackupScheduleCreate) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/backup-schedule", instanceID), nil, request, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) DeleteBackupSchedule(ctx context.Context, instanceID string) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodDelete, fmt.Sprintf("instances/%s/backup-schedule", instanceID), nil, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) DeleteBackup(ctx context.Context, volid string) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodDelete, "backups", map[string]string{"volid": volid}, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) RestoreInstance(ctx context.Context, instanceID string, request InstanceRestoreRequest) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPost, fmt.Sprintf("instances/%s/restore", instanceID), nil, request, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) ListBackups(ctx context.Context) (AccountBackupListResponse, error) {
	var response AccountBackupListResponse
	if err := client.request(ctx, http.MethodGet, "backups", nil, nil, &response); err != nil {
		return AccountBackupListResponse{}, err
	}
	return response, nil
}

func (client *Client) GetBackupStorageUsage(ctx context.Context) (BackupStorageUsage, error) {
	var response BackupStorageUsage
	if err := client.request(ctx, http.MethodGet, "backups/storage", nil, nil, &response); err != nil {
		return BackupStorageUsage{}, err
	}
	return response, nil
}

func (client *Client) RestoreBackup(ctx context.Context, volid string, targetVMUUID string, newName string, addRestorePrefix bool, backupSourceName string) (map[string]interface{}, error) {
	query := map[string]string{
		"volid":          volid,
		"target_vm_uuid": targetVMUUID,
	}
	if newName != "" {
		query["new_name"] = newName
	}
	if addRestorePrefix {
		query["add_restore_prefix"] = boolString(addRestorePrefix)
	}
	if backupSourceName != "" {
		query["backup_source_name"] = backupSourceName
	}

	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPost, "backups/restore", query, nil, &response); err != nil {
		return nil, err
	}
	return response, nil
}

func (client *Client) UpdateBackupNotes(ctx context.Context, volid string, request BackupNotesUpdate) (map[string]interface{}, error) {
	var response map[string]interface{}
	if err := client.request(ctx, http.MethodPut, "backups/notes", map[string]string{"volid": volid}, request, &response); err != nil {
		return nil, err
	}
	return response, nil
}
