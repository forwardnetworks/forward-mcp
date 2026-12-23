package forwardapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"github.com/forward-mcp/internal/ports"
)

// maxDeviceFileBytes caps what GetDeviceFileContent reads, so one large show
// output cannot exhaust memory. The use case truncates further for the model.
const maxDeviceFileBytes = 16 << 20

// GetAliases lists a snapshot's aliases: GET /api/snapshots/{id}/aliases.
func (c *Client) GetAliases(ctx context.Context, snapshotID string) (json.RawMessage, error) {
	return c.getRaw(ctx, fmt.Sprintf("/api/snapshots/%s/aliases", url.PathEscape(snapshotID)))
}

// GetAlias reads one alias with its members: GET /api/snapshots/{id}/aliases/{name}.
func (c *Client) GetAlias(ctx context.Context, snapshotID, name string) (json.RawMessage, error) {
	return c.getRaw(ctx, fmt.Sprintf("/api/snapshots/%s/aliases/%s", url.PathEscape(snapshotID), url.PathEscape(name)))
}

// CreateCheck adds and runs an intent check: POST /api/snapshots/{id}/checks.
func (c *Client) CreateCheck(ctx context.Context, snapshotID string, check *ports.NewNetworkCheck, persistent bool) (*ports.NetworkCheckResult, error) {
	endpoint := fmt.Sprintf("/api/snapshots/%s/checks?persistent=%s", url.PathEscape(snapshotID), strconv.FormatBool(persistent))
	resp, err := c.makeRequest(ctx, "POST", endpoint, check)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ports.NetworkCheckResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode check result: %w", err)
	}
	return &result, nil
}

// GetCheck reads a check with its diagnosis: GET /api/snapshots/{id}/checks/{checkId}.
func (c *Client) GetCheck(ctx context.Context, snapshotID, checkID string) (*ports.NetworkCheckResult, error) {
	endpoint := fmt.Sprintf("/api/snapshots/%s/checks/%s", url.PathEscape(snapshotID), url.PathEscape(checkID))
	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ports.NetworkCheckResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode check: %w", err)
	}
	return &result, nil
}

// DeleteCheck deactivates a check: DELETE /api/snapshots/{id}/checks/{checkId}.
func (c *Client) DeleteCheck(ctx context.Context, snapshotID, checkID string) error {
	endpoint := fmt.Sprintf("/api/snapshots/%s/checks/%s", url.PathEscape(snapshotID), url.PathEscape(checkID))
	resp, err := c.makeRequest(ctx, "DELETE", endpoint, nil)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// GetDeviceFiles lists the data files collected from a device:
// GET /api/snapshots/{id}/devices/{deviceName}/files.
func (c *Client) GetDeviceFiles(ctx context.Context, snapshotID, deviceName string) ([]ports.DeviceFile, error) {
	endpoint := fmt.Sprintf("/api/snapshots/%s/devices/%s/files", url.PathEscape(snapshotID), url.PathEscape(deviceName))
	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var body struct {
		Files []ports.DeviceFile `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to decode device files: %w", err)
	}
	return body.Files, nil
}

// GetDeviceFileContent reads one data file as text:
// GET /api/snapshots/{id}/devices/{deviceName}/files/{fileName}.
func (c *Client) GetDeviceFileContent(ctx context.Context, snapshotID, deviceName, fileName string) (string, error) {
	endpoint := fmt.Sprintf("/api/snapshots/%s/devices/%s/files/%s",
		url.PathEscape(snapshotID), url.PathEscape(deviceName), url.PathEscape(fileName))
	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDeviceFileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to read device file: %w", err)
	}
	return string(data), nil
}

// getRaw performs a GET and returns the body as JSON, rejecting a body that
// is not valid JSON so that callers never pass garbage to the model.
func (c *Client) getRaw(ctx context.Context, endpoint string) (json.RawMessage, error) {
	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("the Forward API returned a response for %s that is not JSON", endpoint)
	}
	return json.RawMessage(data), nil
}
