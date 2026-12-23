package forwardapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/forward-mcp/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The client must send exactly what the spec describes: the path, the
// persistent flag, and a body whose filters the API can resolve.
func TestClient_CreateCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/snapshots/20380/checks", r.URL.Path)
		assert.Equal(t, "false", r.URL.Query().Get("persistent"))

		body, _ := io.ReadAll(r.Body)
		var got map[string]any
		require.NoError(t, json.Unmarshal(body, &got))
		def := got["definition"].(map[string]any)
		assert.Equal(t, "Reachability", def["checkType"])
		from := def["filters"].(map[string]any)["from"].(map[string]any)
		assert.Equal(t, map[string]any{"type": "HostAliasFilter", "value": "ATL-WEB-servers"}, from["location"])

		_, _ = w.Write([]byte(`{"id":"77","status":"FAIL","numViolations":2,"creator":"x"}`))
	}))
	defer server.Close()

	res, err := testClient(server.URL).CreateCheck(context.Background(), "20380", &ports.NewNetworkCheck{
		Definition: ports.CheckDefinition{CheckType: "Reachability", Filters: ports.PathQuery{
			From: &ports.CheckEndpoint{Location: ports.LocationFilter{Type: "HostAliasFilter", Value: "ATL-WEB-servers"}},
			To:   &ports.CheckEndpoint{Location: ports.LocationFilter{Type: "HostFilter", Value: "10.55.102.12"}},
		}},
	}, false)
	require.NoError(t, err)
	assert.Equal(t, &ports.NetworkCheckResult{ID: "77", Status: "FAIL", NumViolations: 2}, res)
}

func TestClient_GetCheckAndDeleteCheck(t *testing.T) {
	var deleted bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/snapshots/20380/checks/77", r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"id":"77","status":"FAIL","diagnosis":{"summary":"dropped","details":[{"query":"q","references":[{"device":"fw1"}]}]}}`))
		case http.MethodDelete:
			deleted = true
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer server.Close()
	c := testClient(server.URL)

	res, err := c.GetCheck(context.Background(), "20380", "77")
	require.NoError(t, err)
	require.NotNil(t, res.Diagnosis)
	assert.Equal(t, "dropped", res.Diagnosis.Summary)
	assert.JSONEq(t, `[{"device":"fw1"}]`, string(res.Diagnosis.Details[0].References))

	require.NoError(t, c.DeleteCheck(context.Background(), "20380", "77"))
	assert.True(t, deleted)
}

// Alias names travel in the path, so they must be escaped.
func TestClient_GetAliasEscapesNameAndKeepsUnknownFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/snapshots/20380/aliases/web%20servers%2Fatl", r.URL.EscapedPath())
		_, _ = w.Write([]byte(`{"name":"web servers/atl","type":"HOSTS","values":["10.0.0.1"]}`))
	}))
	defer server.Close()

	raw, err := testClient(server.URL).GetAlias(context.Background(), "20380", "web servers/atl")
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"values":["10.0.0.1"]`)
}

func TestClient_GetRawRejectsNonJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html>login</html>`))
	}))
	defer server.Close()

	_, err := testClient(server.URL).GetAliases(context.Background(), "20380")
	assert.ErrorContains(t, err, "not JSON")
}

func TestClient_DeviceFiles(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/snapshots/20380/devices/fw1/files":
			_, _ = w.Write([]byte(`{"files":[{"name":"configuration.txt","bytes":12}]}`))
		case "/api/snapshots/20380/devices/fw1/files/configuration.txt":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("hostname fw1"))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()
	c := testClient(server.URL)

	files, err := c.GetDeviceFiles(context.Background(), "20380", "fw1")
	require.NoError(t, err)
	assert.Equal(t, []ports.DeviceFile{{Name: "configuration.txt", Bytes: 12}}, files)

	text, err := c.GetDeviceFileContent(context.Background(), "20380", "fw1", "configuration.txt")
	require.NoError(t, err)
	assert.Equal(t, "hostname fw1", text)
}
