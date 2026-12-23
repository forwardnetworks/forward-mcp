package domain

import "encoding/json"

// Alias, intent-check and device-file types for the Forward API.
//
// Aliases (Host Groups, Device Groups, Interface Groups, Header Sets, Logical
// Networks) are carried as raw JSON: the published schema lists only name,
// type and creator, while the API also returns the members, and a typed
// struct would silently drop the fields that answer "what is in this group".

// NewNetworkCheck is the body of POST /api/snapshots/{snapshotId}/checks.
type NewNetworkCheck struct {
	Definition CheckDefinition `json:"definition"`
	Name       string          `json:"name,omitempty"`
	Note       string          `json:"note,omitempty"`
}

// CheckDefinition is a path-based intent check: Reachability, Isolation or
// Existential. Predefined, NQE and query-string checks are not modelled.
type CheckDefinition struct {
	CheckType string    `json:"checkType"`
	Filters   PathQuery `json:"filters"`
}

// PathQuery selects the traffic a check is about.
type PathQuery struct {
	From *CheckEndpoint `json:"from,omitempty"`
	To   *CheckEndpoint `json:"to,omitempty"`
}

// CheckEndpoint is where traffic enters (from) or leaves (to), and the packet
// headers it carries.
type CheckEndpoint struct {
	Location LocationFilter       `json:"location"`
	Headers  []PacketHeaderFilter `json:"headers,omitempty"`
}

// LocationFilter is one of the API's location filters, selected by Type:
// HostFilter, HostAliasFilter, DeviceFilter, DeviceAliasFilter,
// InterfaceAliasFilter, SubnetLocationFilter or SecurityZoneFilter. Device is
// required by SecurityZoneFilter and optional for SubnetLocationFilter.
type LocationFilter struct {
	Type   string `json:"type"`
	Value  string `json:"value"`
	Device string `json:"device,omitempty"`
}

// PacketHeaderFilter matches header values, for example
// {"ip_proto": ["6"], "tp_dst": ["3306"]}.
type PacketHeaderFilter struct {
	Type   string              `json:"type"`
	Values map[string][]string `json:"values"`
}

// NetworkCheckResult is a check and its outcome; Diagnosis is present only
// when the check is fetched by ID.
type NetworkCheckResult struct {
	ID                      string          `json:"id"`
	Name                    string          `json:"name,omitempty"`
	Status                  string          `json:"status"`
	NumViolations           int64           `json:"numViolations"`
	ExecutionDurationMillis int64           `json:"executionDurationMillis,omitempty"`
	Diagnosis               *CheckDiagnosis `json:"diagnosis,omitempty"`
}

// CheckDiagnosis explains a failed check.
type CheckDiagnosis struct {
	Summary           string                 `json:"summary,omitempty"`
	DetailsIncomplete bool                   `json:"detailsIncomplete,omitempty"`
	Details           []CheckDiagnosisDetail `json:"details,omitempty"`
}

// CheckDiagnosisDetail is one finding: the path query that reproduces it and
// the objects it refers to, kept raw because their shape varies by finding.
type CheckDiagnosisDetail struct {
	Query      string          `json:"query,omitempty"`
	References json.RawMessage `json:"references,omitempty"`
}

// DeviceFile is one data file collected from a device.
type DeviceFile struct {
	Name    string `json:"name"`
	Bytes   int64  `json:"bytes"`
	Command string `json:"command,omitempty"`
}
