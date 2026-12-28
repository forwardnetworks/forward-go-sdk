package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// SystemAnnouncement is the banner Forward's operators post to every user of a
// SaaS deployment (web Announcement record: a message of at most 120
// characters, an optional absolute link, and when it was created).
type SystemAnnouncement struct {
	Message   string    `json:"message"`
	LinkURL   string    `json:"linkUrl,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// MaintenanceWindow is a SaaS deployment's scheduled upgrade window (Forward's MaintenanceWindow record).
// The record's field names and time format differ by build: 1.0.0-261118 and 26.11.2-01 send {"start","end"} as epoch
// milliseconds (@JsonFormat NUMBER); 26.12 and master send {"startsAt","endsAt"} as plain Instants, which Forward's
// mapper writes as ISO 8601 text (Jackson 3 does not write dates as timestamps unless asked), and it reads both text and
// numbers. UnmarshalJSON takes either pair, each time as epoch milliseconds or as RFC 3339 text.
type MaintenanceWindow struct {
	Start time.Time
	End   time.Time
}

// UnmarshalJSON reads the window from either build's names: start/end or startsAt/endsAt, each an epoch-millisecond
// number or an RFC 3339 string. A JSON null leaves the window untouched, and an end that is absent stays the zero time.
// A time in neither form is an error rather than a silent zero.
func (w *MaintenanceWindow) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var wire struct {
		Start    json.RawMessage `json:"start"`
		End      json.RawMessage `json:"end"`
		StartsAt json.RawMessage `json:"startsAt"`
		EndsAt   json.RawMessage `json:"endsAt"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	// pick takes the start/end name when it holds a value, else the startsAt/endsAt name (instants true).
	pick := func(a, b json.RawMessage) (json.RawMessage, bool) {
		if len(bytes.TrimSpace(a)) > 0 && !bytes.Equal(bytes.TrimSpace(a), []byte("null")) {
			return a, false
		}
		return b, true
	}
	startRaw, startInstant := pick(wire.Start, wire.StartsAt)
	start, err := windowTime(startRaw, startInstant)
	if err != nil {
		return fmt.Errorf("maintenance window start: %w", err)
	}
	endRaw, endInstant := pick(wire.End, wire.EndsAt)
	end, err := windowTime(endRaw, endInstant)
	if err != nil {
		return fmt.Errorf("maintenance window end: %w", err)
	}
	w.Start, w.End = start, end
	return nil
}

// windowTime reads one time of a maintenance window: absent or null is the zero time, a number is epoch milliseconds,
// a string is RFC 3339. A number under minMillis (about March 1973 in milliseconds) from the startsAt/endsAt names (instants=true)
// is refused: Forward's mapper writes numeric Instants as milliseconds, but a number written as seconds with a fraction would read as
// January 1970 and look like a real window, so it is an error instead.
func windowTime(raw json.RawMessage, instants bool) (time.Time, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return time.Time{}, nil
	}
	if raw[0] == '"' {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return time.Time{}, err
		}
		t, err := time.Parse(time.RFC3339Nano, text)
		if err != nil {
			return time.Time{}, err
		}
		return t.UTC(), nil
	}
	var millis float64
	if err := json.Unmarshal(raw, &millis); err != nil {
		return time.Time{}, err
	}
	if instants && millis < minMillis {
		return time.Time{}, fmt.Errorf("%v is too small to be epoch milliseconds (seconds?)", millis)
	}
	return time.UnixMilli(int64(millis)).UTC(), nil
}

// minMillis is 1e11 milliseconds, March 1973: no maintenance window is that old, and epoch seconds of any date since 1973 are below it.
const minMillis = 1e11

// MarshalJSON writes the {"start","end"} epoch-millisecond shape of 1.0.0-261118 and 26.11.2-01, which UnmarshalJSON reads back.
func (w MaintenanceWindow) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}{w.Start.UnixMilli(), w.End.UnixMilli()})
}

// Critical state names Forward's /api/critical-states can return. Which appear
// depends on the deployment: the common ones everywhere, the storage ones on
// premises only, MAINTENANCE_WINDOW on SaaS only.
const (
	CriticalCollectorOutdated          = "COLLECTOR_OUTDATED"
	CriticalLicenseCCHExhausted        = "LICENSE_CCH_EXHAUSTED"
	CriticalLicenseCCHGracePeriodEnded = "LICENSE_CCH_GRACE_PERIOD_ENDED"
	CriticalLowStorage                 = "LOW_STORAGE"
	CriticalNoStorage                  = "NO_STORAGE"
	CriticalNoBackupStorage            = "NO_BACKUP_STORAGE"
	CriticalMaintenanceWindow          = "MAINTENANCE_WINDOW"
	CriticalUnlicensed                 = "UNLICENSED"
	CriticalLicenseExpired             = "LICENSE_EXPIRED"
	CriticalLicenseNotStartedYet       = "LICENSE_NOT_STARTED_YET"
)

// CommonCriticalStateNames are returned by every deployment.
var CommonCriticalStateNames = []string{CriticalCollectorOutdated, CriticalLicenseCCHExhausted, CriticalLicenseCCHGracePeriodEnded}

// OnPremCriticalStateNames are returned in addition on an on-premises deployment.
var OnPremCriticalStateNames = []string{CriticalLowStorage, CriticalNoStorage, CriticalNoBackupStorage}

// SaasCriticalStateNames are returned in addition on a SaaS deployment.
var SaasCriticalStateNames = []string{CriticalMaintenanceWindow}

// CriticalStates is /api/critical-states: the org-wide conditions the UI turns
// into its top banner. A false or absent field means the state is not active.
// Reported lists the state names this deployment actually sent, so an absent
// name (the state does not exist here) is distinguishable from a false one.
//
// The license-status states (UNLICENSED, LICENSE_EXPIRED,
// LICENSE_NOT_STARTED_YET) are NOT in this response: the UI derives them from
// the org's license status. LicenseStatusCriticalState does the same mapping
// from Licensing.TierAndStatus.
type CriticalStates struct {
	CollectorOutdated          bool
	LicenseCCHExhausted        bool
	LicenseCCHGracePeriodEnded bool
	LowStorage                 bool
	NoStorage                  bool
	NoBackupStorage            bool
	// MaintenanceWindow is the scheduled upgrade window, or nil when none is
	// scheduled (SaaS reports MAINTENANCE_WINDOW as null then).
	MaintenanceWindow *MaintenanceWindow
	Reported          []string
	// Unknown holds the raw value of every state name this SDK does not model
	// (a future build's new critical state), so a consumer can still read it.
	Unknown map[string]json.RawMessage
}

// MarshalJSON writes the wire shape UnmarshalJSON reads, so a value round-trips.
func (c CriticalStates) MarshalJSON() ([]byte, error) {
	out := map[string]any{}
	for _, name := range c.Reported {
		if raw, ok := c.Unknown[name]; ok {
			out[name] = raw
		}
	}
	for name, v := range map[string]bool{
		CriticalCollectorOutdated: c.CollectorOutdated, CriticalLicenseCCHExhausted: c.LicenseCCHExhausted,
		CriticalLicenseCCHGracePeriodEnded: c.LicenseCCHGracePeriodEnded, CriticalLowStorage: c.LowStorage,
		CriticalNoStorage: c.NoStorage, CriticalNoBackupStorage: c.NoBackupStorage,
	} {
		if c.reports(name) {
			out[name] = v
		}
	}
	if c.reports(CriticalMaintenanceWindow) {
		if c.MaintenanceWindow == nil {
			out[CriticalMaintenanceWindow] = nil
		} else {
			out[CriticalMaintenanceWindow] = c.MaintenanceWindow
		}
	}
	return json.Marshal(out)
}

func (c CriticalStates) reports(name string) bool {
	for _, reported := range c.Reported {
		if reported == name {
			return true
		}
	}
	return false
}

// criticalStatePriority is the UI's order, highest first (core/critical-states.svelte.ts).
var criticalStatePriority = []string{
	CriticalUnlicensed, CriticalLicenseExpired, CriticalLicenseNotStartedYet, CriticalLicenseCCHGracePeriodEnded,
	CriticalNoStorage, CriticalNoBackupStorage, CriticalLowStorage, CriticalMaintenanceWindow,
	CriticalLicenseCCHExhausted, CriticalCollectorOutdated,
}

// UnmarshalJSON reads the state map. Unknown names are kept in Reported and Unknown.
func (c *CriticalStates) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*c = CriticalStates{}
	flag := func(name string, dst *bool) error {
		if value, ok := raw[name]; ok {
			return json.Unmarshal(value, dst)
		}
		return nil
	}
	for name, dst := range map[string]*bool{
		CriticalCollectorOutdated: &c.CollectorOutdated, CriticalLicenseCCHExhausted: &c.LicenseCCHExhausted,
		CriticalLicenseCCHGracePeriodEnded: &c.LicenseCCHGracePeriodEnded, CriticalLowStorage: &c.LowStorage,
		CriticalNoStorage: &c.NoStorage, CriticalNoBackupStorage: &c.NoBackupStorage,
	} {
		if err := flag(name, dst); err != nil {
			return err
		}
	}
	if value, ok := raw[CriticalMaintenanceWindow]; ok && !bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		c.MaintenanceWindow = new(MaintenanceWindow)
		if err := json.Unmarshal(value, c.MaintenanceWindow); err != nil {
			return err
		}
	}
	known := map[string]bool{
		CriticalCollectorOutdated: true, CriticalLicenseCCHExhausted: true, CriticalLicenseCCHGracePeriodEnded: true,
		CriticalLowStorage: true, CriticalNoStorage: true, CriticalNoBackupStorage: true, CriticalMaintenanceWindow: true,
	}
	for name, value := range raw {
		c.Reported = append(c.Reported, name)
		if !known[name] {
			if c.Unknown == nil {
				c.Unknown = map[string]json.RawMessage{}
			}
			c.Unknown[name] = value
		}
	}
	sort.Strings(c.Reported)
	return nil
}

// Active lists the active states reported by the server, highest priority
// first (the UI's order). License-status states are not included.
func (c CriticalStates) Active() []string {
	active := map[string]bool{
		CriticalCollectorOutdated: c.CollectorOutdated, CriticalLicenseCCHExhausted: c.LicenseCCHExhausted,
		CriticalLicenseCCHGracePeriodEnded: c.LicenseCCHGracePeriodEnded, CriticalLowStorage: c.LowStorage,
		CriticalNoStorage: c.NoStorage, CriticalNoBackupStorage: c.NoBackupStorage,
		CriticalMaintenanceWindow: c.MaintenanceWindow != nil,
	}
	var out []string
	for _, name := range criticalStatePriority {
		if active[name] {
			out = append(out, name)
		}
	}
	return out
}

// LicenseStatusCriticalState maps an org's license status (Licensing's
// OrgLicenseStatus: SOFTWARE_CENTRAL, EXEMPT, ACTIVE, NOT_ACTIVE_YET,
// EXPIRED_RECENTLY, EXPIRED; empty when the org has no license) to the
// critical state the UI shows for it, or "" when none applies. It mirrors the
// UI's own derivation; the server does not send these states.
func LicenseStatusCriticalState(status string) string {
	switch status {
	case "":
		return CriticalUnlicensed
	case "EXPIRED_RECENTLY", "EXPIRED":
		return CriticalLicenseExpired
	case "NOT_ACTIVE_YET":
		return CriticalLicenseNotStartedYet
	}
	return ""
}
