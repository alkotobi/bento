package project

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"bento/core/apperr"
)

// AssetInput describes a blob to store.
type AssetInput struct {
	// Name is the original display/file name.
	Name string
	// Kind is "image" or "file"; empty defaults from MIME/name.
	Kind string
	// MIME is the media type; empty defaults to application/octet-stream.
	MIME string
	// Data is the blob bytes.
	Data []byte
}

// PutAsset stores a media blob and returns its metadata.
func (m *Manager) PutAsset(_ context.Context, in AssetInput) (Asset, error) {
	if len(in.Data) == 0 {
		return Asset{}, apperr.Wrap(apperr.ErrInvalidRequest, "asset data is required", nil)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeWritable()
	if err != nil {
		return Asset{}, err
	}
	id := ap.doc.nextAssetID()
	name := strings.TrimSpace(in.Name)
	mime := strings.TrimSpace(in.MIME)
	if mime == "" {
		mime = "application/octet-stream"
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		if strings.HasPrefix(mime, "image/") {
			kind = "image"
		} else {
			kind = "file"
		}
	}
	asset := Asset{
		ID:        id,
		Kind:      kind,
		MIME:      mime,
		SizeBytes: int64(len(in.Data)),
		Name:      name,
		CreatedAt: m.clock.Now().UTC().Format(time.RFC3339),
	}
	cp := make([]byte, len(in.Data))
	copy(cp, in.Data)
	key := mediaKey(asset)
	ap.media[key] = cp
	ap.doc.Assets = append(ap.doc.Assets, asset)
	ap.dirty = true
	return asset, nil
}

// GetAsset returns metadata and bytes for an asset.
func (m *Manager) GetAsset(_ context.Context, id string) (Asset, []byte, error) {
	id = strings.TrimSpace(id)
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeReadable()
	if err != nil {
		return Asset{}, nil, err
	}
	for _, a := range ap.doc.Assets {
		if a.ID == id {
			b, ok := ap.media[mediaKey(a)]
			if !ok {
				// fallback: look up by bare id
				b, ok = ap.media[id]
			}
			if !ok {
				return Asset{}, nil, apperr.Wrap(apperr.ErrMediaNotFound, "media blob missing: "+id, nil)
			}
			cp := make([]byte, len(b))
			copy(cp, b)
			return a, cp, nil
		}
	}
	return Asset{}, nil, apperr.Wrap(apperr.ErrMediaNotFound, "asset not found: "+id, nil)
}

// ListAssets returns asset metadata in insertion order.
func (m *Manager) ListAssets(_ context.Context) ([]Asset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeReadable()
	if err != nil {
		return nil, err
	}
	out := make([]Asset, len(ap.doc.Assets))
	copy(out, ap.doc.Assets)
	return out, nil
}

// DeleteAsset removes an asset metadata row and blob.
func (m *Manager) DeleteAsset(_ context.Context, id string) error {
	id = strings.TrimSpace(id)
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeWritable()
	if err != nil {
		return err
	}
	idx := -1
	var asset Asset
	for i, a := range ap.doc.Assets {
		if a.ID == id {
			idx = i
			asset = a
			break
		}
	}
	if idx < 0 {
		return apperr.Wrap(apperr.ErrMediaNotFound, "asset not found: "+id, nil)
	}
	delete(ap.media, mediaKey(asset))
	delete(ap.media, id)
	ap.doc.Assets = append(ap.doc.Assets[:idx], ap.doc.Assets[idx+1:]...)
	ap.dirty = true
	return nil
}

func mediaKey(a Asset) string {
	ext := extensionFor(a.MIME, a.Name)
	if ext == "" {
		return a.ID
	}
	return a.ID + ext
}

func extensionFor(mime, name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".pdf", ".txt", ".json", ".csv":
		return ext
	}
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/svg+xml":
		return ".svg"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "application/json":
		return ".json"
	case "text/csv":
		return ".csv"
	default:
		return ""
	}
}
