package usecases

import (
	"context"
	"encoding/json"
	"fmt"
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

// RunIntentCheck creates a non-persistent intent check, reads its result and
// diagnosis, and deletes it again, whatever happens in between.
func (s *Service) RunIntentCheck(ctx context.Context, args RunIntentCheckArgs) (res *Result, err error) {
	s.logToolCall("run_intent_check", args, nil)
	check, err := buildIntentCheck(args)
	if err != nil {
		return nil, err
	}
	snapshotID, err := s.resolveSnapshotID(ctx, args.NetworkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}

	created, err := s.forwardClient.CreateCheck(ctx, snapshotID, check, false)
	if err != nil {
		return nil, fmt.Errorf("failed to run the %s check in snapshot %s: %w. If a name was not found, check it with list_aliases or list_devices", check.Definition.CheckType, snapshotID, err)
	}
	if created == nil || created.ID == "" {
		return nil, fmt.Errorf("the Forward API accepted the %s check but returned no check ID, so its result cannot be read. Look for it under Intent Checks in snapshot %s", check.Definition.CheckType, snapshotID)
	}

	cleanup := ""
	defer func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), checkCleanupTimeout)
		defer cancel()
		if derr := s.forwardClient.DeleteCheck(cctx, snapshotID, created.ID); derr != nil {
			s.logger.Warn("run_intent_check: could not delete temporary check %s in snapshot %s: %v", created.ID, snapshotID, derr)
			cleanup = fmt.Sprintf("\n\nWarning: the temporary check %s could not be deleted from snapshot %s (%v). Remove it in the Forward UI under Intent Checks.", created.ID, snapshotID, derr)
		}
		if res != nil {
			res.Text += cleanup
		}
	}()

	result := created
	if created.Status == "FAIL" {
		// The diagnosis is returned only when the check is read by ID.
		if full, gerr := s.forwardClient.GetCheck(ctx, snapshotID, created.ID); gerr == nil {
			result = full
		} else {
			s.logger.Warn("run_intent_check: could not read the diagnosis of check %s: %v", created.ID, gerr)
		}
	}
	return textResult(formatCheckResult(check, snapshotID, result)), nil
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
