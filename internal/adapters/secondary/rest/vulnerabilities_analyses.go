package rest

import (
	"context"
	"net/http"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The custom CVE analyses Forward publishes for 26.11 (vulnerability-analysis.yaml). Verified against Forward's published API
// files and source, not against a live Forward.

func (s *Vulnerabilities) analysesPath(networkID, cveID string) (string, error) {
	cve, err := requiredSegment("CVE ID", cveID)
	if err != nil {
		return "", err
	}
	return s.client.networkSubPath(networkID, "vulnerabilities", cve, "analyses")
}

func (s *Vulnerabilities) analysisPath(networkID, cveID, os string) (string, error) {
	base, err := s.analysesPath(networkID, cveID)
	if err != nil {
		return "", err
	}
	segment, err := requiredSegment("OS", os)
	if err != nil {
		return "", err
	}
	return base + "/" + segment, nil
}

// Analyses returns the network's custom analyses of a CVE. Published getCveAnalyses: GET
// /api/networks/{networkId}/vulnerabilities/{cveId}/analyses ({"analyses": [...]}).
func (s *Vulnerabilities) Analyses(ctx context.Context, networkID, cveID string) ([]ports.CVEAnalysis, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.analysesPath(networkID, cveID)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "Vulnerabilities.Analyses")
	result := listResponse[ports.CVEAnalysis]{Keys: []string{"analyses"}, AllowEmptyObject: true}
	resp, err := s.client.doRequired(req, &result)
	if err != nil {
		return nil, resp, err
	}
	return result.Items, resp, nil
}

// Analysis returns the custom analysis of a CVE for one OS. Published getCveAnalysis: GET
// /api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}.
func (s *Vulnerabilities) Analysis(ctx context.Context, networkID, cveID, os string) (*ports.CVEAnalysis, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.analysisPath(networkID, cveID, os)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "Vulnerabilities.Analysis")
	out := new(ports.CVEAnalysis)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// PutAnalysis creates or REPLACES the custom analysis of a CVE for one OS: a rule not in rules is removed. Published
// putCveAnalysis: PUT /api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os} with {"rules": [...]} (204).
func (s *Vulnerabilities) PutAnalysis(ctx context.Context, networkID, cveID, os string, rules []ports.CVEAnalysisRule) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.analysisPath(networkID, cveID, os)
	if err != nil {
		return nil, err
	}
	if rules == nil {
		rules = []ports.CVEAnalysisRule{}
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, map[string][]ports.CVEAnalysisRule{"rules": rules})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Vulnerabilities.PutAnalysis")
	return s.client.Do(req, nil)
}

// DeleteAnalysis deletes the custom analysis of a CVE for one OS. Published deleteCveAnalysis: DELETE
// /api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os} (204).
func (s *Vulnerabilities) DeleteAnalysis(ctx context.Context, networkID, cveID, os string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.analysisPath(networkID, cveID, os)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Vulnerabilities.DeleteAnalysis")
	return s.client.Do(req, nil)
}

// AppendAnalysisRule adds rule after the existing rules of the custom analysis of a CVE for one OS. Published
// appendCveAnalysisRule: POST /api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}/rules (204).
func (s *Vulnerabilities) AppendAnalysisRule(ctx context.Context, networkID, cveID, os string, rule ports.CVEAnalysisRule) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.analysisPath(networkID, cveID, os)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path+"/rules", rule)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Vulnerabilities.AppendAnalysisRule")
	return s.client.Do(req, nil)
}
