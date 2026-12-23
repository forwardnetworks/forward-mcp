package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/forward-mcp/internal/domain"
)

// find resolves a user's noun to the Forward object it names. A name such as
// ATL-WEB-servers may be an alias, an inferred host, a security zone, a device,
// a device tag or a location; the Forward UI search covers them all, but the
// public API has no search endpoint, so find reads each kind and matches here.

const (
	defaultFindLimit = 20
	maxFindLimit     = 100
)

const findHostsQuery = `foreach d in network.devices
foreach h in d.hosts
select { device: d.name, name: h.name, addresses: h.addresses, mac: h.macAddress, interfaces: h.interfaces, zones: h.securityZones }`

const findDevicesQuery = `foreach d in network.devices
select { name: d.name, vendor: d.platform.vendor, os: d.platform.os, tags: d.tagNames }`

type findHost struct {
	Device     string   `json:"device"`
	Name       *string  `json:"name"`
	Addresses  []string `json:"addresses"`
	MAC        *string  `json:"mac"`
	Interfaces []string `json:"interfaces"`
	Zones      []struct {
		DeviceName string `json:"deviceName"`
		Zone       string `json:"zone"`
	} `json:"zones"`
}

type findDevice struct {
	Name   string   `json:"name"`
	Vendor string   `json:"vendor"`
	OS     string   `json:"os"`
	Tags   []string `json:"tags"`
}

// Find resolves a name or address to the aliases, hosts, zones, devices, tags
// and locations it matches, with how to use each in other tools.
func (s *Service) Find(ctx context.Context, args FindArgs) (*Result, error) {
	s.logToolCall("find", args, nil)
	q := strings.TrimSpace(args.Query)
	if q == "" {
		return nil, fmt.Errorf("query is required: a name, IP address or MAC address, for example ATL-WEB-servers or 10.55.101.11")
	}
	limit := args.Limit
	if limit <= 0 {
		limit = defaultFindLimit
	}
	if limit > maxFindLimit {
		limit = maxFindLimit
	}
	networkID := s.getNetworkID(ctx, args.NetworkID)
	if err := s.validateNetworkID(networkID); err != nil {
		return nil, err
	}
	snapshotID, err := s.resolveSnapshotID(ctx, networkID, args.SnapshotID)
	if err != nil {
		return nil, err
	}
	needle := foldName(q)

	var sections []string
	var problems []string
	add := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		total := len(lines)
		if total > limit {
			lines = append(lines[:limit], fmt.Sprintf("... %d more; narrow the query or raise limit", total-limit))
		}
		sections = append(sections, fmt.Sprintf("%s (%d):\n%s", title, total, strings.Join(lines, "\n")))
	}

	// Aliases
	if raw, err := s.forwardClient.GetAliases(ctx, snapshotID); err != nil {
		problems = append(problems, fmt.Sprintf("aliases could not be read: %v", err))
	} else {
		var body struct {
			Aliases []struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"aliases"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			problems = append(problems, fmt.Sprintf("aliases could not be read: %v", err))
		}
		var lines []string
		for _, a := range body.Aliases {
			if strings.Contains(foldName(a.Name), needle) {
				lines = append(lines, fmt.Sprintf("- %s (%s alias). %s", a.Name, a.Type, aliasUsage(a.Name, a.Type)))
			}
		}
		sort.Strings(lines)
		add("Aliases", lines)
	}

	// Hosts and the security zones they sit in
	var hosts []findHost
	if err := s.nqeRows(ctx, networkID, snapshotID, findHostsQuery, &hosts); err != nil {
		problems = append(problems, fmt.Sprintf("hosts could not be read: %v", err))
	}
	var hostLines []string
	zones := map[string]int{} // "zone\x00firewall" -> hosts in it
	for _, h := range hosts {
		for _, z := range h.Zones {
			if strings.Contains(foldName(z.Zone), needle) {
				zones[z.Zone+"\x00"+z.DeviceName]++
			}
		}
		if hostMatches(h, strings.TrimSpace(args.Query), needle) {
			hostLines = append(hostLines, "- "+describeHost(h))
		}
	}
	sort.Strings(hostLines)
	add("Hosts", hostLines)

	var zoneLines []string
	for k, n := range zones {
		parts := strings.SplitN(k, "\x00", 2)
		zoneLines = append(zoneLines, fmt.Sprintf("- %s on %s, %d known hosts. Use from_type=security_zone with from_device=%s.", parts[0], parts[1], n, parts[1]))
	}
	sort.Strings(zoneLines)
	add("Security zones", zoneLines)

	// Devices and device tags
	var devices []findDevice
	if err := s.nqeRows(ctx, networkID, snapshotID, findDevicesQuery, &devices); err != nil {
		problems = append(problems, fmt.Sprintf("devices could not be read: %v", err))
	}
	var deviceLines []string
	tags := map[string]int{}
	for _, d := range devices {
		if strings.Contains(foldName(d.Name), needle) {
			deviceLines = append(deviceLines, fmt.Sprintf("- %s (%s %s). Use as from with from_type=device, or as device in get_device_file.", d.Name, d.Vendor, d.OS))
		}
		for _, t := range d.Tags {
			if strings.Contains(foldName(t), needle) {
				tags[t]++
			}
		}
	}
	sort.Strings(deviceLines)
	add("Devices", deviceLines)
	var tagLines []string
	for t, n := range tags {
		tagLines = append(tagLines, fmt.Sprintf("- %s, on %d devices. Find them with run_nqe_query over d.tagNames.", t, n))
	}
	sort.Strings(tagLines)
	add("Device tags", tagLines)

	// Locations
	if locs, err := s.forwardClient.GetLocations(ctx, networkID); err != nil {
		problems = append(problems, fmt.Sprintf("locations could not be read: %v", err))
	} else {
		var lines []string
		for _, l := range locs {
			if strings.Contains(foldName(l.Name), needle) || strings.EqualFold(l.ID, q) {
				lines = append(lines, fmt.Sprintf("- %s (location %s)", l.Name, l.ID))
			}
		}
		sort.Strings(lines)
		add("Locations", lines)
	}

	var b strings.Builder
	if len(sections) == 0 {
		fmt.Fprintf(&b, "Nothing in snapshot %s matches %q: no alias, host, zone, device, tag or location.", snapshotID, q)
		b.WriteString(" Try part of the name, or search configuration text with search_configs.")
	} else {
		fmt.Fprintf(&b, "Matches for %q in snapshot %s:\n\n%s", q, snapshotID, strings.Join(sections, "\n\n"))
	}
	if len(problems) > 0 {
		fmt.Fprintf(&b, "\n\nNot searched: %s.", strings.Join(problems, "; "))
	}
	return textResult(b.String()), nil
}

// nqeRows runs an NQE query and decodes its rows into out.
func (s *Service) nqeRows(ctx context.Context, networkID, snapshotID, query string, out any) error {
	res, err := s.forwardClient.RunNQEQueryByString(ctx, &domain.NQEQueryParams{
		NetworkID: networkID, SnapshotID: snapshotID, Query: query,
		Options: &domain.NQEQueryOptions{Limit: 10000},
	})
	if err != nil {
		return err
	}
	data, err := json.Marshal(res.Items)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// foldName lowercases a name and treats _ and space as -, so ATL_DB and
// atl-db find each other: Forward object names mix all three.
func foldName(s string) string {
	return strings.NewReplacer("_", "-", " ", "-").Replace(strings.ToLower(s))
}

// hostMatches matches a host by name substring (q folded as needle), or by
// exact IP or MAC (q as typed).
func hostMatches(h findHost, q, needle string) bool {
	if h.Name != nil && strings.Contains(foldName(*h.Name), needle) {
		return true
	}
	if h.MAC != nil && strings.EqualFold(*h.MAC, q) {
		return true
	}
	for _, a := range h.Addresses {
		if strings.EqualFold(a, q) || strings.EqualFold(strings.TrimSuffix(a, "/32"), q) {
			return true
		}
	}
	return false
}

func describeHost(h findHost) string {
	name := "(no name)"
	if h.Name != nil && *h.Name != "" {
		name = *h.Name
	}
	addrs := make([]string, len(h.Addresses))
	for i, a := range h.Addresses {
		addrs[i] = strings.TrimSuffix(a, "/32")
	}
	where := h.Device
	if len(h.Interfaces) > 0 {
		where += " " + strings.Join(h.Interfaces, ",")
	}
	var zs []string
	for _, z := range h.Zones {
		zs = append(zs, fmt.Sprintf("%s on %s", z.Zone, z.DeviceName))
	}
	zone := ""
	if len(zs) > 0 {
		zone = ", zone " + strings.Join(zs, "; ")
	}
	ip := strings.Join(addrs, ",")
	return fmt.Sprintf("%s %s, attached to %s%s. Use %s as src_ip, or from with from_type=host.", name, ip, where, zone, firstOr(addrs, name))
}

func firstOr(list []string, fallback string) string {
	if len(list) > 0 {
		return list[0]
	}
	return fallback
}

// aliasUsage says how an alias of each type is used in other tools.
func aliasUsage(name, typ string) string {
	switch typ {
	case "HOSTS":
		return "get_alias shows its hosts; use from_type=host_group in run_intent_check (expand_members for a per-host answer) or compare_reachability."
	case "DEVICES":
		return "Use from_type=device_group in run_intent_check."
	case "INTERFACES":
		return "Use from_type=interface_group in run_intent_check."
	case "HEADERS":
		return fmt.Sprintf("A header set; get_alias %s shows the addresses and ports it stands for.", name)
	}
	return "get_alias shows its definition."
}
