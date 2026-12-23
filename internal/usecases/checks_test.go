package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/forward-mcp/internal/domain"
)

func TestRunIntentCheck_HostGroupFailureIsDiagnosedAndDeleted(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.checkCreated = &domain.NetworkCheckResult{ID: "chk-1", Status: "FAIL", NumViolations: 1}
	mock.checkFetched = &domain.NetworkCheckResult{ID: "chk-1", Status: "FAIL", NumViolations: 1,
		Diagnosis: &domain.CheckDiagnosis{Summary: "Traffic dropped by atl-dc1in-panos-fw1",
			Details: []domain.CheckDiagnosisDetail{{Query: "from 10.55.101.11 to 10.55.102.12 tcp 3306"}}}}

	res, err := service.RunIntentCheck(context.Background(), RunIntentCheckArgs{
		NetworkID: "162112", From: "ATL-WEB-servers", FromType: "host_group",
		To: "10.55.102.0/24", ToType: "subnet", IPProto: "6", DstPort: "3306",
	})
	if err != nil {
		t.Fatalf("RunIntentCheck: %v", err)
	}

	def := mock.lastCheck.Definition
	if def.CheckType != "Reachability" {
		t.Errorf("check type = %q, want Reachability", def.CheckType)
	}
	if got := def.Filters.From.Location; got != (domain.LocationFilter{Type: "HostAliasFilter", Value: "ATL-WEB-servers"}) {
		t.Errorf("from = %+v, want HostAliasFilter ATL-WEB-servers", got)
	}
	if got := def.Filters.To.Location.Type; got != "SubnetLocationFilter" {
		t.Errorf("to type = %q, want SubnetLocationFilter", got)
	}
	want := map[string][]string{"ip_proto": {"6"}, "tp_dst": {"3306"}}
	if got := def.Filters.From.Headers[0].Values; !reflect.DeepEqual(got, want) {
		t.Errorf("headers = %v, want %v", got, want)
	}
	if mock.lastPersistent {
		t.Error("check was created persistent; it must stay on this snapshot only")
	}
	if !reflect.DeepEqual(mock.deletedChecks, []string{"chk-1"}) {
		t.Errorf("deleted checks = %v, want [chk-1]", mock.deletedChecks)
	}
	for _, s := range []string{"FAIL", "Violations: 1", "atl-dc1in-panos-fw1", "tcp 3306"} {
		if !strings.Contains(res.Text, s) {
			t.Errorf("result lacks %q:\n%s", s, res.Text)
		}
	}
}

// A cancelled tool call must still remove the check it created.
func TestRunIntentCheck_DeletesCheckWhenCallerCancels(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.checkCreated = &domain.NetworkCheckResult{ID: "chk-2", Status: "PASS"}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := service.RunIntentCheck(ctx, RunIntentCheckArgs{SnapshotID: "snapshot-123", From: "10.0.0.1", To: "10.0.0.2", CheckType: "isolation"})
	if err != nil {
		t.Fatalf("RunIntentCheck: %v", err)
	}
	if !reflect.DeepEqual(mock.deletedChecks, []string{"chk-2"}) {
		t.Errorf("deleted checks = %v, want [chk-2]", mock.deletedChecks)
	}
	if !strings.Contains(res.Text, "No flow matching") {
		t.Errorf("an Isolation PASS should say nothing is delivered:\n%s", res.Text)
	}
}

func TestRunIntentCheck_RejectsBadArgumentsBeforeCallingTheAPI(t *testing.T) {
	cases := []struct {
		name string
		args RunIntentCheckArgs
		want string
	}{
		{"no source", RunIntentCheckArgs{To: "10.0.0.2"}, "from is required"},
		{"unknown type", RunIntentCheckArgs{From: "a", FromType: "vlan", To: "b"}, "from_type \"vlan\" is not supported"},
		{"zone without firewall", RunIntentCheckArgs{From: "a", To: "ATL-DB", ToType: "security_zone"}, "to_device is required"},
		{"port without protocol", RunIntentCheckArgs{From: "a", To: "b", DstPort: "3306"}, "ip_proto is required"},
		{"unknown check", RunIntentCheckArgs{From: "a", To: "b", CheckType: "latency"}, "check_type \"latency\""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			service := createTestService()
			mock := service.forwardClient.(*MockForwardClient)
			c.args.SnapshotID = "snapshot-123"
			_, err := service.RunIntentCheck(context.Background(), c.args)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %v, want one containing %q", err, c.want)
			}
			if mock.lastCheck != nil {
				t.Error("an invalid check reached the API")
			}
		})
	}
}

func TestRunIntentCheck_FailedCreateDeletesNothing(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.createCheckErr = errors.New("bad request (HTTP 400): unknown alias")

	_, err := service.RunIntentCheck(context.Background(), RunIntentCheckArgs{SnapshotID: "snapshot-123", From: "nope", FromType: "host_group", To: "10.0.0.2"})
	if err == nil || !strings.Contains(err.Error(), "list_aliases") {
		t.Fatalf("error = %v, want a pointer to list_aliases", err)
	}
	if len(mock.deletedChecks) != 0 {
		t.Errorf("deleted %v although no check was created", mock.deletedChecks)
	}
}

func TestListAliases_FiltersByType(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.aliases = json.RawMessage(`{"aliases":[{"name":"ATL-WEB-servers","type":"HOSTS"},{"name":"core","type":"DEVICES"}]}`)

	res, err := service.ListAliases(context.Background(), ListAliasesArgs{NetworkID: "162112", Type: "hosts"})
	if err != nil {
		t.Fatalf("ListAliases: %v", err)
	}
	if !strings.Contains(res.Text, "ATL-WEB-servers (HOSTS)") || strings.Contains(res.Text, "core") {
		t.Errorf("want only the HOSTS alias:\n%s", res.Text)
	}
}

func TestGetAlias_KeepsMembersDropsCreator(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.alias = json.RawMessage(`{"name":"ATL-WEB-servers","type":"HOSTS","creatorId":"42","creationTime":1,"values":["10.55.101.11","10.55.101.42"],"locations":["atl-dc"]}`)

	res, err := service.GetAlias(context.Background(), GetAliasArgs{SnapshotID: "snapshot-123", Name: "ATL-WEB-servers"})
	if err != nil {
		t.Fatalf("GetAlias: %v", err)
	}
	for _, s := range []string{"10.55.101.42", "atl-dc"} {
		if !strings.Contains(res.Text, s) {
			t.Errorf("result lacks member %q:\n%s", s, res.Text)
		}
	}
	if strings.Contains(res.Text, "creatorId") {
		t.Errorf("creator metadata should be dropped:\n%s", res.Text)
	}
}

func TestGetDeviceFile(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.deviceFiles = []domain.DeviceFile{{Name: "configuration.txt", Bytes: 1234}}
	mock.deviceFileContent = "set rulebase security rules allow-web\nset rulebase security rules deny-mysql action deny\n"

	list, err := service.GetDeviceFile(context.Background(), GetDeviceFileArgs{SnapshotID: "snapshot-123", Device: "fw1"})
	if err != nil || !strings.Contains(list.Text, "configuration.txt (1234 bytes)") {
		t.Fatalf("listing = %v, %v", list, err)
	}

	match, err := service.GetDeviceFile(context.Background(), GetDeviceFileArgs{SnapshotID: "snapshot-123", Device: "fw1", FileName: "configuration.txt", Match: "MYSQL"})
	if err != nil {
		t.Fatalf("match: %v", err)
	}
	if !strings.Contains(match.Text, "2: set rulebase security rules deny-mysql") || strings.Contains(match.Text, "allow-web") {
		t.Errorf("match should return only line 2:\n%s", match.Text)
	}

	capped, err := service.GetDeviceFile(context.Background(), GetDeviceFileArgs{SnapshotID: "snapshot-123", Device: "fw1", FileName: "configuration.txt", MaxBytes: 10})
	if err != nil || !strings.Contains(capped.Text, "first 10 of") {
		t.Errorf("capped = %v, %v", capped, err)
	}
}

func TestResolveSnapshotID_UsesLatestWhenOmitted(t *testing.T) {
	service := createTestService()
	id, err := service.resolveSnapshotID(context.Background(), "162112", "")
	if err != nil || id != "snapshot-123" {
		t.Fatalf("resolveSnapshotID = %q, %v; want snapshot-123", id, err)
	}
}
