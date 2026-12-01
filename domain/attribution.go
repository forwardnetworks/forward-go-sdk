package domain

// Attribution is who created and who last changed a stored object, and when (Forward's published Attribution schema). The
// times are ISO-8601 strings as Forward writes them; parse them before comparing. A type that embeds it decodes the six
// properties at its own top level, as Forward sends them.
type Attribution struct {
	CreatedByID string `json:"createdById,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	CreatedBy   string `json:"createdBy,omitempty"`
	UpdatedByID string `json:"updatedById,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
	UpdatedBy   string `json:"updatedBy,omitempty"`
}
