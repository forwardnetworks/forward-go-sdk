package domain

// CVEAnalysis is a network's custom analysis of one CVE for one OS (the published CveAnalysis schema): rules that override the
// automatically computed vulnerability status of the devices they match, with the analysis's attribution. OS is one of the
// published VulnerabilityVendorOs values ("cisco_ios", "juniper_junos", ...). Forward answers an empty Rules list for a CVE and
// OS with no analysis defined.
type CVEAnalysis struct {
	CVEID string            `json:"cveId"`
	OS    string            `json:"os"`
	Rules []CVEAnalysisRule `json:"rules"`
	Attribution
}

// CVEAnalysisRule is one rule of a custom CVE analysis (the published CveAnalysisRule schema). Label is required. Status is
// NOT_VULNERABLE or VULNERABLE (CustomCveStatus). The rule applies to the devices that the device globs, tags, location IDs,
// OS versions and models select. Rules are evaluated in order, so a device takes the first rule that matches it.
type CVEAnalysisRule struct {
	Label       string   `json:"label"`
	Comment     string   `json:"comment,omitempty"`
	Status      string   `json:"status,omitempty"`
	DeviceGlobs []string `json:"deviceGlobs,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	LocationIDs []string `json:"locationIds,omitempty"`
	OSVersions  []string `json:"osVersions,omitempty"`
	Models      []string `json:"models,omitempty"`
}
