package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// The write side of Forward's saved Network Maps (appserver NetworkMapController, EDIT_NETWORK_MAPS). Shapes were read from the Java
// records at 26.12 (f67e2575) and compared with the two pinned builds, which have the same routes; none was run against a live Forward.

// NewNetworkMap is the body that creates a map (POST .../maps). Forward cannot set a map's deviceSettings, interfaceSettings, link
// appearance rules or hidden links on create: set them afterwards with Update, EditInterfaceSettings, AddLinkAppearanceRule and
// EditHiddenLinks. Annotations and the three settings objects are Forward's own shapes (TopologyAnnotation, NetworkMapDeviceSettings,
// NetworkMapInterfaceSettings, NetworkMapBgpSettings) and are left as raw JSON, as NetworkMap does for what it reads, so a field this
// SDK does not model is neither lost nor invented.
type NewNetworkMap struct {
	Name              string             `json:"name"`
	Pinned            *bool              `json:"pinned,omitempty"`
	Devices           []NetworkMapDevice `json:"devices,omitempty"`
	Annotations       json.RawMessage    `json:"annotations,omitempty"`
	DeviceDefaults    json.RawMessage    `json:"deviceDefaults,omitempty"`
	InterfaceDefaults json.RawMessage    `json:"interfaceDefaults,omitempty"`
	BGPSettings       json.RawMessage    `json:"bgpSettings,omitempty"`
}

// Validate refuses a body Forward would refuse for its name: a blank name.
func (m NewNetworkMap) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("forward: network map name is required")
	}
	return nil
}

// NetworkMapPatch is the body of PATCH .../maps/{mapId}. Every field is optional, and a field left nil is NOT sent, so Forward leaves it
// unchanged. A raw field holds the JSON to send, and the JSON literal null clears the setting where Forward accepts that (the defaults and
// bgpSettings; a null name is not read in Forward, so Name is a plain pointer that cannot send one).
//
// Devices only updates the position of devices already on the map (a device that is not on it answers 400): add and remove devices with
// EditDevices. LinkAppearanceRules REPLACES the whole list and gives the rules new ids, so use the rule methods to change one rule and
// keep its id. Annotations replaces the whole list.
type NetworkMapPatch struct {
	Name                   *string            `json:"name,omitempty"`
	Pinned                 *bool              `json:"pinned,omitempty"`
	Devices                []NetworkMapDevice `json:"devices,omitempty"`
	Annotations            json.RawMessage    `json:"annotations,omitempty"`
	DeviceDefaults         json.RawMessage    `json:"deviceDefaults,omitempty"`
	InterfaceDefaults      json.RawMessage    `json:"interfaceDefaults,omitempty"`
	DeviceSettingsToRemove []string           `json:"deviceSettingsToRemove,omitempty"`
	DeviceSettingsToUpdate json.RawMessage    `json:"deviceSettingsToUpdate,omitempty"`
	BGPSettings            json.RawMessage    `json:"bgpSettings,omitempty"`
	LinkAppearanceRules    json.RawMessage    `json:"linkAppearanceRules,omitempty"`
	HiddenLinks            json.RawMessage    `json:"hiddenLinks,omitempty"`
}

// Validate refuses an empty patch (Forward would accept it and change nothing) and a blank name.
func (p NetworkMapPatch) Validate() error {
	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		return errors.New("forward: network map name cannot be blank")
	}
	if p.Name == nil && p.Pinned == nil && p.Devices == nil && p.Annotations == nil && p.DeviceDefaults == nil && p.InterfaceDefaults == nil &&
		p.DeviceSettingsToRemove == nil && p.DeviceSettingsToUpdate == nil && p.BGPSettings == nil && p.LinkAppearanceRules == nil && p.HiddenLinks == nil {
		return errors.New("forward: network map patch changes nothing")
	}
	return nil
}

// NetworkMapDevicePatch is the body of PATCH .../maps/{mapId}/devices: devices to place on the map and devices to take off it. A device
// to add must be in the snapshot (400 otherwise), one already on the map keeps its position, and a name in both lists is refused.
// Removing a device also drops its device settings, interface settings and hidden links. Names compare in lower case.
type NetworkMapDevicePatch struct {
	DevicesToAdd    []NetworkMapDevice `json:"devicesToAdd,omitempty"`
	DevicesToRemove []string           `json:"devicesToRemove,omitempty"`
}

// Validate refuses an empty patch and a device in both lists, as Forward does.
func (p NetworkMapDevicePatch) Validate() error {
	if len(p.DevicesToAdd) == 0 && len(p.DevicesToRemove) == 0 {
		return errors.New("forward: network map device patch changes nothing")
	}
	remove := map[string]bool{}
	for _, name := range p.DevicesToRemove {
		remove[strings.ToLower(name)] = true
	}
	for _, device := range p.DevicesToAdd {
		if strings.TrimSpace(device.Name) == "" {
			return errors.New("forward: a device to add has no name")
		}
		if remove[strings.ToLower(device.Name)] {
			return fmt.Errorf("forward: device %q is in both devicesToAdd and devicesToRemove", device.Name)
		}
	}
	return nil
}

// NetworkMapInterfaceSetting is one interface's display setting on a map. Name is "<device> <port>" with ONE space between the device
// name and the port name. An update REPLACES that interface's whole setting: a flag left nil becomes unset, it is not kept. X and Y go
// together or not at all.
type NetworkMapInterfaceSetting struct {
	Name            string   `json:"name"`
	X               *float64 `json:"x,omitempty"`
	Y               *float64 `json:"y,omitempty"`
	Hidden          *bool    `json:"hidden,omitempty"`
	ShowName        *bool    `json:"showName,omitempty"`
	ShowSpeed       *bool    `json:"showSpeed,omitempty"`
	ShowIP          *bool    `json:"showIp,omitempty"`
	ShowType        *bool    `json:"showType,omitempty"`
	ShowDescription *bool    `json:"showDescription,omitempty"`
	ShowStatus      *bool    `json:"showStatus,omitempty"`
	ShowMTU         *bool    `json:"showMtu,omitempty"`
	ShowMACAddress  *bool    `json:"showMacAddress,omitempty"`
	ShowDuplexMode  *bool    `json:"showDuplexMode,omitempty"`
	ShowMembers     *bool    `json:"showMembers,omitempty"`
	ShowNativeVLAN  *bool    `json:"showNativeVlan,omitempty"`
	ShowAccessVLAN  *bool    `json:"showAccessVlan,omitempty"`
	ShowInboundACL  *bool    `json:"showInboundAcl,omitempty"`
	ShowOutboundACL *bool    `json:"showOutboundAcl,omitempty"`
	ShowVRF         *bool    `json:"showVrf,omitempty"`
}

// NetworkMapInterfaceSettingsPatch is the body of PATCH .../maps/{mapId}/interface-settings. SettingsToRemove holds "<device> <port>"
// names. A port the snapshot lacks answers 400, and so do two updates for the same interface.
type NetworkMapInterfaceSettingsPatch struct {
	SettingsToUpdate []NetworkMapInterfaceSetting `json:"settingsToUpdate,omitempty"`
	SettingsToRemove []string                     `json:"settingsToRemove,omitempty"`
}

// Validate refuses an empty patch, a name that is not "<device> <port>", a lone x or y, and a duplicate, as Forward does.
func (p NetworkMapInterfaceSettingsPatch) Validate() error {
	if len(p.SettingsToUpdate) == 0 && len(p.SettingsToRemove) == 0 {
		return errors.New("forward: network map interface settings patch changes nothing")
	}
	seen := map[string]bool{}
	for _, setting := range p.SettingsToUpdate {
		if !strings.Contains(strings.TrimSpace(setting.Name), " ") {
			return fmt.Errorf("forward: interface setting name %q is not \"<device> <port>\"", setting.Name)
		}
		if (setting.X == nil) != (setting.Y == nil) {
			return fmt.Errorf("forward: interface setting %q: give both x and y or neither", setting.Name)
		}
		key := strings.ToLower(setting.Name)
		if seen[key] {
			return fmt.Errorf("forward: interface setting %q appears twice", setting.Name)
		}
		seen[key] = true
	}
	for _, name := range p.SettingsToRemove {
		if !strings.Contains(strings.TrimSpace(name), " ") {
			return fmt.Errorf("forward: interface name %q is not \"<device> <port>\"", name)
		}
	}
	return nil
}

// NetworkMapLink is a link between two ports, named "<device> <port>". Forward sorts the pair and lower-cases the device names, so the
// order does not matter.
type NetworkMapLink struct {
	Port1 string `json:"port1"`
	Port2 string `json:"port2"`
}

// NetworkMapHiddenLinksPatch is the body of PATCH .../maps/{mapId}/hidden-links (not in the published API). A link to add must have both
// ports in the snapshot (400 otherwise), and a link in both lists is refused.
type NetworkMapHiddenLinksPatch struct {
	HiddenLinksToAdd    []NetworkMapLink `json:"hiddenLinksToAdd,omitempty"`
	HiddenLinksToRemove []NetworkMapLink `json:"hiddenLinksToRemove,omitempty"`
}

// Validate refuses an empty patch and a link that is in both lists.
func (p NetworkMapHiddenLinksPatch) Validate() error {
	if len(p.HiddenLinksToAdd) == 0 && len(p.HiddenLinksToRemove) == 0 {
		return errors.New("forward: network map hidden links patch changes nothing")
	}
	key := func(l NetworkMapLink) string {
		a, b := strings.ToLower(l.Port1), strings.ToLower(l.Port2)
		if a > b {
			a, b = b, a
		}
		return a + "\x00" + b
	}
	remove := map[string]bool{}
	for _, link := range p.HiddenLinksToRemove {
		remove[key(link)] = true
	}
	for _, link := range p.HiddenLinksToAdd {
		if remove[key(link)] {
			return fmt.Errorf("forward: link %q - %q is in both lists", link.Port1, link.Port2)
		}
	}
	return nil
}

// The kinds of link appearance selector and the values they take, from Forward's PhysicalLinkAppearanceSelector and
// BgpLinkAppearanceSelector.
const (
	LinkSelectorPhysical = "PHYSICAL"
	LinkSelectorBGP      = "BGP"

	// LinkType values of a PHYSICAL selector (Forward's LinkType). IPSEC and GRE are tunnel links, which is how a map tells overlay kinds
	// apart; MANAGEMENT is a management link.
	LinkTypePhysical   = "PHYSICAL"
	LinkTypeIPsec      = "IPSEC"
	LinkTypeVXLAN      = "VXLAN"
	LinkTypeGRE        = "GRE"
	LinkTypeIPInIP     = "IP_IN_IP"
	LinkTypeL2VPN      = "L2VPN"
	LinkTypeOpenVPN    = "OPENVPN"
	LinkTypeOTV        = "OTV"
	LinkTypeGeneve     = "GENEVE"
	LinkTypeFabricPath = "FP"
	LinkTypeManagement = "MANAGEMENT"

	// PeeringType values of a BGP selector. Forward's UNKNOWN_LINK is not accepted.
	BGPPeeringInternal = "INTERNAL"
	BGPPeeringExternal = "EXTERNAL"

	// StrokeStyle values.
	StrokeSolid  = "SOLID"
	StrokeDashed = "DASHED"
	StrokeDotted = "DOTTED"

	// The stroke width Forward accepts, in pixels.
	LinkStrokeWidthMin = 1
	LinkStrokeWidthMax = 7
)

// LinkAppearanceSelector names the links a rule styles. Type is LinkSelectorPhysical (then LinkType or LinkSpeedMbps or both) or
// LinkSelectorBGP (then PeeringType). A rule matches on links only, never on a device.
type LinkAppearanceSelector struct {
	Type          string `json:"type"`
	LinkType      string `json:"linkType,omitempty"`
	LinkSpeedMbps *int   `json:"linkSpeedMbps,omitempty"`
	PeeringType   string `json:"peeringType,omitempty"`
}

var linkSpeedsMbps = map[int]bool{100: true, 1000: true, 2500: true, 5000: true, 10000: true, 25000: true, 40000: true, 50000: true, 100000: true, 200000: true, 400000: true, 800000: true, 1600000: true}

// Validate refuses a selector Forward would refuse.
func (s LinkAppearanceSelector) Validate() error {
	switch s.Type {
	case LinkSelectorPhysical:
		if s.LinkType == "" && s.LinkSpeedMbps == nil {
			return errors.New("forward: a PHYSICAL link selector needs linkType or linkSpeedMbps")
		}
		if s.LinkSpeedMbps != nil && !linkSpeedsMbps[*s.LinkSpeedMbps] {
			return fmt.Errorf("forward: linkSpeedMbps %d is not one Forward accepts", *s.LinkSpeedMbps)
		}
		if s.PeeringType != "" {
			return errors.New("forward: a PHYSICAL link selector has no peeringType")
		}
	case LinkSelectorBGP:
		if s.PeeringType != BGPPeeringInternal && s.PeeringType != BGPPeeringExternal {
			return fmt.Errorf("forward: a BGP link selector needs peeringType %s or %s", BGPPeeringInternal, BGPPeeringExternal)
		}
		if s.LinkType != "" || s.LinkSpeedMbps != nil {
			return errors.New("forward: a BGP link selector has no linkType or linkSpeedMbps")
		}
	default:
		return fmt.Errorf("forward: link selector type %q is not %s or %s", s.Type, LinkSelectorPhysical, LinkSelectorBGP)
	}
	return nil
}

// LinkAppearanceRuleDef is what a link appearance rule holds apart from its id: the selector and at least one style.
type LinkAppearanceRuleDef struct {
	Disabled    *bool                  `json:"disabled,omitempty"`
	Selector    LinkAppearanceSelector `json:"selector"`
	StrokeColor string                 `json:"strokeColor,omitempty"`
	StrokeStyle string                 `json:"strokeStyle,omitempty"`
	StrokeWidth *int                   `json:"strokeWidth,omitempty"`
}

func validateStyle(color, style string, width *int, needOne bool) error {
	if needOne && color == "" && style == "" && width == nil {
		return errors.New("forward: a link appearance rule needs strokeColor, strokeStyle or strokeWidth")
	}
	if color != "" {
		if len(color) != 7 || color[0] != '#' {
			return fmt.Errorf("forward: strokeColor %q is not #rrggbb", color)
		}
		for _, c := range color[1:] {
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				return fmt.Errorf("forward: strokeColor %q is not #rrggbb", color)
			}
		}
	}
	switch style {
	case "", StrokeSolid, StrokeDashed, StrokeDotted:
	default:
		return fmt.Errorf("forward: strokeStyle %q is not %s, %s or %s", style, StrokeSolid, StrokeDashed, StrokeDotted)
	}
	if width != nil && (*width < LinkStrokeWidthMin || *width > LinkStrokeWidthMax) {
		return fmt.Errorf("forward: strokeWidth %d is outside %d..%d", *width, LinkStrokeWidthMin, LinkStrokeWidthMax)
	}
	return nil
}

// Validate refuses a definition Forward would refuse.
func (d LinkAppearanceRuleDef) Validate() error {
	if err := d.Selector.Validate(); err != nil {
		return err
	}
	return validateStyle(d.StrokeColor, d.StrokeStyle, d.StrokeWidth, true)
}

// LinkAppearanceRule is a stored rule: its id on the map and its definition. Rules apply in list order.
type LinkAppearanceRule struct {
	ID string `json:"id"`
	LinkAppearanceRuleDef
}

// UnmarshalJSON reads the id and the definition from one flat object, as Forward writes it (the definition is unwrapped into the rule).
// The id may arrive as a number or a string.
func (r *LinkAppearanceRule) UnmarshalJSON(data []byte) error {
	var wire struct {
		ID json.RawMessage `json:"id"`
		LinkAppearanceRuleDef
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	r.LinkAppearanceRuleDef = wire.LinkAppearanceRuleDef
	r.ID = strings.Trim(strings.TrimSpace(string(wire.ID)), `"`)
	if r.ID == "null" {
		r.ID = ""
	}
	return nil
}

// LinkAppearanceRulePatch is the body of PATCH .../link-appearance-rules/{ruleId}. A nil field is not sent and stays as it was. The
// selector must keep the type the rule has. Position is a 0-based index, and one past the end moves the rule last.
type LinkAppearanceRulePatch struct {
	Disabled    *bool                   `json:"disabled,omitempty"`
	Selector    *LinkAppearanceSelector `json:"selector,omitempty"`
	StrokeColor *string                 `json:"strokeColor,omitempty"`
	StrokeStyle *string                 `json:"strokeStyle,omitempty"`
	StrokeWidth *int                    `json:"strokeWidth,omitempty"`
	Position    *int                    `json:"position,omitempty"`
}

// Validate refuses an empty patch and a value Forward would refuse.
func (p LinkAppearanceRulePatch) Validate() error {
	if p.Disabled == nil && p.Selector == nil && p.StrokeColor == nil && p.StrokeStyle == nil && p.StrokeWidth == nil && p.Position == nil {
		return errors.New("forward: link appearance rule patch changes nothing")
	}
	if p.Selector != nil {
		if err := p.Selector.Validate(); err != nil {
			return err
		}
	}
	if p.Position != nil && *p.Position < 0 {
		return errors.New("forward: link appearance rule position cannot be negative")
	}
	color, style := "", ""
	if p.StrokeColor != nil {
		color = *p.StrokeColor
	}
	if p.StrokeStyle != nil {
		style = *p.StrokeStyle
	}
	return validateStyle(color, style, p.StrokeWidth, false)
}

// NetworkMapDirectoryPatch is the body of PATCH .../map-directories/{path}. Path renames or moves the directory (the new full path;
// "/" is refused); MapIDsToMove puts those maps into it (moving them to the root directory takes them out of the tree). The root
// directory itself cannot be moved or renamed.
type NetworkMapDirectoryPatch struct {
	Path         string       `json:"path,omitempty"`
	MapIDsToMove []Identifier `json:"mapIdsToMove,omitempty"`
}

// ValidateDirectoryPath refuses a directory path Forward would refuse: it must start with "/", not end with one (except the root) and
// have no empty segment.
func ValidateDirectoryPath(path string) error {
	switch {
	case !strings.HasPrefix(path, "/"):
		return fmt.Errorf("forward: directory path %q must start with \"/\"", path)
	case path != "/" && strings.HasSuffix(path, "/"):
		return fmt.Errorf("forward: directory path %q must not end with \"/\"", path)
	case strings.Contains(path, "//"):
		return fmt.Errorf("forward: directory path %q has an empty segment", path)
	}
	return nil
}
