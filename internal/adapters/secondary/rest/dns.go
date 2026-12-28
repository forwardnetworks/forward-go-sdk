package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// DNS manages the DNS zone transfer settings: TSIG credentials, DNS groups, their transfer results and the integration switch.
// Preview: appserver DnsSettingsController, DnsGroup, StoredDnsGroup, DnsGroupPatch, NewTsigCredential, TsigCredentialUpdate and
// ZoneTransferResult, read at Forward source 72043a020107, not against a live Forward. Every route is org-wide and needs the org
// operation MANAGE_DNS_SERVICE. A TSIG key is sent in the create and update bodies and appears in no log, error or String.
type DNS service

const (
	dnsTSIGPath   = "/api/tsig-credentials"
	dnsGroupsPath = "/api/integrations/dns/groups"
	dnsPath       = "/api/integrations/dns"
)

func dnsSegment(what, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", errors.New("forward: " + what + " is required")
	}
	return url.PathEscape(value), nil
}

// do sends one request with an optional JSON body and decodes into out (nil for none).
func (s *DNS) do(ctx context.Context, op, method, path string, body, out any) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	var (
		req *http.Request
		err error
	)
	if body != nil {
		req, err = s.client.newJSONRequest(ctx, method, path, body)
	} else {
		req, err = s.client.NewRequest(ctx, method, path, nil)
	}
	if err != nil {
		return nil, err
	}
	req = markOperation(req, op)
	if out == nil {
		return s.client.Do(req, nil)
	}
	return s.client.doRequired(req, out)
}

// ListTSIGCredentials returns every TSIG credential; see ports.DNS.ListTSIGCredentials. Forward answers a bare array.
func (s *DNS) ListTSIGCredentials(ctx context.Context) ([]ports.TSIGCredential, *ports.Response, error) {
	var out listResponse[ports.TSIGCredential]
	resp, err := s.do(ctx, "DNS.ListTSIGCredentials", http.MethodGet, dnsTSIGPath, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Items, resp, nil
}

// CreateTSIGCredential stores a credential; see ports.DNS.CreateTSIGCredential.
func (s *DNS) CreateTSIGCredential(ctx context.Context, input ports.NewTSIGCredential) (*ports.TSIGCredential, *ports.Response, error) {
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	out := new(ports.TSIGCredential)
	resp, err := s.do(ctx, "DNS.CreateTSIGCredential", http.MethodPost, dnsTSIGPath, input, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdateTSIGCredential changes a credential; see ports.DNS.UpdateTSIGCredential.
func (s *DNS) UpdateTSIGCredential(ctx context.Context, id string, patch ports.TSIGCredentialPatch) (*ports.TSIGCredential, *ports.Response, error) {
	seg, err := dnsSegment("TSIG credential id", id)
	if err != nil {
		return nil, nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, nil, err
	}
	out := new(ports.TSIGCredential)
	resp, err := s.do(ctx, "DNS.UpdateTSIGCredential", http.MethodPatch, dnsTSIGPath+"/"+seg, patch, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DeleteTSIGCredential removes a credential; see ports.DNS.DeleteTSIGCredential.
func (s *DNS) DeleteTSIGCredential(ctx context.Context, id string) (*ports.Response, error) {
	seg, err := dnsSegment("TSIG credential id", id)
	if err != nil {
		return nil, err
	}
	return s.do(ctx, "DNS.DeleteTSIGCredential", http.MethodDelete, dnsTSIGPath+"/"+seg, nil, nil)
}

// ListGroups returns every group. Forward answers {"groups": [...]}.
func (s *DNS) ListGroups(ctx context.Context) ([]ports.DNSGroup, *ports.Response, error) {
	out := listResponse[ports.DNSGroup]{Keys: []string{"groups"}}
	resp, err := s.do(ctx, "DNS.ListGroups", http.MethodGet, dnsGroupsPath, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Items, resp, nil
}

// ListGroupsWithResults returns every group with its latest transfer results (?with=transferResults).
func (s *DNS) ListGroupsWithResults(ctx context.Context) ([]ports.DNSGroupWithResults, *ports.Response, error) {
	out := listResponse[ports.DNSGroupWithResults]{Keys: []string{"groups"}}
	resp, err := s.do(ctx, "DNS.ListGroupsWithResults", http.MethodGet, dnsGroupsPath+"?with=transferResults", nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return out.Items, resp, nil
}

// GetGroup returns one group.
func (s *DNS) GetGroup(ctx context.Context, name string) (*ports.DNSGroup, *ports.Response, error) {
	seg, err := dnsSegment("DNS group name", name)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.DNSGroup)
	resp, err := s.do(ctx, "DNS.GetGroup", http.MethodGet, dnsGroupsPath+"/"+seg, nil, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateGroup adds a group.
func (s *DNS) CreateGroup(ctx context.Context, input ports.NewDNSGroup) (*ports.DNSGroup, *ports.Response, error) {
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	out := new(ports.DNSGroup)
	resp, err := s.do(ctx, "DNS.CreateGroup", http.MethodPost, dnsGroupsPath, input, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdateGroup changes a group.
func (s *DNS) UpdateGroup(ctx context.Context, name string, patch ports.DNSGroupPatch) (*ports.Response, error) {
	seg, err := dnsSegment("DNS group name", name)
	if err != nil {
		return nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	return s.do(ctx, "DNS.UpdateGroup", http.MethodPatch, dnsGroupsPath+"/"+seg, patch, nil)
}

// DeleteGroup removes a group.
func (s *DNS) DeleteGroup(ctx context.Context, name string) (*ports.Response, error) {
	seg, err := dnsSegment("DNS group name", name)
	if err != nil {
		return nil, err
	}
	return s.do(ctx, "DNS.DeleteGroup", http.MethodDelete, dnsGroupsPath+"/"+seg, nil, nil)
}

// TransferZone queues a transfer of one zone; see ports.DNS.TransferZone.
func (s *DNS) TransferZone(ctx context.Context, name, zone string) (*ports.Response, error) {
	seg, err := dnsSegment("DNS group name", name)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(zone) == "" {
		return nil, errors.New("forward: DNS zone is required")
	}
	q := url.Values{}
	q.Set("action", "transfer")
	q.Set("zone", zone)
	return s.do(ctx, "DNS.TransferZone", http.MethodPost, dnsGroupsPath+"/"+seg+"?"+q.Encode(), nil, nil)
}

// Configuration returns the integration's switch and counts.
func (s *DNS) Configuration(ctx context.Context) (*ports.DNSConfiguration, *ports.Response, error) {
	out := new(ports.DNSConfiguration)
	resp, err := s.do(ctx, "DNS.Configuration", http.MethodGet, dnsPath, nil, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Enable turns the integration on.
func (s *DNS) Enable(ctx context.Context) (*ports.Response, error) {
	return s.do(ctx, "DNS.Enable", http.MethodPost, dnsPath+"?action=enable", nil, nil)
}

// Disable turns the integration off.
func (s *DNS) Disable(ctx context.Context) (*ports.Response, error) {
	return s.do(ctx, "DNS.Disable", http.MethodPost, dnsPath+"?action=disable", nil, nil)
}
