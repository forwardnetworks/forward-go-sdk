package domain

// SyntheticConnection is one connection of the internet node, an intranet node or an L3 VPN (the published
// L3SyntheticWanConnection schema). It differs from SyntheticNodeConn, which the node methods send, in carrying Source and
// Error, the properties Forward reports about a connection: Source is read-only (Forward sets it), and Error says which
// property of a connection Forward could not use. UplinkPort is required. VLAN and AdvertisesDefaultRoute are pointers
// because "not stated" and "stated as zero or false" are different requests. SubnetAutoDiscovery is NONE, IP_ROUTES,
// BGP_ROUTES or INTERFACE_ADDRESSES (AutoDiscoverySource).
type SyntheticConnection struct {
	UplinkPort             SyntheticDevicePort       `json:"uplinkPort"`
	GatewayPort            *SyntheticDevicePort      `json:"gatewayPort,omitempty"`
	VLAN                   *int                      `json:"vlan,omitempty"`
	Name                   string                    `json:"name,omitempty"`
	VRF                    string                    `json:"vrf,omitempty"`
	Site                   string                    `json:"site,omitempty"`
	SubnetAutoDiscovery    string                    `json:"subnetAutoDiscovery,omitempty"`
	Subnets                []string                  `json:"subnets,omitempty"`
	AdvertisesDefaultRoute *bool                     `json:"advertisesDefaultRoute,omitempty"`
	PeerIPs                []string                  `json:"peerIps,omitempty"`
	BackdoorLinkPorts      []SyntheticDevicePort     `json:"backdoorLinkPorts,omitempty"`
	Source                 string                    `json:"source,omitempty"`
	Error                  *SyntheticConnectionError `json:"error,omitempty"`
}

// SyntheticConnectionError names, per property of a SyntheticConnection, what Forward found wrong with it (the published
// L3SyntheticWanConnectionError schema). An empty field means no problem with that property.
type SyntheticConnectionError struct {
	UplinkPort             string `json:"uplinkPort,omitempty"`
	GatewayPort            string `json:"gatewayPort,omitempty"`
	VLAN                   string `json:"vlan,omitempty"`
	Name                   string `json:"name,omitempty"`
	VRF                    string `json:"vrf,omitempty"`
	Site                   string `json:"site,omitempty"`
	SubnetAutoDiscovery    string `json:"subnetAutoDiscovery,omitempty"`
	Subnets                string `json:"subnets,omitempty"`
	AdvertisesDefaultRoute string `json:"advertisesDefaultRoute,omitempty"`
	PeerIPs                string `json:"peerIps,omitempty"`
	BackdoorLinkPorts      string `json:"backdoorLinkPorts,omitempty"`
}

// SyntheticConnectionsResult is what a node's NQE query produced: the connections it generated, or why it could not (the
// published L3SyntheticWanConnectionsComputeResult schema). Forward computes it; Error is the published
// DynamicConnectionsComputeError, whose Status is NO_LATEST_SNAPSHOT, QUERY_RUN_ERROR, COLUMN_DATATYPE_MISMATCH or
// INVALID_IDENTIFIER.
type SyntheticConnectionsResult struct {
	Connections []SyntheticConnection `json:"connections,omitempty"`
	Error       *SyntheticQueryError  `json:"error,omitempty"`
}

// SyntheticConnectionFilter selects connections of the internet node, an intranet node or an L3 VPN by their ends, as the
// published query parameters uplinkDevice, uplinkPort, gatewayDevice, gatewayPort and vlan do. An empty field selects nothing
// by that parameter and sends no parameter.
type SyntheticConnectionFilter struct {
	UplinkDevice  string
	UplinkPort    string
	GatewayDevice string
	GatewayPort   string
	VLAN          string
}

// IntranetNode is one intranet node with its connections (the published IntranetNode schema). QueryID names a saved NQE
// query whose rows Forward turns into extra connections, and QueryResult is what that query produced.
type IntranetNode struct {
	Name        string                      `json:"name"`
	Connections []SyntheticConnection       `json:"connections"`
	QueryID     string                      `json:"queryId,omitempty"`
	QueryResult *SyntheticConnectionsResult `json:"queryResult,omitempty"`
}

// L3VPN is one L3 VPN with its connections (the published L3Vpn schema). QueryID and QueryResult are as on IntranetNode.
type L3VPN struct {
	Name        string                      `json:"name"`
	Connections []SyntheticConnection       `json:"connections"`
	QueryID     string                      `json:"queryId,omitempty"`
	QueryResult *SyntheticConnectionsResult `json:"queryResult,omitempty"`
}

// L2VPN is one L2 VPN with its connections (the published L2Vpn schema). QueryID and QueryResult are as on IntranetNode, with
// L2 VPN connections.
type L2VPN struct {
	Name        string                  `json:"name"`
	Connections []L2VPNConnection       `json:"connections"`
	QueryID     string                  `json:"queryId,omitempty"`
	QueryResult *L2VPNConnectionsResult `json:"queryResult,omitempty"`
}

// L2VPNConnection is one edge port of an L2 VPN (the published L2VpnConnection schema). Device and Port are required. Source
// is read-only (Forward sets it), and Error says which property Forward could not use.
type L2VPNConnection struct {
	Device string                `json:"device"`
	Port   string                `json:"port"`
	VLAN   *int                  `json:"vlan,omitempty"`
	Name   string                `json:"name,omitempty"`
	Source string                `json:"source,omitempty"`
	Error  *L2VPNConnectionError `json:"error,omitempty"`
}

// L2VPNConnectionError names what Forward found wrong with an L2 VPN connection (the published L2VpnConnectionError schema).
type L2VPNConnectionError struct {
	EdgePort string `json:"edgePort,omitempty"`
	VLAN     string `json:"vlan,omitempty"`
	Name     string `json:"name,omitempty"`
}

// L2VPNConnectionsResult is what an L2 VPN's NQE query produced (the published L2VpnConnectionsComputeResult schema).
type L2VPNConnectionsResult struct {
	Connections []L2VPNConnection    `json:"connections,omitempty"`
	Error       *SyntheticQueryError `json:"error,omitempty"`
}

// L2VPNConnectionFilter selects connections of an L2 VPN, as the published query parameters device, port and vlan do. An empty
// field selects nothing by that parameter and sends no parameter.
type L2VPNConnectionFilter struct {
	Device string
	Port   string
	VLAN   string
}

// L3TransitNetwork is one L3 transit network (L3TransitNetworkController): what Forward's master line merges L3 VPNs and
// intranet nodes into. CanReceiveTraffic false is an L3 VPN and true an intranet node. QueryID and QueryResult are as on
// IntranetNode.
type L3TransitNetwork struct {
	Name              string                      `json:"name"`
	CanReceiveTraffic bool                        `json:"canReceiveTraffic"`
	Connections       []SyntheticConnection       `json:"connections"`
	QueryID           string                      `json:"queryId,omitempty"`
	QueryResult       *SyntheticConnectionsResult `json:"queryResult,omitempty"`
}

// L3TransitNetworkPatch changes only the fields that are set (L3TransitNetworkPatch on the appserver). A nil field is left
// alone; a QueryID pointing at "" removes the query.
type L3TransitNetworkPatch struct {
	CanReceiveTraffic *bool
	Connections       *[]SyntheticConnection
	QueryID           *string
}
