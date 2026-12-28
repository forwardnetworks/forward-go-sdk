package domain

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Credentials that refer to a secret store (26.12 and later). In a request, a credential's password and SSH key are each a string or a
// SecretRef (HashiCorpVaultKv2Secret.yaml); in a response Forward returns a password id for a string and the reference for a reference
// (StoredCliCredential, StoredHttpCredential). The structs keep their old fields; the references are extra fields that the methods
// below move in and out of the JSON.

// UnmarshalJSON reads {"type":"HASHICORP","secretStoreId","path","key"}.
func (r *SecretRef) UnmarshalJSON(data []byte) error {
	var raw struct {
		SecretStoreID string `json:"secretStoreId"`
		Path          string `json:"path"`
		Key           string `json:"key"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*r = SecretRef{SecretStoreID: raw.SecretStoreID, Path: raw.Path, Key: raw.Key}
	return nil
}

// stringOrRef decodes a password field that is a string (an id, from a build that returns one) or a reference object, or absent.
func stringOrRef(raw json.RawMessage) (string, *SecretRef, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil, nil
	}
	if raw[0] == '"' {
		var id string
		err := json.Unmarshal(raw, &id)
		return id, nil, err
	}
	ref := new(SecretRef)
	if err := json.Unmarshal(raw, ref); err != nil {
		return "", nil, err
	}
	return "", ref, nil
}

// refOnly decodes a field that is a reference object or absent.
func refOnly(raw json.RawMessage) (*SecretRef, error) {
	_, ref, err := stringOrRef(raw)
	return ref, err
}

// applyCredentialRefs moves a decoded password (an id or a reference) and an SSH key reference into a credential's fields. The SSH
// fields are skipped when sshKeyRef is nil.
func applyCredentialRefs(password, sshKey json.RawMessage, sshCert string, passwordID *string, passwordRef, sshKeyRef **SecretRef, certOut *string) error {
	id, ref, err := stringOrRef(password)
	if err != nil {
		return err
	}
	*passwordID, *passwordRef = id, ref
	if sshKeyRef != nil {
		if *sshKeyRef, err = refOnly(sshKey); err != nil {
			return err
		}
		*certOut = sshCert
	}
	return nil
}

// UnmarshalJSON reads a password that is an id or a reference.
func (c *CLICredential) UnmarshalJSON(data []byte) error {
	type plain CLICredential
	aux := struct {
		*plain
		Password json.RawMessage `json:"password"`
		SSHKey   json.RawMessage `json:"sshKey"`
		SSHCert  string          `json:"sshCert"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	return applyCredentialRefs(aux.Password, aux.SSHKey, aux.SSHCert, &c.PasswordID, &c.PasswordRef, &c.SSHKeyRef, &c.SSHCert)
}

// UnmarshalJSON reads a password that is an id or a reference.
func (c *HTTPCredential) UnmarshalJSON(data []byte) error {
	type plain HTTPCredential
	aux := struct {
		*plain
		Password json.RawMessage `json:"password"`
		SSHKey   json.RawMessage `json:"sshKey"`
		SSHCert  string          `json:"sshCert"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	return applyCredentialRefs(aux.Password, aux.SSHKey, aux.SSHCert, &c.PasswordID, &c.PasswordRef, nil, nil)
}

// UnmarshalJSON reads a password that is an id or a reference.
func (c *StoredCLICredential) UnmarshalJSON(data []byte) error {
	type plain StoredCLICredential
	aux := struct {
		*plain
		Password json.RawMessage `json:"password"`
		SSHKey   json.RawMessage `json:"sshKey"`
		SSHCert  string          `json:"sshCert"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	return applyCredentialRefs(aux.Password, aux.SSHKey, aux.SSHCert, &c.PasswordID, &c.PasswordRef, &c.SSHKeyRef, &c.SSHCert)
}

// UnmarshalJSON reads a password that is an id or a reference.
func (c *StoredHTTPCredential) UnmarshalJSON(data []byte) error {
	type plain StoredHTTPCredential
	aux := struct {
		*plain
		Password json.RawMessage `json:"password"`
		SSHKey   json.RawMessage `json:"sshKey"`
		SSHCert  string          `json:"sshCert"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	return applyCredentialRefs(aux.Password, aux.SSHKey, aux.SSHCert, &c.PasswordID, &c.PasswordRef, nil, nil)
}

// UnmarshalJSON reads a password that is an id or a reference.
func (c *OrgHTTPCredential) UnmarshalJSON(data []byte) error {
	type plain OrgHTTPCredential
	aux := struct {
		*plain
		Password json.RawMessage `json:"password"`
		SSHKey   json.RawMessage `json:"sshKey"`
		SSHCert  string          `json:"sshCert"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	return applyCredentialRefs(aux.Password, aux.SSHKey, aux.SSHCert, &c.PasswordID, &c.PasswordRef, nil, nil)
}

// Validate refuses what Forward refuses before the request: a password that is both a string and a reference, an SSH_KEY credential with
// a password or without exactly one key, a key on another type, and a reference with a missing part.
func (c CLICredentialRequest) Validate() error {
	if strings := (c.Password != ""); strings && c.PasswordRef != nil {
		return errors.New("forward: set the password or a password reference, not both")
	}
	for _, ref := range []*SecretRef{c.PasswordRef, c.SSHKeyRef} {
		if ref != nil {
			if err := ref.Validate(); err != nil {
				return err
			}
		}
	}
	if c.Type == "SSH_KEY" {
		if c.Password != "" || c.PasswordRef != nil {
			return errors.New("forward: an SSH_KEY credential takes no password")
		}
		if (c.SSHKey != "") == (c.SSHKeyRef != nil) {
			return errors.New("forward: an SSH_KEY credential needs exactly one of an SSH key and an SSH key reference")
		}
		return nil
	}
	if c.SSHKey != "" || c.SSHKeyRef != nil || c.SSHCert != "" {
		return errors.New("forward: an SSH key and certificate apply to SSH_KEY credentials only")
	}
	if c.Password == "" && c.PasswordRef == nil {
		return errors.New("forward: credential name and password are required")
	}
	return nil
}

// Validate refuses a password that is both a string and a reference, or a reference with a missing part.
func (c HTTPCredentialRequest) Validate() error {
	if c.Password != "" && c.PasswordRef != nil {
		return errors.New("forward: set the password or a password reference, not both")
	}
	if c.PasswordRef != nil {
		return c.PasswordRef.Validate()
	}
	if c.Password == "" {
		return errors.New("forward: credential name and password are required")
	}
	return nil
}

// MarshalJSON sends the password, and the SSH key and certificate, as a string or a reference; the password is left out for an
// SSH_KEY credential.
func (c CLICredentialRequest) MarshalJSON() ([]byte, error) {
	type plain CLICredentialRequest
	// A request that uses none of the new fields is marshalled exactly as it always was, field order included.
	if c.PasswordRef == nil && c.SSHKey == "" && c.SSHKeyRef == nil && c.SSHCert == "" {
		return json.Marshal(plain(c))
	}
	aux := struct {
		plain
		Password any    `json:"password,omitempty"`
		SSHKey   any    `json:"sshKey,omitempty"`
		SSHCert  string `json:"sshCert,omitempty"`
	}{plain: plain(c), SSHCert: c.SSHCert}
	switch {
	case c.PasswordRef != nil:
		aux.Password = c.PasswordRef
	case c.Password != "" || c.Type != "SSH_KEY":
		aux.Password = c.Password
	}
	switch {
	case c.SSHKeyRef != nil:
		aux.SSHKey = c.SSHKeyRef
	case c.SSHKey != "":
		aux.SSHKey = c.SSHKey.Reveal()
	}
	return json.Marshal(aux)
}

// MarshalJSON sends the password as a string or a reference.
func (c HTTPCredentialRequest) MarshalJSON() ([]byte, error) {
	type plain HTTPCredentialRequest
	if c.PasswordRef == nil {
		return json.Marshal(plain(c))
	}
	aux := struct {
		plain
		Password any `json:"password"`
	}{plain: plain(c), Password: c.Password}
	if c.PasswordRef != nil {
		aux.Password = c.PasswordRef
	}
	return json.Marshal(aux)
}

// MarshalJSON sends the changed fields; a password, an SSH key or a certificate that is a string or a reference.
func (p CLICredentialPatch) MarshalJSON() ([]byte, error) {
	type plain CLICredentialPatch
	if p.PasswordRef == nil && p.SSHKey == nil && p.SSHKeyRef == nil && p.SSHCert == nil {
		return json.Marshal(plain(p))
	}
	aux := struct {
		plain
		Password any `json:"password,omitempty"`
		SSHKey   any `json:"sshKey,omitempty"`
		SSHCert  any `json:"sshCert,omitempty"`
	}{plain: plain(p)}
	switch {
	case p.PasswordRef != nil:
		aux.Password = p.PasswordRef
	case p.Password != nil:
		aux.Password = *p.Password
	}
	switch {
	case p.SSHKeyRef != nil:
		aux.SSHKey = p.SSHKeyRef
	case p.SSHKey != nil:
		aux.SSHKey = p.SSHKey.Reveal()
	}
	if p.SSHCert != nil {
		aux.SSHCert = *p.SSHCert
	}
	return json.Marshal(aux)
}

// MarshalJSON sends the changed fields; a password that is a string or a reference.
func (p HTTPCredentialPatch) MarshalJSON() ([]byte, error) {
	type plain HTTPCredentialPatch
	if p.PasswordRef == nil {
		return json.Marshal(plain(p))
	}
	aux := struct {
		plain
		Password any `json:"password,omitempty"`
	}{plain: plain(p)}
	switch {
	case p.PasswordRef != nil:
		aux.Password = p.PasswordRef
	case p.Password != nil:
		aux.Password = *p.Password
	}
	return json.Marshal(aux)
}

// Validate refuses a patch that sets a password or a key both ways, or a reference with a missing part.
func (p CLICredentialPatch) Validate() error {
	if p.Password != nil && p.PasswordRef != nil {
		return errors.New("forward: set the password or a password reference, not both")
	}
	if p.SSHKey != nil && p.SSHKeyRef != nil {
		return errors.New("forward: set the SSH key or an SSH key reference, not both")
	}
	for _, ref := range []*SecretRef{p.PasswordRef, p.SSHKeyRef} {
		if ref != nil {
			if err := ref.Validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

// Validate refuses a patch that sets the password both ways, or a reference with a missing part.
func (p HTTPCredentialPatch) Validate() error {
	if p.Password != nil && p.PasswordRef != nil {
		return errors.New("forward: set the password or a password reference, not both")
	}
	if p.PasswordRef != nil {
		return p.PasswordRef.Validate()
	}
	return nil
}
