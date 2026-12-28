package domain

// SecurityObjectID names an object in one of the device's scopes.
type SecurityObjectID struct {
	ScopeID string `json:"scopeId"`
	Name    string `json:"name"`
	// ObjectID is Forward's newer stable id for the object. Forward is replacing name with it (FWD-59203); for PAN-OS the two are equal today.
	ObjectID string `json:"objectId,omitempty"`
}

// Predefined names a built-in object such as the application "postgres" or the user "any".
func Predefined(name string) SecurityObjectID {
	return SecurityObjectID{ScopeID: "PREDEFINED", Name: name}
}

// IPRange is an inclusive address range in a rule (Forward's IpRange); the ends are IP address strings.
type IPRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// AddressSpecification is one side of a rule: subnets and ranges stated directly and/or objects by reference. Forward's
// SecurityRuleSpecification model (FirewallPredictService, /security-rules).
//
// "Any" when staging is the EMPTY specification: Forward writes an empty side of a PAN-OS rule as "any" (PanosConfigNodePredictor), and
// also accepts the PREDEFINED "any" object and the zone "any". But Forward reads a rule's "any" BACK as the zone "any" and as
// PREDEFINED "any" objects, so compare a rule read back with a rule you staged by meaning, not field by field. Use AnyAddress.
type AddressSpecification struct {
	Subnets  []string           `json:"subnets,omitempty"`
	IPRanges []IPRange          `json:"ipRanges,omitempty"`
	Objects  []SecurityObjectID `json:"objects,omitempty"`
	Groups   []SecurityObjectID `json:"groups,omitempty"`
	// DynamicAddressObjects and Regions are objects by reference like Objects.
	DynamicAddressObjects []SecurityObjectID `json:"dynamicAddressObjects,omitempty"`
	Regions               []SecurityObjectID `json:"regions,omitempty"`
	Negated               bool               `json:"negated,omitempty"`
}

// ObjectSpecification lists objects by reference. It serves both users and applications, but Forward's two models differ and it very
// likely refuses (400) a field the other lacks: a USER specification takes Objects and IdentityReferences only; an APPLICATION
// specification takes Objects, Groups and DynamicGroups only. An empty specification stages as any (AnyUser, AnyApplication).
type ObjectSpecification struct {
	Objects []SecurityObjectID `json:"objects,omitempty"`
	Groups  []SecurityObjectID `json:"groups,omitempty"`
	// Groups and DynamicGroups are the application specification's only.
	DynamicGroups []SecurityObjectID `json:"dynamicGroups,omitempty"`
	// IdentityReferences is the user specification's identity references.
	IdentityReferences []string `json:"identityReferences,omitempty"`
}

// AnyAddress, AnyUser, AnyApplication and AnyService match everything when staged: every field empty (leave SourceZones and
// DestinationZones nil too), which Forward writes to the device as "any". See AddressSpecification for how "any" reads back.
func AnyAddress() AddressSpecification { return AddressSpecification{} }

// AnyUser matches every user; see AnyAddress.
func AnyUser() ObjectSpecification { return ObjectSpecification{} }

// AnyApplication matches every application; see AnyAddress.
func AnyApplication() ObjectSpecification { return ObjectSpecification{} }

// AnyService matches every service; see AnyAddress.
func AnyService() ServiceSpecification { return ServiceSpecification{} }

// ServiceSpecification is the rule's services: the applications' defaults, or objects by reference.
type ServiceSpecification struct {
	UseApplicationDefaults bool               `json:"useApplicationDefaults,omitempty"`
	Objects                []SecurityObjectID `json:"objects,omitempty"`
	Groups                 []SecurityObjectID `json:"groups,omitempty"`
}

// Rule actions Forward models (DeviceSecurityRuleAction). DENY blocks and sends the protocol's default rejection, DROP blocks silently,
// the RESET_ actions block and send a TCP reset to the client, the server or both.
//
// What a PAN-OS prediction does with them, as Skyforge measured on a live primary (1.0.0-261031), not from source: PERMIT and DENY work.
// DROP stages and is predicted as DENY. ANY RESET_ action stages, but BREAKS THE PREDICTION: even one RESET_CLIENT rule empties the
// predicted rulebase, so every flow is permitted (flows the base denied too), and the predicted config text writes resetClient,
// resetServer or resetBoth, which is not PAN-OS syntax. Forward's source explains the last two: PAN-OS rules are modelled as plain DENY
// for every non-allow action (PanOsAclTablePv3), and the predictor writes the action's camelCase name (PanosConfigNodePredictor), which
// the PAN-OS parser then cannot read back. The emptied rulebase is only observed. The SDK still sends these actions; do not rely on a
// prediction that contains one.
const (
	SecurityActionPermit               = "PERMIT"
	SecurityActionDeny                 = "DENY"
	SecurityActionDrop                 = "DROP"
	SecurityActionResetClient          = "RESET_CLIENT"
	SecurityActionResetClientAndServer = "RESET_CLIENT_AND_SERVER"
	SecurityActionResetServer          = "RESET_SERVER"
)

// SecurityRuleDefinition is a rule as Forward models it. Action is one of the SecurityAction* names. Forward does not model logging, tags or any
// other rule line outside this struct: an EDITED rule keeps those lines from the baseline (matched by the rule's UUID, which Forward keeps
// across an edit) and a NEW rule gets none; a rule without a UUID is ignored when the config is predicted. Forward only lets a PAN-OS
// change set edit the LOCAL scope's PRIMARY rulebase (FirewallScopeLocal, FirewallRulebasePrimary; SecurityRulebase.Editable): add,
// remove, edit and discard on any other rulebase answer 400.
type SecurityRuleDefinition struct {
	Name string `json:"name"`
	// ID is the rule's id on the 26.11.2-01 build only, which sends it inside the definition. Forward's 1.0.0-261118 and 26.12 builds
	// carry the id on the enclosing ScopedSecurityRule instead, so a rule read from them leaves this empty: read it with RuleID.
	ID                   string               `json:"id,omitempty"`
	Description          string               `json:"description"`
	Enabled              bool                 `json:"enabled"`
	Action               string               `json:"action"`
	SourceZones          []string             `json:"sourceZones,omitempty"`
	DestinationZones     []string             `json:"destinationZones,omitempty"`
	SourceAddresses      AddressSpecification `json:"sourceAddresses"`
	DestinationAddresses AddressSpecification `json:"destinationAddresses"`
	SourceUsers          ObjectSpecification  `json:"sourceUsers"`
	Applications         ObjectSpecification  `json:"applications"`
	Services             ServiceSpecification `json:"services"`
	// Schedule names a schedule object the rule is active on; nil is always active. Enabled false means never active, and then Forward
	// ignores the schedule and reads it back as nil, so re-enabling a disabled scheduled rule loses its schedule unless you set it again.
	Schedule *SecurityObjectID `json:"schedule,omitempty"`
	// URLObjects are URL-category objects by reference.
	URLObjects []SecurityObjectID `json:"urlObjects,omitempty"`
}

// NewSecurityRule stages a rule. Predecessor is the id of the rule it goes after; empty puts it at the top.
type NewSecurityRule struct {
	Predecessor string                 `json:"predecessor,omitempty"`
	Definition  SecurityRuleDefinition `json:"definition"`
}

// SecurityRulebase is one rulebase of a device, as the rules diff lists them.
type SecurityRulebase struct {
	ScopeID     string `json:"scopeId"`
	RulebaseID  string `json:"rulebaseId"`
	Editable    bool   `json:"editable"`
	DisplayName string `json:"displayName"`
}

// ScopedSecurityRule is a rule with its place in a rulebase.
//
// Where the rule's id sits depends on the Forward build. Forward's ScopedSecurityRule record carries `id` beside scopeId, rulebaseId and
// rank on 1.0.0-261118 (primary) and on 26.12 (ID); the 26.11.2-01 build has no such field and sends the id inside the definition
// (Definition.ID). RuleID returns whichever the build sent, so a caller need not know the build.
type ScopedSecurityRule struct {
	ScopeID    string                 `json:"scopeId"`
	RulebaseID string                 `json:"rulebaseId"`
	ID         string                 `json:"id,omitempty"`
	Rank       int                    `json:"rank"`
	Definition SecurityRuleDefinition `json:"definition"`
	// Lifecycle data (Forward's LifecycleData, flattened into the rule when the device recorded it): when the rule was created, last
	// modified and last hit, and a truncated hit count.
	CreatedAt    string `json:"createdAt,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
	LastUsed     string `json:"lastUsed,omitempty"`
	HitCount     *int   `json:"hitCount,omitempty"`
}

// RuleID is the rule's id within its rulebase: the top-level id where the build sends one, else the id inside the definition.
func (r ScopedSecurityRule) RuleID() string {
	if r.ID != "" {
		return r.ID
	}
	return r.Definition.ID
}

// SecurityRuleDiffEntry is one row of the device's rulebase diff: a = collected, b = staged.
type SecurityRuleDiffEntry struct {
	DiffType string              `json:"diffType"`
	A        *ScopedSecurityRule `json:"a,omitempty"`
	B        *ScopedSecurityRule `json:"b,omitempty"`
}

// SecurityRuleTableDiff is a device's rulebases and every rule, marked with how the change set alters it.
type SecurityRuleTableDiff struct {
	Rulebases []SecurityRulebase      `json:"rulebases"`
	Entries   []SecurityRuleDiffEntry `json:"entries"`
}

// The one rulebase Forward lets a change set edit on a PAN-OS device: its local rules.
const (
	FirewallScopeLocal      = "LOCAL"
	FirewallRulebasePrimary = "PRIMARY"
)
