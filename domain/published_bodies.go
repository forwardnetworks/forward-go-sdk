package domain

// NewLocation is one location of a bulk create (the published Location schema, as putLocations takes it). ID, Name, Lat and
// Lng are required; City, AdminDivision and Country are for display. Unlike LocationCreateRequest it carries no device globs,
// which the published schema does not have.
type NewLocation struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	City          string  `json:"city,omitempty"`
	AdminDivision string  `json:"adminDivision,omitempty"`
	Country       string  `json:"country,omitempty"`
}

// LocationBulkPatch is one patch of a bulk location update (the published LocationBulkPatch schema). A patch whose ID names an
// existing location updates it; any other patch creates a location. Nil fields are not sent.
type LocationBulkPatch struct {
	ID            *string  `json:"id,omitempty"`
	Name          *string  `json:"name,omitempty"`
	Lat           *float64 `json:"lat,omitempty"`
	Lng           *float64 `json:"lng,omitempty"`
	City          *string  `json:"city,omitempty"`
	AdminDivision *string  `json:"adminDivision,omitempty"`
	Country       *string  `json:"country,omitempty"`
}

// ControllerManagedDevicesUpdate is the change a bulk patch applies to every selected controller and managed device (the
// published ControllerManagedDevicesUpdate schema). Nil fields are left alone.
type ControllerManagedDevicesUpdate struct {
	Collect              *bool   `json:"collect,omitempty"`
	Note                 *string `json:"note,omitempty"`
	EnableSNMPCollection *bool   `json:"enableSnmpCollection,omitempty"`
}

// ControllerManagedSetupTestRequest is a controller to test before its setup is saved (the published
// ControllerManagedSetupConnectivityTestRequest schema). ID and Host are required. Type is one of the published
// ControllerDeviceType values (128t_conductor, cisco_apic_api, silver_peak_orchestrator_api, prisma_sdwan_unified_api,
// cisco_sdwan_vsmart_ssh, versa_director_api).
type ControllerManagedSetupTestRequest struct {
	ID               string `json:"id"`
	Host             string `json:"host"`
	Type             string `json:"type,omitempty"`
	CLICredentialID  string `json:"cliCredentialId,omitempty"`
	HTTPCredentialID string `json:"httpCredentialId,omitempty"`
	JumpServerID     string `json:"jumpServerId,omitempty"`
	CollectorID      string `json:"collectorId,omitempty"`
}

// SourceConnectivityResult is the result of a connectivity test of a collection source (the published
// SourceConnectivityResult schema). An empty Error with an EndTime is a pass. Error is a published ConnectivityTestError value
// and ErrorPhase is CONNECTION, AUTHENTICATION, TYPE_DISCOVERY, SETUP, AUTHORIZATION or QUERY. The times are ISO-8601 strings
// as Forward writes them. The Discovered fields are what the test found: the device type and the credentials that worked.
type SourceConnectivityResult struct {
	StartTime                  string   `json:"startTime"`
	EndTime                    string   `json:"endTime"`
	SavedAt                    string   `json:"savedAt"`
	Error                      string   `json:"error,omitempty"`
	ErrorPhase                 string   `json:"errorPhase,omitempty"`
	DiscoveredType             string   `json:"discoveredType,omitempty"`
	DiscoveredCLICredentialID  string   `json:"discoveredCliCredentialId,omitempty"`
	DiscoveredCLICredential2ID string   `json:"discoveredCliCredential2Id,omitempty"`
	DiscoveredCLICredential3ID string   `json:"discoveredCliCredential3Id,omitempty"`
	DiscoveredHTTPCredentialID string   `json:"discoveredHttpCredentialId,omitempty"`
	DiscoveredSNMPCredentialID string   `json:"discoveredSnmpCredentialId,omitempty"`
	HostIPs                    []string `json:"hostIps,omitempty"`
	UnauthorizedCommands       []string `json:"unauthorizedCommands,omitempty"`
}

// DeviceTagDefinition is a device tag as the published DeviceTag schema has it: a name and an optional colour ("#rrggbb").
// DeviceTag, which the list methods use, also carries the devices of a tag.
type DeviceTagDefinition struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// NewNetworkEndpoint is a network endpoint to create. Type is CLI, HTTP or SNMP and selects the published schema the request
// follows (NewCliNetworkEndpoint, NewHttpNetworkEndpoint, NewSnmpNetworkEndpoint) and the operation that sends it. Name and
// Host are required. Protocol (SSH or TELNET), JumpServerID and LargeRTT are CLI only; FullCollectionLog is CLI and SNMP;
// DisableSSLValidation is HTTP only. Pointers send nothing when nil, so Forward's own default applies.
type NewNetworkEndpoint struct {
	Type                 string `json:"type"`
	Name                 string `json:"name"`
	Host                 string `json:"host"`
	Port                 *int   `json:"port,omitempty"`
	Protocol             string `json:"protocol,omitempty"`
	ProfileID            string `json:"profileId,omitempty"`
	CredentialID         string `json:"credentialId,omitempty"`
	JumpServerID         string `json:"jumpServerId,omitempty"`
	FullCollectionLog    *bool  `json:"fullCollectionLog,omitempty"`
	LargeRTT             *bool  `json:"largeRtt,omitempty"`
	DisableSSLValidation *bool  `json:"disableSslValidation,omitempty"`
	Collect              *bool  `json:"collect,omitempty"`
	Note                 string `json:"note,omitempty"`
}

// NetworkEndpoint is one network endpoint as Forward stores it (the published NetworkEndpoint schema, one of
// CliNetworkEndpoint, SnmpNetworkEndpoint and HttpNetworkEndpoint chosen by Type, each with its attribution). Which fields
// apply depends on Type, as for NewNetworkEndpoint. Tags, LocationID and TestResult are present only when asked for.
type NetworkEndpoint struct {
	Type                 string                    `json:"type"`
	Name                 string                    `json:"name"`
	Host                 string                    `json:"host"`
	Port                 *int                      `json:"port,omitempty"`
	Protocol             string                    `json:"protocol,omitempty"`
	ProfileID            string                    `json:"profileId,omitempty"`
	CredentialID         string                    `json:"credentialId,omitempty"`
	JumpServerID         string                    `json:"jumpServerId,omitempty"`
	FullCollectionLog    *bool                     `json:"fullCollectionLog,omitempty"`
	LargeRTT             *bool                     `json:"largeRtt,omitempty"`
	DisableSSLValidation *bool                     `json:"disableSslValidation,omitempty"`
	Collect              *bool                     `json:"collect,omitempty"`
	Note                 string                    `json:"note,omitempty"`
	Tags                 []string                  `json:"tags,omitempty"`
	LocationID           string                    `json:"locationId,omitempty"`
	TestResult           *SourceConnectivityResult `json:"testResult,omitempty"`
	Attribution
}

// NetworkEndpointsPatch is the change a bulk patch applies to every named network endpoint (the published
// NetworkEndpointsPatch schema). Nil fields are left alone. Type is CLI, SNMP or HTTP; Protocol is HTTP, HTTPS, SSH, TELNET or
// SNMP.
type NetworkEndpointsPatch struct {
	Type         *string `json:"type,omitempty"`
	ProfileID    *string `json:"profileId,omitempty"`
	Protocol     *string `json:"protocol,omitempty"`
	CredentialID *string `json:"credentialId,omitempty"`
	JumpServerID *string `json:"jumpServerId,omitempty"`
	Collect      *bool   `json:"collect,omitempty"`
	Note         *string `json:"note,omitempty"`
}

// StoredCLICredential is a CLI credential as a bulk create returns it (the published StoredCliCredential schema). PasswordID
// is an opaque identifier Forward substitutes for the password, not secret material.
type StoredCLICredential struct {
	ID                       string `json:"id"`
	Type                     string `json:"type"`
	Name                     string `json:"name"`
	Username                 string `json:"username,omitempty"`
	PasswordID               string `json:"password"`
	PrivilegedModePasswordID string `json:"privilegedModePasswordId,omitempty"`
	PrivilegeLevel           *int32 `json:"privilegeLevel,omitempty"`
	AutoAssociate            *bool  `json:"autoAssociate,omitempty"`
	Attribution

	// PasswordRef and SSHKeyRef say where the password or the SSH key lives when it was given as a store reference (26.12 and later);
	// Forward then returns no password id. SSHCert is the key's certificate.
	PasswordRef *SecretRef `json:"-"`
	SSHKeyRef   *SecretRef `json:"-"`
	SSHCert     string     `json:"-"`
}

// StoredHTTPCredential is an HTTP credential as a bulk create returns it (the published StoredHttpCredential schema).
// PasswordID is an opaque identifier Forward substitutes for the password, not secret material.
type StoredHTTPCredential struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	Name          string `json:"name"`
	Username      string `json:"username,omitempty"`
	PasswordID    string `json:"password"`
	LoginType     string `json:"loginType,omitempty"`
	AutoAssociate *bool  `json:"autoAssociate,omitempty"`
	Attribution

	// PasswordRef says where the password lives when it was given as a store reference (26.12 and later); Forward then returns no
	// password id.
	PasswordRef *SecretRef `json:"-"`
}

// NewClassicDevice is one classic device of a bulk add (the published NewClassicDevice schema). Name and Host are required.
// Every other field sends nothing when empty or nil, so Forward's own default applies. Type is a published ClassicDeviceType
// value; PaginationMode is KEEP_UNCHANGED, DISABLE_PAGINATION or ENABLE_PAGINATION; BGPAndBMPFailureHandling is FAIL_DEVICE,
// SWITCH_TO_CLI, ALWAYS_USE_CLI, ALWAYS_USE_BMP or CONTINUE_WITHOUT_BGP_DATA; BGPTableType is BOTH, ADJ_RIB_IN or ADJ_RIB_OUT;
// BGPPeerType is BOTH, EBGP or IBGP.
type NewClassicDevice struct {
	Name                          string   `json:"name"`
	Type                          string   `json:"type,omitempty"`
	Host                          string   `json:"host"`
	Port                          *int32   `json:"port,omitempty"`
	CLICredentialID               string   `json:"cliCredentialId,omitempty"`
	CLICredential2ID              string   `json:"cliCredential2Id,omitempty"`
	CLICredential3ID              string   `json:"cliCredential3Id,omitempty"`
	HTTPCredentialID              string   `json:"httpCredentialId,omitempty"`
	SNMPCredentialID              string   `json:"snmpCredentialId,omitempty"`
	JumpServerID                  string   `json:"jumpServerId,omitempty"`
	DisableIPv6Collection         *bool    `json:"disableIpv6Collection,omitempty"`
	FullCollectionLog             *bool    `json:"fullCollectionLog,omitempty"`
	PaginationMode                string   `json:"paginationMode,omitempty"`
	TerminalWidth                 *int32   `json:"terminalWidth,omitempty"`
	LargeRTT                      *bool    `json:"largeRtt,omitempty"`
	MinBytesReadPerSec            *int64   `json:"minBytesReadPerSec,omitempty"`
	MaxConnectionsPerMin          *int32   `json:"maxConnectionsPerMin,omitempty"`
	UseFileTransferForLargeOutput *bool    `json:"useFileTransferForLargeOutput,omitempty"`
	BMPStationHost                string   `json:"bmpStationHost,omitempty"`
	BGPAndBMPFailureHandling      string   `json:"bgpAndBmpFailureHandling,omitempty"`
	CollectBGPAdvertisements      *bool    `json:"collectBgpAdvertisements,omitempty"`
	BGPTableType                  string   `json:"bgpTableType,omitempty"`
	BGPPeerType                   string   `json:"bgpPeerType,omitempty"`
	BGPSubnetsToCollect           []string `json:"bgpSubnetsToCollect,omitempty"`
	Prompt                        string   `json:"prompt,omitempty"`
	PromptResponse                string   `json:"promptResponse,omitempty"`
	Collect                       *bool    `json:"collect,omitempty"`
	Note                          string   `json:"note,omitempty"`
	EnableSNMPCollection          *bool    `json:"enableSnmpCollection,omitempty"`
	HighCPUUsage                  *float32 `json:"highCpuUsage,omitempty"`
	HighMemoryUsage               *float32 `json:"highMemoryUsage,omitempty"`
	HighInputUtilization          *float32 `json:"highInputUtilization,omitempty"`
	HighOutputUtilization         *float32 `json:"highOutputUtilization,omitempty"`
	MediumCPUUsage                *float32 `json:"mediumCpuUsage,omitempty"`
	MediumMemoryUsage             *float32 `json:"mediumMemoryUsage,omitempty"`
	MediumInputUtilization        *float32 `json:"mediumInputUtilization,omitempty"`
	MediumOutputUtilization       *float32 `json:"mediumOutputUtilization,omitempty"`
	CloudLocationID               string   `json:"cloudLocationId,omitempty"`
	CloudSetupID                  string   `json:"cloudSetupId,omitempty"`
	CloudDiscoverySource          string   `json:"cloudDiscoverySource,omitempty"`
}
