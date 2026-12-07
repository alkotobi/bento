package project

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"bento/core/apperr"
	"bento/internal/layout"
)

// CurrentFormatVersion is the bundle's project.json format version.
const CurrentFormatVersion = 1

// Info describes the active project state exposed by services and CLI.
type Info struct {
	// ID is a stable local identifier for the active project.
	ID string `json:"ID"`
	// Name is the project display name.
	Name string `json:"Name"`
	// Path is the bundle path; empty for an unsaved in-memory project.
	Path string `json:"Path,omitempty"`
	// FormatVersion is the on-disk/loaded format version.
	FormatVersion int `json:"FormatVersion"`
	// ReadOnly reports whether writes are blocked by another writer lock.
	ReadOnly bool `json:"ReadOnly"`
	// Dirty reports whether in-memory state differs from last saved state.
	Dirty bool `json:"Dirty"`
	// Layouts is the number of project-scoped layouts.
	Layouts int `json:"Layouts"`
	// Assets is the number of stored asset metadata rows.
	Assets int `json:"Assets"`
	// Connections is the number of stored non-secret connection configs.
	Connections int `json:"Connections"`
	// CreatedAt is the project creation timestamp (RFC3339 UTC).
	CreatedAt string `json:"CreatedAt,omitempty"`
}

// ConnectionConfig stores non-secret database connection metadata.
type ConnectionConfig struct {
	// Name is a user-facing connection name.
	Name string `json:"name,omitempty"`
	// Engine is the provider name passed to database.connect.
	Engine string `json:"engine"`
	// Mode is "managed" or "external".
	Mode string `json:"mode,omitempty"`
	// AllowWrites is the external-mode write opt-in.
	AllowWrites bool `json:"allowWrites,omitempty"`
	// DSNRef is an OS keyring reference resolved at connect time.
	DSNRef string `json:"dsnRef,omitempty"`
}

// Asset is non-secret metadata for a stored media blob.
type Asset struct {
	// ID is the stable asset identifier and media member key.
	ID string `json:"id"`
	// Kind is "image" or "file".
	Kind string `json:"kind"`
	// MIME is the detected/declared media type.
	MIME string `json:"mime"`
	// SizeBytes is the stored blob size.
	SizeBytes int64 `json:"sizeBytes"`
	// Name is the original display/file name.
	Name string `json:"name,omitempty"`
	// CreatedAt is the RFC3339 UTC creation timestamp.
	CreatedAt string `json:"createdAt"`
}

// Document is the canonical bundle project.json payload.
type Document struct {
	FormatVersion int                        `json:"formatVersion"`
	Name          string                     `json:"name"`
	CreatedAt     string                     `json:"createdAt"`
	UpdatedAt     string                     `json:"updatedAt"`
	Layouts       []layout.Saved             `json:"layouts"`
	Connections   []ConnectionConfig         `json:"connections,omitempty"`
	Assets        []Asset                    `json:"assets,omitempty"`
	Extra         map[string]json.RawMessage `json:"-"`
}

// newDocument creates an empty v1 project document.
func newDocument(name string, now time.Time) Document {
	ts := now.UTC().Format(time.RFC3339)
	return Document{
		FormatVersion: CurrentFormatVersion,
		Name:          strings.TrimSpace(name),
		CreatedAt:     ts,
		UpdatedAt:     ts,
		Layouts:       []layout.Saved{},
		Connections:   []ConnectionConfig{},
		Assets:        []Asset{},
		Extra:         map[string]json.RawMessage{},
	}
}

// normalize fills defaults so in-memory operations have stable zero values.
func (d *Document) normalize() {
	if d.FormatVersion == 0 {
		d.FormatVersion = CurrentFormatVersion
	}
	d.Name = strings.TrimSpace(d.Name)
	if d.Layouts == nil {
		d.Layouts = []layout.Saved{}
	}
	if d.Connections == nil {
		d.Connections = []ConnectionConfig{}
	}
	if d.Assets == nil {
		d.Assets = []Asset{}
	}
	if d.Extra == nil {
		d.Extra = map[string]json.RawMessage{}
	}
}

// validate reports format/document problems as typed invalid-request errors.
func (d *Document) validate() error {
	d.normalize()
	if d.FormatVersion < 1 {
		return apperr.Wrap(apperr.ErrInvalidRequest, "invalid project format version", nil)
	}
	if d.Name == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest, "empty project name", nil)
	}
	seenLayouts := map[string]bool{}
	for _, l := range d.Layouts {
		id := strings.TrimSpace(l.ID)
		if id == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, "layout id is required", nil)
		}
		if seenLayouts[id] {
			return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate layout id: "+id, nil)
		}
		seenLayouts[id] = true
	}
	seenAssets := map[string]bool{}
	for _, a := range d.Assets {
		id := strings.TrimSpace(a.ID)
		if id == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, "asset id is required", nil)
		}
		if seenAssets[id] {
			return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate asset id: "+a.ID, nil)
		}
		seenAssets[id] = true
	}
	seenConnections := map[string]bool{}
	for _, c := range d.Connections {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, "connection name is required", nil)
		}
		if seenConnections[name] {
			return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate connection name: "+name, nil)
		}
		seenConnections[name] = true
		if strings.TrimSpace(c.Engine) == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, "connection engine is required: "+name, nil)
		}
	}
	return nil
}

func (d Document) marshalJSON() ([]byte, error) {
	d.normalize()
	base := map[string]any{
		"formatVersion": d.FormatVersion,
		"name":          d.Name,
		"createdAt":     d.CreatedAt,
		"updatedAt":     d.UpdatedAt,
		"layouts":       d.Layouts,
		"connections":   d.Connections,
		"assets":        d.Assets,
	}
	// Preserve unknown top-level fields.
	for k, v := range d.Extra {
		if _, exists := base[k]; exists {
			continue
		}
		var raw any
		if err := json.Unmarshal(v, &raw); err != nil {
			return nil, apperr.Wrap(apperr.ErrInvalidRequest, "invalid preserved field "+k, err)
		}
		base[k] = raw
	}
	b, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "marshal project document", err)
	}
	return append(b, '\n'), nil
}

func unmarshalDocument(data []byte) (Document, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Document{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid project.json", err)
	}
	doc := Document{Extra: map[string]json.RawMessage{}}
	known := map[string]bool{
		"formatVersion": true, "name": true, "createdAt": true, "updatedAt": true,
		"layouts": true, "connections": true, "assets": true,
	}
	for k, v := range raw {
		if !known[k] {
			doc.Extra[k] = v
		}
	}
	if err := decodeJSON(raw["formatVersion"], &doc.FormatVersion); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["name"], &doc.Name); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["createdAt"], &doc.CreatedAt); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["updatedAt"], &doc.UpdatedAt); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["layouts"], &doc.Layouts); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["connections"], &doc.Connections); err != nil {
		return Document{}, err
	}
	if err := decodeJSON(raw["assets"], &doc.Assets); err != nil {
		return Document{}, err
	}
	doc.normalize()
	return doc, nil
}

func decodeJSON(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "invalid project.json field", err)
	}
	return nil
}

// layoutIndex returns the layout index by id.
func (d *Document) layoutIndex(id string) int {
	for i, l := range d.Layouts {
		if l.ID == id {
			return i
		}
	}
	return -1
}

func (d *Document) nextLayoutID() string {
	max := 0
	for _, l := range d.Layouts {
		id := strings.TrimPrefix(l.ID, "l")
		if id == l.ID || id == "" {
			continue
		}
		n := 0
		for _, r := range id {
			if r < '0' || r > '9' {
				n = 0
				break
			}
			n = n*10 + int(r-'0')
		}
		if n > max {
			max = n
		}
	}
	return "l" + itoa(max+1)
}

func (d *Document) nextAssetID() string {
	max := 0
	for _, a := range d.Assets {
		id := strings.TrimPrefix(a.ID, "m")
		if id == a.ID || id == "" {
			continue
		}
		n := 0
		valid := true
		for _, r := range id {
			if r < '0' || r > '9' {
				valid = false
				break
			}
			n = n*10 + int(r-'0')
		}
		if valid && n > max {
			max = n
		}
	}
	return "m" + itoa(max+1)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		n = -n
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
