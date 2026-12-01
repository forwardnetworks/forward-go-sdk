package domain

// Encryptor is one encryptor synthetic device of a network (the published Encryptor schema, encryptors.yaml): a device
// that joins a site to an underlay through encrypted tunnels. Name, SiteConnection and Tunnels are required by the schema.
type Encryptor struct {
	Name               string               `json:"name"`
	SiteConnection     EncryptorConnection  `json:"siteConnection"`
	UnderlayConnection *EncryptorConnection `json:"underlayConnection,omitempty"`
	Tunnels            []EncryptorTunnel    `json:"tunnels"`
	Subnets            []string             `json:"subnets,omitempty"`
}

// EncryptorConnection is one side of an encryptor: the port it is uplinked to, and optionally the gateway port, the VLAN and
// a name (the published EncryptorConnection schema). UplinkPort is required. VLAN is a pointer because "not stated" and
// "stated as zero" are different requests.
type EncryptorConnection struct {
	UplinkPort  SyntheticDevicePort  `json:"uplinkPort"`
	GatewayPort *SyntheticDevicePort `json:"gatewayPort,omitempty"`
	VLAN        *int                 `json:"vlan,omitempty"`
	Name        string               `json:"name,omitempty"`
}

// EncryptorTunnel is one encrypted tunnel of an encryptor, between two addresses (the published EncryptorTunnel schema).
type EncryptorTunnel struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

// EncryptorPatch changes the stated parts of one encryptor (the published EncryptorPatch schema: every property optional).
// A nil field is left alone. Tunnels and Subnets are pointers to slices so that a list left alone (nil) and a list replaced by
// an empty one (a pointer to an empty slice) are different requests.
type EncryptorPatch struct {
	Name               *string              `json:"name,omitempty"`
	SiteConnection     *EncryptorConnection `json:"siteConnection,omitempty"`
	UnderlayConnection *EncryptorConnection `json:"underlayConnection,omitempty"`
	Tunnels            *[]EncryptorTunnel   `json:"tunnels,omitempty"`
	Subnets            *[]string            `json:"subnets,omitempty"`
}
