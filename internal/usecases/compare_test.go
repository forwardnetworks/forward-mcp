package usecases

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/forward-mcp/internal/domain"
)

// atlWebServers is the ATL-WEB-servers host group as the API returned it on
// network 7209, trimmed to the fields aliasMembers reads.
const atlWebServers = `{"name":"ATL-WEB-servers","type":"HOSTS",
 "values":["10.55.101.11","10.55.103.22","10.55.103.31","10.55.101.42"],
 "resolvedValue":{"hosts":[
  {"subnets":["10.55.103.22"]},
  {"name":"atl-dc1-web-host11","subnets":["10.55.101.11"]},
  {"name":"atl-dc1-web-host42","subnets":["10.55.101.42"]},
  {"name":"jump-host-01","subnets":["10.55.103.31"]}]}}`

// isolationSource returns the source IP of an Isolation check.
func isolationSource(c *domain.NewNetworkCheck) string {
	return c.Definition.Filters.From.Location.Value
}

func pathThrough(verdicts ...string) []domain.PathSearchBulkResponse {
	var hops []domain.BulkHop
	for i := 0; i+1 < len(verdicts); i += 2 {
		hops = append(hops, domain.BulkHop{DeviceName: verdicts[i], Behaviors: []string{"L3", verdicts[i+1]}})
	}
	return []domain.PathSearchBulkResponse{{Info: domain.PathSearchInfo{Paths: []domain.BulkPath{{Hops: hops}}}}}
}

// The session that motivated ADR-2612230929, replayed: before the change only
// web-host11 reached app1-public on 3306; after it, three firewalls deny it.
func TestCompareReachability_NamesTheHostAndTheFirewallsThatFlipped(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.alias = json.RawMessage(atlWebServers)
	mock.checkFn = func(snapshotID string, c *domain.NewNetworkCheck) *domain.NetworkCheckResult {
		if c.Definition.CheckType != "Isolation" {
			t.Errorf("check type = %s, want Isolation", c.Definition.CheckType)
		}
		if snapshotID == "20379" && isolationSource(c) == "10.55.101.11" {
			return &domain.NetworkCheckResult{Status: "FAIL", NumViolations: 1}
		}
		return &domain.NetworkCheckResult{Status: "PASS"}
	}
	mock.bulkBySnapshot = map[string][]domain.PathSearchBulkResponse{
		"20379": pathThrough("atl-dc1in-panos-fw1", "ACL_PERMIT", "sjc-dc1in-panos-fw1", "ACL_PERMIT", "us-west-2-pan_fw1", "ACL_PERMIT", "subnet-0ac9", "ACL_PERMIT"),
		"20380": pathThrough("atl-dc1in-panos-fw1", "ACL_DENY", "sjc-dc1in-panos-fw1", "ACL_DENY", "us-west-2-pan_fw1", "ACL_DENY", "subnet-0ac9", "ACL_PERMIT"),
	}

	res, err := service.CompareReachability(context.Background(), CompareReachabilityArgs{
		NetworkID: "162112", BeforeSnapshot: "20379", AfterSnapshot: "20380",
		From: "ATL-WEB-servers", FromType: "host_group", To: "10.0.33.183", IPProto: "6", DstPort: "3306",
	})
	if err != nil {
		t.Fatalf("CompareReachability: %v", err)
	}
	for _, want := range []string{
		"atl-dc1-web-host11 10.55.101.11: reaches -> blocked (CHANGED)",
		"atl-dc1in-panos-fw1: PERMIT -> DENY",
		"sjc-dc1in-panos-fw1: PERMIT -> DENY",
		"us-west-2-pan_fw1: PERMIT -> DENY",
		"atl-dc1-web-host42 10.55.101.42: blocked -> blocked (unchanged)",
		"1 of 4 sources changed",
	} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("result lacks %q:\n%s", want, res.Text)
		}
	}
	if strings.Contains(res.Text, "subnet-0ac9") {
		t.Errorf("a device whose verdict did not change was reported:\n%s", res.Text)
	}
	if mock.createdChecks != 8 || len(mock.deletedChecks) != 8 {
		t.Errorf("created %d and deleted %d checks, want 8 and 8", mock.createdChecks, len(mock.deletedChecks))
	}
}

func TestCompareReachability_RejectsBeforeCreatingChecks(t *testing.T) {
	cases := []struct {
		name string
		args CompareReachabilityArgs
		want string
	}{
		{"no before", CompareReachabilityArgs{From: "10.0.0.1", To: "10.0.0.2"}, "before_snapshot is required"},
		{"same snapshot", CompareReachabilityArgs{BeforeSnapshot: "20380", AfterSnapshot: "20380", From: "10.0.0.1", To: "10.0.0.2"}, "both 20380"},
		{"zone source", CompareReachabilityArgs{BeforeSnapshot: "1", AfterSnapshot: "2", From: "ATL-DB", FromType: "security_zone", To: "10.0.0.2"}, "not supported here"},
		{"port without protocol", CompareReachabilityArgs{BeforeSnapshot: "1", AfterSnapshot: "2", From: "10.0.0.1", To: "10.0.0.2", DstPort: "3306"}, "ip_proto is required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			service := createTestService()
			mock := service.forwardClient.(*MockForwardClient)
			_, err := service.CompareReachability(context.Background(), c.args)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %v, want one containing %q", err, c.want)
			}
			if mock.createdChecks != 0 {
				t.Errorf("%d checks created for invalid arguments", mock.createdChecks)
			}
		})
	}
}

func TestRunIntentCheck_ExpandMembersGivesAPerHostTable(t *testing.T) {
	service := createTestService()
	mock := service.forwardClient.(*MockForwardClient)
	mock.alias = json.RawMessage(atlWebServers)
	mock.checkFn = func(_ string, c *domain.NewNetworkCheck) *domain.NetworkCheckResult {
		if isolationSource(c) == "10.55.103.22" {
			return &domain.NetworkCheckResult{Status: "FAIL", NumViolations: 1}
		}
		return &domain.NetworkCheckResult{Status: "PASS"}
	}

	res, err := service.RunIntentCheck(context.Background(), RunIntentCheckArgs{
		SnapshotID: "20380", From: "ATL-WEB-servers", FromType: "host_group", To: "10.55.102.12",
		IPProto: "6", DstPort: "3306", ExpandMembers: true,
	})
	if err != nil {
		t.Fatalf("RunIntentCheck: %v", err)
	}
	for _, want := range []string{"1 of 4 not PASS", "- 10.55.103.22: FAIL, 1 violations", "- jump-host-01 10.55.103.31: PASS"} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("result lacks %q:\n%s", want, res.Text)
		}
	}
	if len(mock.deletedChecks) != 4 {
		t.Errorf("deleted %d checks, want 4", len(mock.deletedChecks))
	}
}

func TestRunIntentCheck_ExpandMembersNeedsAHostGroup(t *testing.T) {
	service := createTestService()
	_, err := service.RunIntentCheck(context.Background(), RunIntentCheckArgs{
		SnapshotID: "20380", From: "10.0.0.1", To: "10.0.0.2", ExpandMembers: true,
	})
	if err == nil || !strings.Contains(err.Error(), "host_group") {
		t.Fatalf("error = %v, want one naming host_group", err)
	}
}
