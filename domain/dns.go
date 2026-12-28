package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// DNS zone transfer settings: TSIG credentials, DNS groups, transfer results and the integration switch. Preview: appserver
// DnsSettingsController (and DnsGroup, StoredDnsGroup, DnsGroupPatch, NewTsigCredential, TsigCredentialUpdate, ZoneTransferResult)
// as of Forward source 72043a020107. Every call is org-wide and needs the org operation MANAGE_DNS_SERVICE.

// TSIGAlgorithm is a TSIG hashing algorithm as Forward names it.
type TSIGAlgorithm string

// The algorithms Forward accepts (TsigCredential.Algorithm).
const (
	TSIGHmacMD5    TSIGAlgorithm = "HMAC_MD5"
	TSIGHmacSHA1   TSIGAlgorithm = "HMAC_SHA1"
	TSIGHmacSHA224 TSIGAlgorithm = "HMAC_SHA224"
	TSIGHmacSHA256 TSIGAlgorithm = "HMAC_SHA256"
	TSIGHmacSHA384 TSIGAlgorithm = "HMAC_SHA384"
	TSIGHmacSHA512 TSIGAlgorithm = "HMAC_SHA512"
)

var tsigAlgorithms = map[TSIGAlgorithm]bool{
	TSIGHmacMD5: true, TSIGHmacSHA1: true, TSIGHmacSHA224: true, TSIGHmacSHA256: true, TSIGHmacSHA384: true, TSIGHmacSHA512: true,
}

// TSIGKey is a TSIG shared secret, base64 encoded as Forward takes it. It prints as <redacted> through String, %v, %#v, %+v and
// slog, so a value holding one is safe to log; only JSON encoding sends the real text, and nothing in this SDK puts it in an error.
type TSIGKey string

// String redacts the key.
func (TSIGKey) String() string { return "<redacted>" }

// GoString redacts the key for %#v.
func (TSIGKey) GoString() string { return "<redacted>" }

// Format redacts the key for every verb, including %s and %q.
func (k TSIGKey) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(k.String())) }

// LogValue redacts the key for log/slog.
func (TSIGKey) LogValue() slog.Value { return slog.StringValue("<redacted>") }

// Reveal returns the key text, for a caller that must pass it on.
func (k TSIGKey) Reveal() string { return string(k) }

// TSIGCredential is a stored TSIG credential. Forward never returns the key: KeyRef is the id of the stored secret.
type TSIGCredential struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Algorithm   TSIGAlgorithm   `json:"algorithm"`
	KeyName     string          `json:"keyName"`
	KeyRef      string          `json:"key,omitempty"`
	Attribution json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the credential and keeps the attribution fields (createdBy, createdAt and the like, which Forward writes
// on the same level) as one object.
func (c *TSIGCredential) UnmarshalJSON(data []byte) error {
	type plain TSIGCredential
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return err
	}
	c.Attribution = attributionFields(data)
	return nil
}

// NewTSIGCredential is the create body. The key is required and base64 encoded.
type NewTSIGCredential struct {
	Name      string        `json:"name"`
	Algorithm TSIGAlgorithm `json:"algorithm"`
	KeyName   string        `json:"keyName"`
	Key       TSIGKey       `json:"key"`
}

// Validate applies the checks Forward does before it stores a credential.
func (n NewTSIGCredential) Validate() error {
	if strings.TrimSpace(n.Name) == "" {
		return errors.New("forward: TSIG credential name is required")
	}
	if !tsigAlgorithms[n.Algorithm] {
		return fmt.Errorf("forward: %q is not a TSIG algorithm", n.Algorithm)
	}
	if strings.TrimSpace(n.KeyName) == "" {
		return errors.New("forward: TSIG keyName is required")
	}
	if strings.TrimSpace(string(n.Key)) == "" {
		return errors.New("forward: TSIG key is required")
	}
	return nil
}

// TSIGCredentialPatch changes a credential. A nil field sends nothing and keeps the stored value.
type TSIGCredentialPatch struct {
	Name      *string        `json:"name,omitempty"`
	Algorithm *TSIGAlgorithm `json:"algorithm,omitempty"`
	KeyName   *string        `json:"keyName,omitempty"`
	Key       *TSIGKey       `json:"key,omitempty"`
}

// Validate refuses an empty patch and a field Forward would refuse.
func (p TSIGCredentialPatch) Validate() error {
	if p.Name == nil && p.Algorithm == nil && p.KeyName == nil && p.Key == nil {
		return errors.New("forward: the TSIG credential patch changes nothing")
	}
	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		return errors.New("forward: TSIG credential name cannot be empty")
	}
	if p.Algorithm != nil && !tsigAlgorithms[*p.Algorithm] {
		return fmt.Errorf("forward: %q is not a TSIG algorithm", *p.Algorithm)
	}
	if p.KeyName != nil && strings.TrimSpace(*p.KeyName) == "" {
		return errors.New("forward: TSIG keyName cannot be empty")
	}
	if p.Key != nil && strings.TrimSpace(string(*p.Key)) == "" {
		return errors.New("forward: TSIG key cannot be empty")
	}
	return nil
}

// DNSServer is one server a group transfers from. CredentialID is the TSIG credential id, empty for an unsigned transfer.
type DNSServer struct {
	IP           string `json:"ip"`
	CredentialID string `json:"credentialId,omitempty"`
}

// NewDNSGroup is the create body (DnsGroup): a name unique in the org ignoring case, the zones to transfer, the collector that acts
// as the secondary server and at least one server.
type NewDNSGroup struct {
	Name        string      `json:"name"`
	Zones       []string    `json:"zones"`
	CollectorID Identifier  `json:"collectorId"`
	Servers     []DNSServer `json:"servers"`
}

// Validate applies Forward's checks: a name, zones without duplicates, a collector, servers without a duplicate IP.
func (n NewDNSGroup) Validate() error {
	if strings.TrimSpace(n.Name) == "" {
		return errors.New("forward: DNS group name is required")
	}
	return checkDNSGroupBody(n.Zones, n.CollectorID, n.Servers)
}

func checkDNSGroupBody(zones []string, collector Identifier, servers []DNSServer) error {
	if len(zones) == 0 {
		return errors.New("forward: a DNS group needs at least one zone")
	}
	seen := map[string]bool{}
	for _, z := range zones {
		if strings.TrimSpace(z) == "" {
			return errors.New("forward: a DNS zone name cannot be empty")
		}
		if seen[strings.ToLower(z)] {
			return fmt.Errorf("forward: duplicate DNS zone %q", z)
		}
		seen[strings.ToLower(z)] = true
	}
	if strings.TrimSpace(string(collector)) == "" {
		return errors.New("forward: a DNS group needs a collectorId")
	}
	if len(servers) == 0 {
		return errors.New("forward: a DNS group needs at least one server")
	}
	ips := map[string]bool{}
	for _, s := range servers {
		if strings.TrimSpace(s.IP) == "" {
			return errors.New("forward: a DNS server needs an ip")
		}
		if ips[s.IP] {
			return fmt.Errorf("forward: duplicate DNS server ip %q", s.IP)
		}
		ips[s.IP] = true
	}
	return nil
}

// DNSGroup is a stored group: the create fields, whether it is enabled, and the attribution Forward writes on the same level.
type DNSGroup struct {
	Name        string          `json:"name"`
	Zones       []string        `json:"zones"`
	CollectorID Identifier      `json:"collectorId"`
	Servers     []DNSServer     `json:"servers"`
	Enabled     bool            `json:"enabled"`
	Attribution json.RawMessage `json:"-"`
}

// UnmarshalJSON reads the group and keeps the attribution fields as one object.
func (g *DNSGroup) UnmarshalJSON(data []byte) error {
	type plain DNSGroup
	if err := json.Unmarshal(data, (*plain)(g)); err != nil {
		return err
	}
	g.Attribution = attributionFields(data)
	return nil
}

// DNSGroupPatch changes a group. A nil field sends nothing and keeps the stored value; a non-nil Zones or Servers replaces the whole
// list.
type DNSGroupPatch struct {
	Enabled     *bool        `json:"enabled,omitempty"`
	Name        *string      `json:"name,omitempty"`
	Zones       *[]string    `json:"zones,omitempty"`
	CollectorID *Identifier  `json:"collectorId,omitempty"`
	Servers     *[]DNSServer `json:"servers,omitempty"`
}

// Validate refuses an empty patch and a field Forward would refuse.
func (p DNSGroupPatch) Validate() error {
	if p.Enabled == nil && p.Name == nil && p.Zones == nil && p.CollectorID == nil && p.Servers == nil {
		return errors.New("forward: the DNS group patch changes nothing")
	}
	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		return errors.New("forward: DNS group name cannot be empty")
	}
	if p.Zones != nil {
		if err := checkDNSGroupBody(*p.Zones, "x", []DNSServer{{IP: "x"}}); err != nil {
			return err
		}
	}
	if p.CollectorID != nil && strings.TrimSpace(string(*p.CollectorID)) == "" {
		return errors.New("forward: a DNS group needs a collectorId")
	}
	if p.Servers != nil {
		if err := checkDNSGroupBody([]string{"x"}, "x", *p.Servers); err != nil {
			return err
		}
	}
	return nil
}

// DNSAttemptedServer is one server a failed transfer tried.
type DNSAttemptedServer struct {
	IP       string `json:"ip"`
	ErrorMsg string `json:"errorMsg,omitempty"`
	At       string `json:"at,omitempty"`
}

// Zone transfer result statuses.
const (
	ZoneTransferSuccess = "SUCCESS"
	ZoneTransferFailure = "FAILURE"
)

// ZoneTransferResult is the latest transfer of one zone. Forward sends two shapes: a success states the server, the record count,
// the smallest TTL and when it finished; a failure lists the servers it tried. Status says which; it is read from the body when
// Forward states it and otherwise from the failure's attemptedServers.
type ZoneTransferResult struct {
	Status string `json:"status,omitempty"`
	Zone   string `json:"zone"`
	// The success fields.
	DNSServerIP           string `json:"dnsServerIp,omitempty"`
	NumTransferredRecords int    `json:"numTransferredRecords,omitempty"`
	MinTTLSeconds         int64  `json:"minTtlSeconds,omitempty"`
	TransferredAt         string `json:"transferredAt,omitempty"`
	// The failure field.
	AttemptedServers []DNSAttemptedServer `json:"attemptedServers,omitempty"`
	// ClientPackageVersion is the collector version that ran the transfer, as Forward sent it.
	ClientPackageVersion json.RawMessage `json:"clientPackageVersion,omitempty"`
}

// UnmarshalJSON reads the result and settles Status when the body does not state it.
func (r *ZoneTransferResult) UnmarshalJSON(data []byte) error {
	type plain ZoneTransferResult
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return err
	}
	if r.Status == "" {
		if r.AttemptedServers != nil {
			r.Status = ZoneTransferFailure
		} else if r.DNSServerIP != "" || r.TransferredAt != "" {
			r.Status = ZoneTransferSuccess
		}
	}
	return nil
}

// Succeeded reports whether the transfer finished.
func (r ZoneTransferResult) Succeeded() bool { return r.Status == ZoneTransferSuccess }

// DNSGroupWithResults is a group with the latest transfer result of each of its zones that has one.
type DNSGroupWithResults struct {
	DNSGroup
	TransferResults []ZoneTransferResult `json:"transferResults"`
}

// UnmarshalJSON reads the group fields and the results from the one object Forward sends.
func (g *DNSGroupWithResults) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &g.DNSGroup); err != nil {
		return err
	}
	var extra struct {
		TransferResults []ZoneTransferResult `json:"transferResults"`
	}
	if err := json.Unmarshal(data, &extra); err != nil {
		return err
	}
	g.TransferResults = extra.TransferResults
	return nil
}

// DNSConfiguration is the integration's state.
type DNSConfiguration struct {
	Enabled          bool `json:"enabled"`
	NumGroups        int  `json:"numGroups"`
	NumEnabledGroups int  `json:"numEnabledGroups"`
}

// attributionFields returns the attribution fields of a stored object (createdBy, createdAt, updatedBy, updatedAt, with the
// names Forward adds) as one JSON object, or nil when there are none.
func attributionFields(data []byte) json.RawMessage {
	var all map[string]json.RawMessage
	if json.Unmarshal(data, &all) != nil {
		return nil
	}
	out := map[string]json.RawMessage{}
	for k, v := range all {
		if strings.HasPrefix(k, "created") || strings.HasPrefix(k, "updated") {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	b, err := json.Marshal(out)
	if err != nil {
		return nil
	}
	return b
}
