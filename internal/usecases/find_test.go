package usecases

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/forward-mcp/internal/domain"
)

func findTestService(t *testing.T) *Service {
	t.Helper()
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.aliases = json.RawMessage(`{"aliases":[
		{"name":"ATL-WEB-servers","type":"HOSTS"},
		{"name":"ATL_DB_SERVERS","type":"HEADERS"},
		{"name":"SJC-WEB-servers","type":"HOSTS"}]}`)
	host11 := "atl-dc1-web-host11"
	mac := "50:01:00:04:00:01"
	mock.nqeByQuery = map[string]*domain.NQERunResult{
		findHostsQuery: {Items: []map[string]interface{}{
			{"device": "atl-dc1-veos-leaf1", "name": host11, "addresses": []interface{}{"10.55.101.11/32"}, "mac": mac,
				"interfaces": []interface{}{"et3"}, "zones": []interface{}{map[string]interface{}{"deviceName": "atl-dc1in-panos-fw1", "zone": "ATL-WEBFARM"}}},
			{"device": "atl-dc1-veos-leaf2", "name": nil, "addresses": []interface{}{"10.55.102.21/32"}, "mac": nil,
				"interfaces": []interface{}{"et3"}, "zones": []interface{}{map[string]interface{}{"deviceName": "atl-dc1in-panos-fw1", "zone": "ATL-DB"}}},
		}},
		findDevicesQuery: {Items: []map[string]interface{}{
			{"name": "atl-dc1in-panos-fw1", "vendor": "PALO_ALTO_NETWORKS", "os": "PAN_OS", "tags": []interface{}{"Firewall"}},
			{"name": "sjc-dc1-ios-csw01", "vendor": "CISCO", "os": "IOS", "tags": []interface{}{"Core"}},
		}},
	}
	mock.locations = []domain.Location{{ID: "atl-dc", Name: "Atlanta DC"}}
	return service
}

func TestFind(t *testing.T) {
	cases := []struct {
		query   string
		want    []string
		notWant []string
	}{
		{"ATL-WEB-servers", []string{"ATL-WEB-servers (HOSTS alias)", "from_type=host_group"}, []string{"SJC-WEB-servers"}},
		{"10.55.101.11", []string{"atl-dc1-web-host11 10.55.101.11, attached to atl-dc1-veos-leaf1 et3, zone ATL-WEBFARM on atl-dc1in-panos-fw1"}, nil},
		{"50:01:00:04:00:01", []string{"atl-dc1-web-host11"}, nil},
		{"atl-db", []string{"ATL-DB on atl-dc1in-panos-fw1, 1 known hosts", "from_device=atl-dc1in-panos-fw1", "ATL_DB_SERVERS (HEADERS alias)"}, nil},
		{"panos-fw1", []string{"atl-dc1in-panos-fw1 (PALO_ALTO_NETWORKS PAN_OS)"}, nil},
		{"core", []string{"Core, on 1 devices"}, nil},
		{"atlanta", []string{"Atlanta DC (location atl-dc)"}, nil},
	}
	for _, c := range cases {
		t.Run(c.query, func(t *testing.T) {
			res, err := findTestService(t).Find(context.Background(), FindArgs{NetworkID: "162112", Query: c.query})
			if err != nil {
				t.Fatalf("Find: %v", err)
			}
			for _, w := range c.want {
				if !strings.Contains(res.Text, w) {
					t.Errorf("result lacks %q:\n%s", w, res.Text)
				}
			}
			for _, w := range c.notWant {
				if strings.Contains(res.Text, w) {
					t.Errorf("result should not contain %q:\n%s", w, res.Text)
				}
			}
		})
	}
}

func TestFind_NoMatchSaysWhereItLooked(t *testing.T) {
	res, err := findTestService(t).Find(context.Background(), FindArgs{NetworkID: "162112", Query: "nonexistent-thing"})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if !strings.Contains(res.Text, "no alias, host, zone, device, tag or location") {
		t.Errorf("unhelpful empty result:\n%s", res.Text)
	}
}

func TestFind_RequiresQuery(t *testing.T) {
	_, err := createTestService().Find(context.Background(), FindArgs{NetworkID: "162112"})
	if err == nil || !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("error = %v", err)
	}
}
