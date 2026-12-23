package usecases

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"

	"github.com/forward-mcp/internal/domain"
)

// compare_reachability answers "what did this change break?" in one call. For
// each source it runs an Isolation check in both snapshots: an Isolation FAIL
// means some matching traffic is delivered. For a source whose answer changed,
// it traces one path in each snapshot and reports the devices whose ACL
// verdict differs, which is where the change took effect.

// reachState is what one source sees in one snapshot.
type reachState string

const (
	reachDelivered reachState = "reaches"
	reachBlocked   reachState = "blocked"
	reachUnknown   reachState = "unknown"
)

// CompareReachability compares reachability from a host or each member of a
// host group between two snapshots.
func (s *Service) CompareReachability(ctx context.Context, args CompareReachabilityArgs) (*Result, error) {
	s.logToolCall("compare_reachability", args, nil)
	if err := s.validateNonEmpty("before_snapshot", args.BeforeSnapshot); err != nil {
		return nil, fmt.Errorf("%w. Use list_snapshots to find the snapshot before the change", err)
	}
	networkID := s.getNetworkID(ctx, args.NetworkID)
	after, err := s.resolveSnapshotID(ctx, networkID, args.AfterSnapshot)
	if err != nil {
		return nil, err
	}
	before := args.BeforeSnapshot
	if before == after {
		return nil, fmt.Errorf("before_snapshot and after_snapshot are both %s. Use list_snapshots to pick two different snapshots", before)
	}

	fromType := strings.ToLower(args.FromType)
	if fromType == "" {
		fromType = "host"
	}
	var sources []aliasMember
	switch fromType {
	case "host_group":
		if sources, err = s.aliasMembers(ctx, after, args.From); err != nil {
			return nil, err
		}
	case "host":
		if strings.TrimSpace(args.From) == "" {
			return nil, fmt.Errorf("from is required: a host group name or a host IP")
		}
		sources = []aliasMember{{Address: args.From}}
	default:
		return nil, fmt.Errorf("from_type %q is not supported here. Use host_group or host; for zones or devices use run_intent_check in each snapshot", args.FromType)
	}
	truncated := len(sources) > maxExpandedMembers
	if truncated {
		sources = sources[:maxExpandedMembers]
	}

	// Validate the destination and headers once, before any check is created.
	if _, err := buildIntentCheck(isolationFrom(args, sources[0].Address)); err != nil {
		return nil, err
	}

	type row struct {
		src           aliasMember
		before, after reachState
		flips         []string
		note          string
	}
	rows := make([]row, 0, len(sources))
	var warnings []string
	for _, src := range sources {
		r := row{src: src}
		var w string
		r.before, w = s.reachability(ctx, before, isolationFrom(args, src.Address))
		warnings = appendNonEmpty(warnings, w)
		r.after, w = s.reachability(ctx, after, isolationFrom(args, src.Address))
		warnings = appendNonEmpty(warnings, w)
		if r.before != r.after && r.before != reachUnknown && r.after != reachUnknown {
			r.flips, r.note = s.verdictFlips(ctx, networkID, before, after, src.Address, args)
		}
		rows = append(rows, r)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Reachability from %s to %s%s: snapshot %s (before) vs %s (after)\n",
		describeSource(args.From, fromType, len(sources)), args.To, describeHeaders(args), before, after)
	if truncated {
		fmt.Fprintf(&b, "Only the first %d members were compared.\n", maxExpandedMembers)
	}
	changed := 0
	for _, r := range rows {
		mark := "unchanged"
		if r.before != r.after {
			mark = "CHANGED"
			changed++
		}
		fmt.Fprintf(&b, "- %s: %s -> %s (%s)\n", r.src, r.before, r.after, mark)
		for _, f := range r.flips {
			fmt.Fprintf(&b, "    %s\n", f)
		}
		if r.note != "" {
			fmt.Fprintf(&b, "    %s\n", r.note)
		}
	}
	fmt.Fprintf(&b, "%d of %d sources changed. \"reaches\" means some matching traffic is delivered; \"blocked\" means none is.\n", changed, len(rows))
	for _, w := range warnings {
		b.WriteString(w + "\n")
	}
	return textResult(b.String()), nil
}

// isolationFrom builds the Isolation check for one source.
func isolationFrom(args CompareReachabilityArgs, src string) RunIntentCheckArgs {
	return RunIntentCheckArgs{
		CheckType: "Isolation",
		From:      src, FromType: "host",
		To: args.To, ToType: args.ToType, ToDevice: args.ToDevice,
		IPProto: args.IPProto, DstPort: args.DstPort,
	}
}

// reachability runs one Isolation check and reads it as reaches or blocked.
func (s *Service) reachability(ctx context.Context, snapshotID string, args RunIntentCheckArgs) (reachState, string) {
	check, err := buildIntentCheck(args)
	if err != nil {
		return reachUnknown, err.Error()
	}
	result, warning, err := s.runCheck(ctx, snapshotID, check)
	if err != nil {
		return reachUnknown, err.Error()
	}
	switch result.Status {
	case "PASS":
		return reachBlocked, warning
	case "FAIL":
		return reachDelivered, warning
	}
	return reachUnknown, appendWarning(warning, fmt.Sprintf("The check for %s in snapshot %s ended %s.", args.From, snapshotID, result.Status))
}

// verdictFlips traces src to the destination in both snapshots and lists the
// devices whose ACL verdict differs. It needs a destination IP or subnet.
func (s *Service) verdictFlips(ctx context.Context, networkID, before, after, src string, args CompareReachabilityArgs) ([]string, string) {
	dst := args.To
	if t := strings.ToLower(args.ToType); t != "" && t != "host" && t != "subnet" {
		return nil, "Pass an IP or subnet as to (to_type host or subnet) to see which device's verdict changed."
	}
	if net.ParseIP(dst) == nil {
		if _, _, err := net.ParseCIDR(dst); err != nil {
			return nil, "Pass an IP or subnet as to to see which device's verdict changed."
		}
	}
	query := domain.PathSearchParams{SrcIP: src, DstIP: dst, DstPort: args.DstPort}
	if args.IPProto != "" {
		if p, err := strconv.Atoi(args.IPProto); err == nil {
			query.IPProto = &p
		}
	}

	verdicts := func(snapshotID string) (map[string]string, error) {
		resp, err := s.forwardClient.SearchPathsBulk(ctx, networkID, &domain.PathSearchBulkRequest{
			Queries: []domain.PathSearchParams{query}, Intent: "PREFER_DELIVERED", MaxResults: 1,
		}, snapshotID)
		if err != nil {
			return nil, err
		}
		if len(resp) == 0 || len(resp[0].Info.Paths) == 0 {
			return nil, fmt.Errorf("no path found in snapshot %s", snapshotID)
		}
		return aclVerdicts(resp[0].Info.Paths[0]), nil
	}
	b, err := verdicts(before)
	if err != nil {
		return nil, fmt.Sprintf("Could not trace %s: %v.", src, err)
	}
	a, err := verdicts(after)
	if err != nil {
		return nil, fmt.Sprintf("Could not trace %s: %v.", src, err)
	}

	devices := map[string]bool{}
	for d := range b {
		devices[d] = true
	}
	for d := range a {
		devices[d] = true
	}
	var flips []string
	for d := range devices {
		if b[d] != a[d] {
			flips = append(flips, fmt.Sprintf("%s: %s -> %s", d, orNone(b[d]), orNone(a[d])))
		}
	}
	sort.Strings(flips)
	if len(flips) == 0 {
		return nil, "The traced path's ACL verdicts are the same in both snapshots; the difference is in forwarding. Compare the paths with search_paths."
	}
	return flips, ""
}

// aclVerdicts maps each device on a path to its ACL verdict. A device that
// both permits and denies (on two passes) counts as DENY.
func aclVerdicts(p domain.BulkPath) map[string]string {
	out := map[string]string{}
	for _, h := range p.Hops {
		for _, beh := range h.Behaviors {
			switch beh {
			case "ACL_DENY":
				out[h.DeviceName] = "DENY"
			case "ACL_PERMIT":
				if out[h.DeviceName] == "" {
					out[h.DeviceName] = "PERMIT"
				}
			}
		}
	}
	return out
}

func describeSource(from, fromType string, n int) string {
	if fromType == "host_group" {
		return fmt.Sprintf("host group %s (%d members)", from, n)
	}
	return from
}

func describeHeaders(args CompareReachabilityArgs) string {
	switch {
	case args.IPProto != "" && args.DstPort != "":
		return fmt.Sprintf(", ip_proto %s port %s", args.IPProto, args.DstPort)
	case args.IPProto != "":
		return fmt.Sprintf(", ip_proto %s", args.IPProto)
	}
	return ""
}

func orNone(v string) string {
	if v == "" {
		return "not on path"
	}
	return v
}

func appendNonEmpty(list []string, s string) []string {
	if s != "" {
		return append(list, s)
	}
	return list
}

func appendWarning(a, b string) string {
	if a == "" {
		return b
	}
	return a + " " + b
}
