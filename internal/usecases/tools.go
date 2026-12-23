package usecases

// Network Management Tool Arguments
type ListNetworksArgs struct {
	Limit      int  `json:"limit,omitempty" jsonschema:"Maximum number of networks to return (default: 25, max: 100)"`
	Offset     int  `json:"offset,omitempty" jsonschema:"Number of networks to skip (default: 0)"`
	AllResults bool `json:"all_results,omitempty" jsonschema:"If true, fetch all networks using pagination and store in memory system"`
}

type CreateNetworkArgs struct {
	Name        string `json:"name" jsonschema:"Name of the network. Required."`
	Description string `json:"description,omitempty" jsonschema:"Description of the network. Optional."`
}

type DeleteNetworkArgs struct {
	NetworkID string `json:"network_id" jsonschema:"ID of the network to delete"`
}

type UpdateNetworkArgs struct {
	NetworkID   string `json:"network_id" jsonschema:"Network ID to update. Required."`
	Name        string `json:"name,omitempty" jsonschema:"New name for the network. Optional; at least one of name or description required."`
	Description string `json:"description,omitempty" jsonschema:"New description for the network. Optional; at least one of name or description required."`
}

// NQE Tool Arguments
type RunNQEQueryByIDArgs struct {
	NetworkID          string                 `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	QueryID            string                 `json:"query_id" jsonschema:"Query ID from NQE library. Required. Use list_nqe_queries or search_nqe_queries to find query IDs."`
	SnapshotID         string                 `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	CommitID           string                 `json:"commit_id,omitempty" jsonschema:"Commit ID for specific query version. Optional."`
	UseLatestDataFiles bool                   `json:"use_latest_data_files,omitempty" jsonschema:"Use latest uploaded data files instead of snapshot versions. Optional."`
	Parameters         map[string]interface{} `json:"parameters,omitempty" jsonschema:"Query parameters for dynamic queries. Optional; depends on query definition."`
	Options            *NQEQueryOptions       `json:"options,omitempty" jsonschema:"Query options for sorting, filtering, pagination. Optional."`
	AllResults         bool                   `json:"all_results,omitempty" jsonschema:"If true, fetch all results with automatic pagination. Optional; default false."`
	Columns            []string               `json:"columns,omitempty" jsonschema:"Return only these columns. Optional. Cuts output size."`

	dropEmpty bool // internal: leave out null and empty values from each row
}

// RunNQEQueryTextArgs represents arguments for running NQE source text.
type RunNQEQueryTextArgs struct {
	NetworkID  string           `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	Query      string           `json:"query" jsonschema:"NQE source text to run. Required. Example: foreach d in network.devices select {name: d.name}"`
	SnapshotID string           `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Options    *NQEQueryOptions `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional. Use limit and offset to page; the result states the total row count."`
}

type CompareNQEResultsArgs struct {
	BeforeSnapshotID string                 `json:"before_snapshot_id" jsonschema:"Base snapshot ID to compare from. Required."`
	AfterSnapshotID  string                 `json:"after_snapshot_id" jsonschema:"Target snapshot ID to compare to. Required."`
	QueryID          string                 `json:"query_id" jsonschema:"Query ID from NQE library. Required."`
	CommitID         string                 `json:"commit_id,omitempty" jsonschema:"Commit ID for specific query version. Optional."`
	Parameters       map[string]interface{} `json:"parameters,omitempty" jsonschema:"Query parameters. Optional."`
	Options          *NQEQueryOptions       `json:"options,omitempty" jsonschema:"Query options for sorting, filtering, pagination. Optional."`
}

type NQEQueryOptions struct {
	Limit   int               `json:"limit,omitempty" jsonschema:"Maximum number of rows to return"`
	Offset  int               `json:"offset,omitempty" jsonschema:"Number of rows to skip"`
	SortBy  []NQESortBy       `json:"sort_by,omitempty" jsonschema:"Sorting criteria for results"`
	Filters []NQEColumnFilter `json:"filters,omitempty" jsonschema:"Column filters to apply"`
	Format  string            `json:"format,omitempty" jsonschema:"Output format for results"`
}

type NQESortBy struct {
	ColumnName string `json:"column_name" jsonschema:"Name of the column to sort by"`
	Order      string `json:"order" jsonschema:"Sort order (ASC or DESC)"`
}

type NQEColumnFilter struct {
	ColumnName string `json:"column_name" jsonschema:"Name of the column to filter"`
	Value      string `json:"value" jsonschema:"Value to filter by"`
}

type ListNQEQueriesArgs struct {
	Directory string `json:"directory,omitempty" jsonschema:"Filter queries by directory (e.g. '/L3/Advanced/')"`
}

// Device Management Tool Arguments
type ListDevicesArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"ID of the network"`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Specific snapshot ID (optional)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of devices to return"`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of devices to skip"`
}

type GetDeviceLocationsArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"ID of the network"`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of device locations to return (default: 25, max: 100)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of device locations to skip (default: 0)"`
	AllResults bool   `json:"all_results,omitempty" jsonschema:"If true, fetch all device locations using pagination and store in memory system"`
}

// Snapshot Management Tool Arguments
type ListSnapshotsArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"Network ID. Required."`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of snapshots to return. Optional; default 25, max 100."`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of snapshots to skip for pagination. Optional; default 0."`
	AllResults bool   `json:"all_results,omitempty" jsonschema:"If true, fetch all snapshots with automatic pagination and store in memory. Optional; default false."`
}

type GetLatestSnapshotArgs struct {
	NetworkID string `json:"network_id" jsonschema:"ID of the network"`
}

type DeleteSnapshotArgs struct {
	SnapshotID string `json:"snapshot_id" jsonschema:"ID of the snapshot to delete"`
}

// Location Management Tool Arguments
type ListLocationsArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"ID of the network"`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of locations to return (default: 25, max: 100)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of locations to skip (default: 0)"`
	AllResults bool   `json:"all_results,omitempty" jsonschema:"If true, fetch all locations using pagination and store in memory system"`
}

type CreateLocationArgs struct {
	NetworkID     string  `json:"network_id" jsonschema:"ID of the network"`
	ID            string  `json:"id,omitempty" jsonschema:"Optional custom ID for the location (if not provided, a numeric ID will be assigned)"`
	Name          string  `json:"name" jsonschema:"Name of the location"`
	Lat           float64 `json:"lat" jsonschema:"Latitude coordinate (angle from -90 to +90 degrees)"`
	Lng           float64 `json:"lng" jsonschema:"Longitude coordinate (angle from -180 to +180 degrees)"`
	City          string  `json:"city,omitempty" jsonschema:"Name of the closest city"`
	AdminDivision string  `json:"adminDivision,omitempty" jsonschema:"Administrative division (state, province, etc.)"`
	Country       string  `json:"country,omitempty" jsonschema:"Country name"`
}

type UpdateLocationArgs struct {
	NetworkID     string   `json:"network_id" jsonschema:"ID of the network"`
	LocationID    string   `json:"location_id" jsonschema:"ID of the location to update"`
	Name          string   `json:"name,omitempty" jsonschema:"New name for the location"`
	Lat           *float64 `json:"lat,omitempty" jsonschema:"New latitude coordinate (angle from -90 to +90 degrees)"`
	Lng           *float64 `json:"lng,omitempty" jsonschema:"New longitude coordinate (angle from -180 to +180 degrees)"`
	City          string   `json:"city,omitempty" jsonschema:"Name of the closest city"`
	AdminDivision string   `json:"adminDivision,omitempty" jsonschema:"Administrative division (state, province, etc.)"`
	Country       string   `json:"country,omitempty" jsonschema:"Country name"`
}

type DeleteLocationArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"ID of the network"`
	LocationID string `json:"location_id" jsonschema:"ID of the location to delete"`
}

type UpdateDeviceLocationsArgs struct {
	NetworkID string            `json:"network_id" jsonschema:"ID of the network"`
	Locations map[string]string `json:"locations" jsonschema:"Map of device IDs to location IDs"`
}

// Bulk create/update locations using PATCH
type CreateLocationsBulkArgs struct {
	NetworkID string                   `json:"network_id" jsonschema:"ID of the network"`
	Locations []CreateLocationItemArgs `json:"locations" jsonschema:"Array of locations to create or update"`
}

type CreateLocationItemArgs struct {
	ID            string   `json:"id,omitempty" jsonschema:"ID of existing location to update (if not provided, creates new location)"`
	Name          string   `json:"name,omitempty" jsonschema:"Name of the location (required if id not provided)"`
	Lat           *float64 `json:"lat,omitempty" jsonschema:"Latitude (-90 to +90)"`
	Lng           *float64 `json:"lng,omitempty" jsonschema:"Longitude (-180 to +180)"`
	City          string   `json:"city,omitempty" jsonschema:"Name of the closest city"`
	AdminDivision string   `json:"adminDivision,omitempty" jsonschema:"Administrative division (state, province, etc.)"`
	Country       string   `json:"country,omitempty" jsonschema:"Country name"`
}

// First-Class Query Tool Arguments - Critical Network Operations
type GetDeviceBasicInfoArgs struct {
	NetworkID  string           `json:"network_id" jsonschema:"Network ID. Required."`
	SnapshotID string           `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Options    *NQEQueryOptions `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional."`
	Compact    bool             `json:"compact,omitempty" jsonschema:"If true, return only Device, Type, Vendor, OS and OS Version, and leave out empty values. Cuts output size several times. Optional; default false."`
}

type GetDeviceHardwareArgs struct {
	NetworkID  string           `json:"network_id" jsonschema:"Network ID. Required."`
	SnapshotID string           `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Options    *NQEQueryOptions `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional."`
}

type GetHardwareSupportArgs struct {
	NetworkID  string           `json:"network_id" jsonschema:"Network ID. Required."`
	SnapshotID string           `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Options    *NQEQueryOptions `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional."`
}

type GetOSSupportArgs struct {
	NetworkID  string           `json:"network_id" jsonschema:"Network ID. Required."`
	SnapshotID string           `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Options    *NQEQueryOptions `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional."`
}

// SearchConfigsArgs represents arguments for configuration search
type SearchConfigsArgs struct {
	NetworkID    string                 `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID   string                 `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	SearchTerm   string                 `json:"search_term" jsonschema:"Text pattern to search for in configurations. Required. Supports hierarchical format with indentation."`
	DeviceFilter string                 `json:"device_filter,omitempty" jsonschema:"Device name glob patterns, comma-separated, such as sjc-* or ar01,ar02. Case-sensitive; * is a wildcard and regular expressions do not work. Optional; searches all devices if omitted."`
	Parameters   map[string]interface{} `json:"parameters,omitempty" jsonschema:"Additional query parameters. Optional."`
	Options      *NQEQueryOptions       `json:"options,omitempty" jsonschema:"Query options for pagination, sorting, filtering. Optional."`
	AllResults   bool                   `json:"all_results,omitempty" jsonschema:"If true, fetch all results with automatic pagination and store in memory. Optional; default false."`
}

// GetConfigDiffArgs represents arguments for configuration comparison
type GetConfigDiffArgs struct {
	NetworkID      string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	BeforeSnapshot string `json:"before_snapshot" jsonschema:"Earlier snapshot ID. Required. Use list_snapshots to find snapshot IDs."`
	AfterSnapshot  string `json:"after_snapshot" jsonschema:"Later snapshot ID. Required."`
	DeviceFilter   string `json:"device_filter,omitempty" jsonschema:"Device name glob patterns, comma-separated, such as sjc-* or ar01,ar02. Case-sensitive; * is a wildcard. Optional; compares all devices if omitted."`
	MaxLines       int    `json:"max_lines,omitempty" jsonschema:"Maximum changed lines to return across all devices. Optional; default 300, max 2000. Counts are always complete."`
}

// Prompt Workflow Arguments
type NQEDiscoveryArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID for tracking workflow state"`
}

type NetworkDiscoveryArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID for tracking workflow state"`
}

// Resource Arguments
type NetworkContextArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

// Default Settings Management argument structures
type GetDefaultSettingsArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

type SetDefaultNetworkArgs struct {
	NetworkIdentifier string `json:"network_identifier" jsonschema:"Network identifier (ID or name) to set as default"`
}

// Semantic Cache and AI Enhancement Args
type GetCacheStatsArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

type SuggestSimilarQueriesArgs struct {
	Query string `json:"query" jsonschema:"Query text to find similar queries for"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of suggestions to return (default: 5)"`
}

type ClearCacheArgs struct {
	ClearAll bool `json:"clear_all,omitempty" jsonschema:"Clear all cache entries instead of just expired ones"`
}

// AI-Powered Query Discovery Tools

// SearchNQEQueriesArgs represents arguments for intelligent query search
type SearchNQEQueriesArgs struct {
	Query       string `json:"query" jsonschema:"Natural language description of analysis task. Required. Be specific for best results. Examples: 'AWS security vulnerabilities', 'BGP routing issues', 'interface utilization'."`
	Limit       int    `json:"limit,omitempty" jsonschema:"Maximum number of query suggestions to return. Optional; default 10, max 50."`
	Category    string `json:"category,omitempty" jsonschema:"Filter by category. Options: 'Cloud', 'L3', 'Security', 'Device'. Optional."`
	Subcategory string `json:"subcategory,omitempty" jsonschema:"Filter by subcategory. Examples: 'AWS', 'BGP', 'ACL', 'OSPF'. Optional."`
	IncludeCode bool   `json:"include_code,omitempty" jsonschema:"Include NQE source code in results. Optional; default false. Warning: increases response size significantly."`
}

// InitializeQueryIndexArgs represents arguments for building the AI query index
type InitializeQueryIndexArgs struct {
	RebuildIndex       bool `json:"rebuild_index,omitempty" jsonschema:"Force rebuild of the query index from spec file (default: false). Only needed if spec file has been updated."`
	GenerateEmbeddings bool `json:"generate_embeddings,omitempty" jsonschema:"Generate new AI embeddings for semantic search (default: false). Requires OpenAI API key and takes several minutes. Creates offline cache for fast searches."`
}

// Database Hydration Tools Arguments
type HydrateDatabaseArgs struct {
	ForceRefresh         bool  `json:"force_refresh,omitempty" jsonschema:"Force refresh all queries from API even if database has data (default: false)"`
	EnhancedMode         *bool `json:"enhanced_mode,omitempty" jsonschema:"Fetch each query's intent and commit metadata, not just its path. Optional; default true."`
	MaxRetries           int   `json:"max_retries,omitempty" jsonschema:"Maximum number of retry attempts for API calls (default: 3)"`
	RegenerateEmbeddings bool  `json:"regenerate_embeddings,omitempty" jsonschema:"Automatically regenerate AI embeddings after hydration for improved semantic search (default: false)"`
}

type RefreshQueryIndexArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

type GetDatabaseStatusArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

// Memory Management Tools Arguments
type CreateEntityArgs struct {
	Name     string                 `json:"name" jsonschema:"Name of the entity"`
	Type     string                 `json:"type" jsonschema:"Type of the entity (e.g., 'user', 'network', 'device', 'project')"`
	Metadata map[string]interface{} `json:"metadata,omitempty" jsonschema:"Additional metadata for the entity"`
}

type CreateRelationArgs struct {
	FromID     string                 `json:"from_id" jsonschema:"ID of the source entity"`
	ToID       string                 `json:"to_id" jsonschema:"ID of the target entity"`
	Type       string                 `json:"type" jsonschema:"Type of the relation (e.g., 'owns', 'manages', 'depends_on')"`
	Properties map[string]interface{} `json:"properties,omitempty" jsonschema:"Properties of the relation"`
}

type AddObservationArgs struct {
	EntityID string                 `json:"entity_id" jsonschema:"ID of the entity to add observation to"`
	Content  string                 `json:"content" jsonschema:"Content of the observation"`
	Type     string                 `json:"type" jsonschema:"Type of the observation (e.g., 'note', 'preference', 'behavior')"`
	Metadata map[string]interface{} `json:"metadata,omitempty" jsonschema:"Additional metadata for the observation"`
}

type SearchEntitiesArgs struct {
	Query      string `json:"query,omitempty" jsonschema:"Search query to find entities by name or observation content"`
	EntityType string `json:"entity_type,omitempty" jsonschema:"Filter by entity type"`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum number of results to return (default: 50)"`
}

type GetEntityArgs struct {
	Identifier string `json:"identifier" jsonschema:"Entity ID or name to retrieve"`
}

type GetRelationsArgs struct {
	EntityID     string `json:"entity_id" jsonschema:"ID of the entity to get relations for"`
	RelationType string `json:"relation_type,omitempty" jsonschema:"Filter by relation type"`
	Limit        int    `json:"limit,omitempty" jsonschema:"Maximum number of relations to return (default: 25, max: 100)"`
	Offset       int    `json:"offset,omitempty" jsonschema:"Number of relations to skip (default: 0)"`
	AllResults   bool   `json:"all_results,omitempty" jsonschema:"If true, fetch all relations using pagination and store in memory system"`
}

type GetObservationsArgs struct {
	EntityID        string `json:"entity_id" jsonschema:"ID of the entity to get observations for"`
	ObservationType string `json:"observation_type,omitempty" jsonschema:"Filter by observation type"`
	Limit           int    `json:"limit,omitempty" jsonschema:"Maximum number of observations to return (default: 25, max: 100)"`
	Offset          int    `json:"offset,omitempty" jsonschema:"Number of observations to skip (default: 0)"`
	AllResults      bool   `json:"all_results,omitempty" jsonschema:"If true, fetch all observations using pagination and store in memory system"`
}

type DeleteEntityArgs struct {
	EntityID string `json:"entity_id" jsonschema:"ID of the entity to delete"`
}

type DeleteRelationArgs struct {
	RelationID string `json:"relation_id" jsonschema:"ID of the relation to delete"`
}

type DeleteObservationArgs struct {
	ObservationID string `json:"observation_id" jsonschema:"ID of the observation to delete"`
}

type GetMemoryStatsArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

// API Analytics Tools Arguments
type GetQueryAnalyticsArgs struct {
	NetworkID string `json:"network_id" jsonschema:"Network ID to get analytics for"`
}

// Instance Management Tool Arguments
type ListInstanceIDsArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

// For the config search tool schema/registration:
// Update the description or prompt to include:
//
// "To create a block pattern, use triple backticks (```) to start and end the pattern, and indent lines to show hierarchy. Example:
//
// pattern = ```
// interface
//   zone-member security
//   ip address {ip:string}
// ```
//
// Each line is a line pattern. Indentation defines parent/child relationships. Use curly braces for variable extraction (e.g., {ip:string}). For more, see the data extraction guide."

// Large NQE Results Workflow Arguments
type LargeNQEResultsWorkflowArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID for tracking workflow state"`
}

// Path Search Arguments
type SearchPathsArgs struct {
	NetworkID  string `json:"network_id" jsonschema:"Network ID. Required."`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	From       string `json:"from,omitempty" jsonschema:"Source device name. Optional; can use src_ip instead. At least one of 'from' or 'src_ip' recommended."`
	SrcIP      string `json:"src_ip,omitempty" jsonschema:"Source IP address or CIDR subnet. Optional; can use 'from' instead.;format=ipv4"`
	DstIP      string `json:"dst_ip" jsonschema:"Destination IP address or CIDR. Required. Must be valid IP, not device name.;format=ipv4"`
	IPProto    *int   `json:"ip_proto,omitempty" jsonschema:"IP protocol number (6=TCP, 17=UDP). Optional."`
	SrcPort    string `json:"src_port,omitempty" jsonschema:"Source port for L4 analysis. Optional."`
	DstPort    string `json:"dst_port,omitempty" jsonschema:"Destination port for L4 analysis. Optional."`
	ICMPType   *int   `json:"icmp_type,omitempty" jsonschema:"ICMP type. Optional."`
	Intent     string `json:"intent,omitempty" jsonschema:"Path selection intent. Options: PREFER_DELIVERED, PREFER_VIOLATIONS, VIOLATIONS_ONLY. Default: PREFER_DELIVERED."`
	// TCP Flags (0 or 1)
	FIN *int `json:"fin,omitempty" jsonschema:"TCP FIN bit (0 or 1). Optional."`
	SYN *int `json:"syn,omitempty" jsonschema:"TCP SYN bit (0 or 1). Optional."`
	RST *int `json:"rst,omitempty" jsonschema:"TCP RST bit (0 or 1). Optional."`
	PSH *int `json:"psh,omitempty" jsonschema:"TCP PSH bit (0 or 1). Optional."`
	ACK *int `json:"ack,omitempty" jsonschema:"TCP ACK bit (0 or 1). Optional."`
	URG *int `json:"urg,omitempty" jsonschema:"TCP URG bit (0 or 1). Optional."`
	// Layer 7 parameters
	AppID       string `json:"app_id,omitempty" jsonschema:"L7 application identifier. Optional."`
	UserID      string `json:"user_id,omitempty" jsonschema:"L7 user identifier. Optional."`
	UserGroupID string `json:"user_group_id,omitempty" jsonschema:"L7 user group identifier. Optional."`
	URL         string `json:"url,omitempty" jsonschema:"L7 URL for HTTP/HTTPS traffic. Optional."`
	Domain      string `json:"domain,omitempty" jsonschema:"L7 domain for any IP protocol. Optional."`
	// Display options
	IncludeTags             bool `json:"include_tags,omitempty" jsonschema:"Include device tags in path results. Optional; default false."`
	IncludeNetworkFunctions bool `json:"include_network_functions,omitempty" jsonschema:"Include network functions in path results. Optional; default false."`
	// Limits and timeouts
	MaxCandidates        int `json:"max_candidates,omitempty" jsonschema:"Maximum number of path candidates to consider. Optional."`
	MaxResults           int `json:"max_results,omitempty" jsonschema:"Maximum number of path results to return. Optional."`
	MaxReturnPathResults int `json:"max_return_path_results,omitempty" jsonschema:"Maximum number of return path results. Optional."`
	MaxSeconds           int `json:"max_seconds,omitempty" jsonschema:"Timeout in seconds for path search. Optional."`
}

// Path Search Workflow Arguments
type PathSearchWorkflowArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID for tracking workflow state"`
}

// Bloom Search Arguments
type BuildBloomFilterArgs struct {
	NetworkID  string `json:"network_id,omitempty" jsonschema:"Network ID to build filter for (optional if a default network is set)"`
	FilterType string `json:"filter_type" jsonschema:"Type of filter to build (device, interface, config)"`
	QueryID    string `json:"query_id" jsonschema:"NQE query ID to use for building the filter"`
	ChunkSize  int    `json:"chunk_size,omitempty" jsonschema:"Chunk size for processing (default: 200)"`
}

type SearchBloomFilterArgs struct {
	NetworkID   string   `json:"network_id,omitempty" jsonschema:"Network ID to search in (optional if a default network is set)"`
	FilterType  string   `json:"filter_type" jsonschema:"Type of filter to search (device, interface, config)"`
	SearchTerms []string `json:"search_terms" jsonschema:"Search terms to look for"`
	EntityID    string   `json:"entity_id" jsonschema:"Entity ID containing the full dataset to search"`
}

type GetBloomFilterStatsArgs struct {
	// No parameters needed - MCP handles empty structs correctly
}

// Network Prefix Discovery and Connectivity Analysis
type NetworkPrefixDiscoveryArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session ID for tracking workflow state"`
	Step      string `json:"step,omitempty" jsonschema:"Current step in the workflow"`
}

type NetworkPrefixAnalysisArgs struct {
	NetworkID    string   `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID   string   `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	PrefixLevels []string `json:"prefix_levels,omitempty" jsonschema:"IPv4 aggregation levels to analyze, /1 to /32. Example: ['/8', '/16', '/24']. Optional; defaults to /8, /16 and /24."`
	FromDevices  []string `json:"from_devices,omitempty" jsonschema:"Exact device names to trace from. Optional; any device if omitted. Each must have an IPv4 interface address."`
	ToDevices    []string `json:"to_devices,omitempty" jsonschema:"Exact device names to trace to. Optional; any device if omitted. Each must have an IPv4 interface address."`
	Intent       string   `json:"intent,omitempty" jsonschema:"Path selection intent. Options: PREFER_DELIVERED, PREFER_VIOLATIONS, VIOLATIONS_ONLY. Default: PREFER_DELIVERED."`
	MaxResults   int      `json:"max_results,omitempty" jsonschema:"Maximum prefix pairs to trace. Optional; default 50, max 200."`
}

// Skills Extension Tool Arguments

// SkillsListArgs contains parameters for listing skills.
type SkillsListArgs struct {
	// No parameters - returns all available skills
}

// SkillsGetArgs contains parameters for getting a specific skill.
type SkillsGetArgs struct {
	URI string `json:"uri" jsonschema:"Skill URI. Required. Format: skill://<skill-name>/SKILL.md"`
}

// Alias, intent check and device file tool arguments

// ListAliasesArgs contains parameters for listing a snapshot's aliases.
type ListAliasesArgs struct {
	NetworkID  string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Type       string `json:"type,omitempty" jsonschema:"Alias type to keep. Options: HOSTS, DEVICES, INTERFACES, HEADERS, LOGICAL_NETWORK. Optional; all types if omitted."`
}

// GetAliasArgs contains parameters for reading one alias and its members.
type GetAliasArgs struct {
	NetworkID  string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Name       string `json:"name" jsonschema:"Alias name, case-sensitive, for example ATL-WEB-servers. Required. Use list_aliases to find names."`
}

// RunIntentCheckArgs contains parameters for a temporary intent check.
type RunIntentCheckArgs struct {
	NetworkID     string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID    string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	CheckType     string `json:"check_type,omitempty" jsonschema:"Options: Reachability (all matching traffic must be delivered), Isolation (none may be delivered), Existential (at least one path must be delivered). Optional; default Reachability."`
	From          string `json:"from" jsonschema:"Traffic source, interpreted by from_type: a host group name, hostname, IP, subnet, device, or zone. Required."`
	FromType      string `json:"from_type,omitempty" jsonschema:"How to read from. Options: host_group, host, subnet, device, device_group, interface_group, security_zone. Optional; default host."`
	FromDevice    string `json:"from_device,omitempty" jsonschema:"Firewall that owns the zone when from_type is security_zone (required then); device holding the subnet for subnet (optional). Ignored otherwise."`
	To            string `json:"to" jsonschema:"Traffic destination, interpreted by to_type like from. Required."`
	ToType        string `json:"to_type,omitempty" jsonschema:"How to read to. Same options as from_type. Optional; default host."`
	ToDevice      string `json:"to_device,omitempty" jsonschema:"Like from_device, for to."`
	IPProto       string `json:"ip_proto,omitempty" jsonschema:"IP protocol number, for example 6 for TCP or 17 for UDP. Optional; any protocol if omitted. Required when dst_port is set."`
	DstPort       string `json:"dst_port,omitempty" jsonschema:"Destination port or range, for example 3306 or 8000-8080. Optional; any port if omitted."`
	ExpandMembers bool   `json:"expand_members,omitempty" jsonschema:"Run one check per member of the host group on the from side (or the to side if only it is a host group) and return a per-host table. Optional; default false. Checks at most 25 members."`
}

// FindArgs contains parameters for resolving a name or address.
type FindArgs struct {
	NetworkID  string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Query      string `json:"query" jsonschema:"A name, IP address or MAC address, matched case-insensitively as a substring (IPs and MACs exactly). Required. Examples: ATL-WEB-servers, 10.55.101.11, ATL-DB."`
	Limit      int    `json:"limit,omitempty" jsonschema:"Maximum matches per kind. Optional; default 20, max 100."`
}

// CompareReachabilityArgs contains parameters for comparing reachability
// between two snapshots.
type CompareReachabilityArgs struct {
	NetworkID      string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	BeforeSnapshot string `json:"before_snapshot" jsonschema:"Snapshot to compare from, usually the one before a change. Required. Use list_snapshots; notes such as Pre-Change help."`
	AfterSnapshot  string `json:"after_snapshot,omitempty" jsonschema:"Snapshot to compare to. Optional; defaults to latest."`
	From           string `json:"from" jsonschema:"Traffic source: a host group name or a host IP. Required."`
	FromType       string `json:"from_type,omitempty" jsonschema:"Options: host_group (each member is compared), host. Optional; default host."`
	To             string `json:"to" jsonschema:"Traffic destination, interpreted by to_type. Required. An IP or subnet also lets the tool trace changed sources and name the device whose verdict flipped."`
	ToType         string `json:"to_type,omitempty" jsonschema:"Options: host, host_group, subnet, device, device_group, interface_group, security_zone. Optional; default host."`
	ToDevice       string `json:"to_device,omitempty" jsonschema:"Firewall that owns the zone when to_type is security_zone (required then)."`
	IPProto        string `json:"ip_proto,omitempty" jsonschema:"IP protocol number, for example 6 for TCP. Optional; any protocol if omitted. Required when dst_port is set."`
	DstPort        string `json:"dst_port,omitempty" jsonschema:"Destination port or range, for example 3306. Optional; any port if omitted."`
}

// GetDeviceFileArgs contains parameters for reading a device's collected files.
type GetDeviceFileArgs struct {
	NetworkID  string `json:"network_id,omitempty" jsonschema:"Network ID. Optional if default network is set."`
	SnapshotID string `json:"snapshot_id,omitempty" jsonschema:"Snapshot ID. Optional; defaults to latest."`
	Device     string `json:"device" jsonschema:"Device name, exactly as list_devices shows it. Required."`
	FileName   string `json:"file_name,omitempty" jsonschema:"File to read, for example configuration.txt. Optional; lists the device's files if omitted."`
	Match      string `json:"match,omitempty" jsonschema:"Case-insensitive text; return only lines containing it, with line numbers. Optional; whole file if omitted."`
	MaxBytes   int    `json:"max_bytes,omitempty" jsonschema:"Maximum bytes of content to return. Optional; default 60000, max 200000."`
}
