package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/forward-mcp/internal/domain"
)

// Aliases, intent checks and device files: the parts of the Forward object
// model that NQE does not expose. A host group such as ATL-WEB-servers exists
// only as an alias, and only an intent check accepts one as a source or
// destination; /paths takes device names and IPs alone.

const (
	defaultDeviceFileBytes = 60000
	maxDeviceFileBytes     = 200000
	// checkCleanupTimeout bounds the DELETE that removes a temporary check. It
	// runs on a context detached from the caller's, so that a cancelled tool
	// call still removes the check it created.
	checkCleanupTimeout = 30 * time.Second
)

// locationFilterTypes maps a tool's location kind to the API's filter type.
var locationFilterTypes = map[string]string{
	"host":            "HostFilter",
	"host_group":      "HostAliasFilter",
	"subnet":          "SubnetLocationFilter",
	"device":          "DeviceFilter",
	"device_group":    "DeviceAliasFilter",
	"interface_group": "InterfaceAliasFilter",
	"security_zone":   "SecurityZoneFilter",
}

var checkTypes = map[string]string{
	"reachability": "Reachability",
	"isolation":    "Isolation",
	"existential":  "Existential",
	"exists":       "Existential",
}

// resolveSnapshotID returns the snapshot a snapshot-scoped call reads: the
// argument, the configured default, or the network's latest processed one.
func (s *Service) resolveSnapshotID(ctx context.Context, networkID, snapshotID string) (string, error) {
	if id := s.getSnapshotID(snapshotID); id != "" && id != "latest" {
		return id, nil
	}
	networkID = s.getNetworkID(ctx, networkID)
	if err := s.validateNetworkID(networkID); err != nil {
		return "", err
	}
	snapshot, err := s.forwardClient.GetLatestSnapshot(ctx, networkID)
	if err != nil {
		return "", fmt.Errorf("could not find the latest snapshot of network %s: %w. Pass snapshot_id, or use list_snapshots to find one", networkID, err)
	}
	if snapshot == nil || snapshot.ID == "" {
		return "", fmt.Errorf("network %s has no processed snapshot. Run a collection, or pass snapshot_id from list_snapshots", networkID)
	}
	return snapshot.ID, nil
}

// ListAliases lists a snapshot's aliases, optionally of one type.
func (s *Service) ListAliases(ctx context.Context, args ListAliasesArgs) (*Result, error) {
	s.logToolCall("list_aliases", args, nil)
	snapshotID, err := s.resolveSnapshotID(ctx, args.NetworkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}
	raw, err := s.forwardClient.GetAliases(ctx, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("failed to list aliases of snapshot %s: %w", snapshotID, err)
	}

	var body struct {
		Aliases []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"aliases"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("the aliases of snapshot %s could not be read: %w", snapshotID, err)
	}

	want := strings.ToUpper(strings.TrimSpace(args.Type))
	var b strings.Builder
	n := 0
	for _, a := range body.Aliases {
		if want != "" && a.Type != want {
			continue
		}
		fmt.Fprintf(&b, "- %s (%s)\n", a.Name, a.Type)
		n++
	}
	if n == 0 {
		if want != "" {
			return textResult(fmt.Sprintf("Snapshot %s has no %s aliases (%d aliases of other types).", snapshotID, want, len(body.Aliases))), nil
		}
		return textResult(fmt.Sprintf("Snapshot %s has no aliases.", snapshotID)), nil
	}
	return textResult(fmt.Sprintf("%d aliases in snapshot %s:\n%sUse get_alias with a name to see its members.", n, snapshotID, b.String())), nil
}

// GetAlias returns one alias with its members.
func (s *Service) GetAlias(ctx context.Context, args GetAliasArgs) (*Result, error) {
	s.logToolCall("get_alias", args, nil)
	if err := s.validateNonEmpty("name", args.Name); err != nil {
		return nil, fmt.Errorf("%w. Use list_aliases to find alias names", err)
	}
	snapshotID, err := s.resolveSnapshotID(ctx, args.NetworkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}
	raw, err := s.forwardClient.GetAlias(ctx, snapshotID, args.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to read alias %q in snapshot %s: %w. Alias names are case-sensitive; use list_aliases to find the exact name", args.Name, snapshotID, err)
	}

	var alias map[string]any
	if err := json.Unmarshal(raw, &alias); err != nil {
		return nil, fmt.Errorf("alias %q could not be read: %w", args.Name, err)
	}
	// Creator metadata says nothing about what the alias matches.
	for _, k := range []string{"creatorId", "creationTime"} {
		delete(alias, k)
	}
	out, _ := json.MarshalIndent(alias, "", "  ")
	return textResult(fmt.Sprintf("Alias %q in snapshot %s:\n%s", args.Name, snapshotID, out)), nil
}

// buildLocationFilter turns a tool's (value, kind, device) into an API filter.
func buildLocationFilter(side, value, kind, device string) (domain.LocationFilter, error) {
	if strings.TrimSpace(value) == "" {
		return domain.LocationFilter{}, fmt.Errorf("%s is required: a host group name, hostname, IP, subnet, device or zone, as %s_type says", side, side)
	}
	if kind == "" {
		kind = "host"
	}
	filterType, ok := locationFilterTypes[strings.ToLower(kind)]
	if !ok {
		return domain.LocationFilter{}, fmt.Errorf("%s_type %q is not supported. Use one of host_group, host, subnet, device, device_group, interface_group, security_zone", side, kind)
	}
	f := domain.LocationFilter{Type: filterType, Value: value}
	switch filterType {
	case "SecurityZoneFilter":
		if device == "" {
			return domain.LocationFilter{}, fmt.Errorf("%s_device is required when %s_type is security_zone: name the firewall that owns zone %q", side, side, value)
		}
		f.Device = device
	case "SubnetLocationFilter":
		f.Device = device
	}
	return f, nil
}

// buildIntentCheck validates the arguments and builds the check definition.
func buildIntentCheck(args RunIntentCheckArgs) (*domain.NewNetworkCheck, error) {
	kind := args.CheckType
	if kind == "" {
		kind = "reachability"
	}
	checkType, ok := checkTypes[strings.ToLower(kind)]
	if !ok {
		return nil, fmt.Errorf("check_type %q is not supported. Use Reachability, Isolation or Existential", args.CheckType)
	}
	from, err := buildLocationFilter("from", args.From, args.FromType, args.FromDevice)
	if err != nil {
		return nil, err
	}
	to, err := buildLocationFilter("to", args.To, args.ToType, args.ToDevice)
	if err != nil {
		return nil, err
	}
	if args.DstPort != "" && args.IPProto == "" {
		return nil, fmt.Errorf("ip_proto is required when dst_port is set: use 6 for TCP or 17 for UDP")
	}

	source := &domain.CheckEndpoint{Location: from}
	header := map[string][]string{}
	if args.IPProto != "" {
		header["ip_proto"] = []string{args.IPProto}
	}
	if args.DstPort != "" {
		header["tp_dst"] = []string{args.DstPort}
	}
	if len(header) > 0 {
		source.Headers = []domain.PacketHeaderFilter{{Type: "PacketFilter", Values: header}}
	}

	return &domain.NewNetworkCheck{
		Name: fmt.Sprintf("forward-mcp temporary %s check", checkType),
		Note: "Created by forward-mcp run_intent_check and deleted when the result is read.",
		Definition: domain.CheckDefinition{
			CheckType: checkType,
			Filters:   domain.PathQuery{From: source, To: &domain.CheckEndpoint{Location: to}},
		},
	}, nil
}

// maxExpandedMembers caps how many members of a host group are checked one by
// one, since each member costs a check per snapshot.
const maxExpandedMembers = 25

// runCheck creates a non-persistent check, reads its diagnosis when it fails,
// and deletes it again whatever happens in between. warning is non-empty when
// the deletion failed, and names the check to remove by hand.
func (s *Service) runCheck(ctx context.Context, snapshotID string, check *domain.NewNetworkCheck) (result *domain.NetworkCheckResult, warning string, err error) {
	created, err := s.forwardClient.CreateCheck(ctx, snapshotID, check, false)
	if err != nil {
		return nil, "", fmt.Errorf("failed to run the %s check in snapshot %s: %w. If a name was not found, check it with find, list_aliases or list_devices", check.Definition.CheckType, snapshotID, err)
	}
	if created == nil || created.ID == "" {
		return nil, "", fmt.Errorf("the Forward API accepted the %s check but returned no check ID, so its result cannot be read. Look for it under Intent Checks in snapshot %s", check.Definition.CheckType, snapshotID)
	}

	defer func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkCleanupTimeout)
		defer cancel()
		if derr := s.forwardClient.DeleteCheck(cctx, snapshotID, created.ID); derr != nil {
			s.logger.Warn("could not delete temporary check %s in snapshot %s: %v", created.ID, snapshotID, derr)
			warning = fmt.Sprintf("Warning: the temporary check %s could not be deleted from snapshot %s (%v). Remove it in the Forward UI under Intent Checks.", created.ID, snapshotID, derr)
		}
	}()

	result = created
	if created.Status == "FAIL" {
		// The diagnosis is returned only when the check is read by ID.
		if full, gerr := s.forwardClient.GetCheck(ctx, snapshotID, created.ID); gerr == nil {
			result = full
		} else {
			s.logger.Warn("could not read the diagnosis of check %s: %v", created.ID, gerr)
		}
	}
	return result, "", nil
}

// RunIntentCheck runs one temporary intent check, or with expand_members one
// per member of a host group.
func (s *Service) RunIntentCheck(ctx context.Context, args RunIntentCheckArgs) (*Result, error) {
	s.logToolCall("run_intent_check", args, nil)
	check, err := buildIntentCheck(args)
	if err != nil {
		return nil, err
	}
	snapshotID, err := s.resolveSnapshotID(ctx, args.NetworkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}
	if args.ExpandMembers {
		return s.runExpandedCheck(ctx, snapshotID, args)
	}

	result, warning, err := s.runCheck(ctx, snapshotID, check)
	if err != nil {
		return nil, err
	}
	text := formatCheckResult(check, snapshotID, result)
	if warning != "" {
		text += "\n" + warning
	}
	return textResult(text), nil
}

// runExpandedCheck checks each member of the host group on one side.
func (s *Service) runExpandedCheck(ctx context.Context, snapshotID string, args RunIntentCheckArgs) (*Result, error) {
	side := ""
	switch {
	case strings.EqualFold(args.FromType, "host_group"):
		side = "from"
	case strings.EqualFold(args.ToType, "host_group"):
		side = "to"
	default:
		return nil, fmt.Errorf("expand_members needs from_type or to_type host_group. Use find or list_aliases to find the group name")
	}
	group := args.From
	if side == "to" {
		group = args.To
	}
	members, err := s.aliasMembers(ctx, snapshotID, group)
	if err != nil {
		return nil, err
	}
	truncated := len(members) > maxExpandedMembers
	if truncated {
		members = members[:maxExpandedMembers]
	}

	var b strings.Builder
	kind := ""
	failed := 0
	for _, m := range members {
		one := args
		one.ExpandMembers = false
		if side == "from" {
			one.From, one.FromType = m.Address, "host"
		} else {
			one.To, one.ToType = m.Address, "host"
		}
		check, err := buildIntentCheck(one)
		if err != nil {
			return nil, err
		}
		kind = check.Definition.CheckType
		result, warning, err := s.runCheck(ctx, snapshotID, check)
		if err != nil {
			fmt.Fprintf(&b, "- %s: ERROR (%v)\n", m, err)
			continue
		}
		if result.Status != "PASS" {
			failed++
		}
		fmt.Fprintf(&b, "- %s: %s, %d violations\n", m, result.Status, result.NumViolations)
		if warning != "" {
			fmt.Fprintf(&b, "  %s\n", warning)
		}
	}

	head := fmt.Sprintf("%s check per member of %s (%s side) in snapshot %s: %d of %d not PASS\n",
		kind, group, side, snapshotID, failed, len(members))
	if truncated {
		head += fmt.Sprintf("Only the first %d members were checked.\n", maxExpandedMembers)
	}
	return textResult(head + b.String()), nil
}

// aliasMember is one host of a host group: its name when known, and the
// address a host filter or path search can take.
type aliasMember struct {
	Name    string
	Address string
}

func (m aliasMember) String() string {
	if m.Name == "" || m.Name == m.Address {
		return m.Address
	}
	return fmt.Sprintf("%s %s", m.Name, m.Address)
}

// aliasMembers resolves a HOSTS alias to its hosts, preferring the resolved
// hosts (name plus address) over the raw values, which may be names or IPs.
func (s *Service) aliasMembers(ctx context.Context, snapshotID, name string) ([]aliasMember, error) {
	raw, err := s.forwardClient.GetAlias(ctx, snapshotID, name)
	if err != nil {
		return nil, fmt.Errorf("failed to read host group %q in snapshot %s: %w. Names are case-sensitive; use find or list_aliases", name, snapshotID, err)
	}
	var alias struct {
		Type          string          `json:"type"`
		Values        json.RawMessage `json:"values"`
		ResolvedValue struct {
			Hosts []struct {
				Name    string   `json:"name"`
				Subnets []string `json:"subnets"`
			} `json:"hosts"`
		} `json:"resolvedValue"`
	}
	if err := json.Unmarshal(raw, &alias); err != nil {
		return nil, fmt.Errorf("host group %q could not be read: %w", name, err)
	}
	if alias.Type != "" && alias.Type != "HOSTS" {
		return nil, fmt.Errorf("%q is a %s alias, not a host group, so it has no hosts to expand", name, alias.Type)
	}

	var members []aliasMember
	for _, h := range alias.ResolvedValue.Hosts {
		if len(h.Subnets) == 0 {
			continue
		}
		members = append(members, aliasMember{Name: h.Name, Address: strings.TrimSuffix(h.Subnets[0], "/32")})
	}
	if len(members) == 0 {
		var values []string
		_ = json.Unmarshal(alias.Values, &values)
		for _, v := range values {
			members = append(members, aliasMember{Address: strings.TrimSuffix(v, "/32")})
		}
	}
	if len(members) == 0 {
		return nil, fmt.Errorf("host group %q in snapshot %s has no members", name, snapshotID)
	}
	sort.Slice(members, func(i, j int) bool { return members[i].Address < members[j].Address })
	return members, nil
}

// formatCheckResult renders a check result for the model.
func formatCheckResult(check *domain.NewNetworkCheck, snapshotID string, r *domain.NetworkCheckResult) string {
	def := check.Definition
	var b strings.Builder
	fmt.Fprintf(&b, "%s check in snapshot %s: %s\n", def.CheckType, snapshotID, r.Status)
	fmt.Fprintf(&b, "From: %s %s\n", def.Filters.From.Location.Type, def.Filters.From.Location.Value)
	fmt.Fprintf(&b, "To:   %s %s\n", def.Filters.To.Location.Type, def.Filters.To.Location.Value)
	for _, h := range def.Filters.From.Headers {
		for k, v := range h.Values {
			fmt.Fprintf(&b, "Header %s = %s\n", k, strings.Join(v, ","))
		}
	}
	fmt.Fprintf(&b, "Violations: %d\n", r.NumViolations)

	switch r.Status {
	case "PASS":
		switch def.CheckType {
		case "Reachability":
			b.WriteString("Every flow matching the source, destination and headers is delivered.\n")
		case "Isolation":
			b.WriteString("No flow matching the source, destination and headers is delivered.\n")
		default:
			b.WriteString("At least one matching flow is delivered.\n")
		}
	case "FAIL":
		if d := r.Diagnosis; d != nil {
			if d.Summary != "" {
				fmt.Fprintf(&b, "Diagnosis: %s\n", d.Summary)
			}
			for i, det := range d.Details {
				fmt.Fprintf(&b, "Finding %d: %s\n", i+1, det.Query)
				if len(det.References) > 0 && string(det.References) != "null" {
					fmt.Fprintf(&b, "  References: %s\n", det.References)
				}
			}
			if d.DetailsIncomplete {
				b.WriteString("The diagnosis is incomplete; trace a failing pair with search_paths for the full hop list.\n")
			}
		} else {
			b.WriteString("No diagnosis was returned; trace a failing pair with search_paths to see where it is dropped.\n")
		}
	case "ERROR", "TIMEOUT":
		b.WriteString("The check did not finish. Narrow the source or destination, or retry.\n")
	}
	return b.String()
}

// GetDeviceFile lists a device's collected files, or returns one file's text.
func (s *Service) GetDeviceFile(ctx context.Context, args GetDeviceFileArgs) (*Result, error) {
	s.logToolCall("get_device_file", args, nil)
	if err := s.validateNonEmpty("device", args.Device); err != nil {
		return nil, fmt.Errorf("%w. Use list_devices to find device names", err)
	}
	snapshotID, err := s.resolveSnapshotID(ctx, args.NetworkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}

	if args.FileName == "" {
		files, err := s.forwardClient.GetDeviceFiles(ctx, snapshotID, args.Device)
		if err != nil {
			return nil, fmt.Errorf("failed to list the files of device %s in snapshot %s: %w. Use list_devices to check the name", args.Device, snapshotID, err)
		}
		if len(files) == 0 {
			return textResult(fmt.Sprintf("Device %s has no collected files in snapshot %s.", args.Device, snapshotID)), nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d files collected from %s in snapshot %s:\n", len(files), args.Device, snapshotID)
		for _, f := range files {
			fmt.Fprintf(&b, "- %s (%d bytes)", f.Name, f.Bytes)
			if f.Command != "" {
				fmt.Fprintf(&b, " from %q", f.Command)
			}
			b.WriteString("\n")
		}
		b.WriteString("Pass file_name to read one, and match to filter its lines.")
		return textResult(b.String()), nil
	}

	content, err := s.forwardClient.GetDeviceFileContent(ctx, snapshotID, args.Device, args.FileName)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s from device %s in snapshot %s: %w. Omit file_name to list the device's files", args.FileName, args.Device, snapshotID, err)
	}

	limit := args.MaxBytes
	if limit <= 0 {
		limit = defaultDeviceFileBytes
	}
	if limit > maxDeviceFileBytes {
		limit = maxDeviceFileBytes
	}

	header := fmt.Sprintf("%s on %s, snapshot %s", args.FileName, args.Device, snapshotID)
	if args.Match != "" {
		content = matchingLines(content, args.Match)
		if content == "" {
			return textResult(fmt.Sprintf("%s: no line contains %q.", header, args.Match)), nil
		}
		header += fmt.Sprintf(", lines containing %q", args.Match)
	}
	if len(content) > limit {
		return textResult(fmt.Sprintf("%s (first %d of %d bytes; raise max_bytes or use match to see more):\n%s", header, limit, len(content), content[:limit])), nil
	}
	return textResult(fmt.Sprintf("%s:\n%s", header, content)), nil
}

// matchingLines returns the lines of text that contain match, ignoring case,
// each prefixed with its 1-based line number.
func matchingLines(text, match string) string {
	needle := strings.ToLower(match)
	var b strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(strings.ToLower(line), needle) {
			fmt.Fprintf(&b, "%d: %s\n", i+1, line)
		}
	}
	return b.String()
}
