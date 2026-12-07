package project

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bento/core/apperr"
)

const (
	documentName = "project.json"
	mediaPrefix  = "media/"
	lockSuffix   = ".lock"
)

// bundle is the in-memory representation of a .bento ZIP bundle.
type bundle struct {
	doc   Document
	media map[string][]byte
}

func loadBundle(path string) (bundle, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return bundle{}, apperr.Wrap(apperr.ErrNotFound, "project file not found: "+path, err)
		}
		return bundle{}, apperr.Wrap(apperr.ErrInternal, "open project file", err)
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return bundle{}, apperr.Wrap(apperr.ErrInternal, "stat project file", err)
	}
	zr, err := zip.NewReader(f, st.Size())
	if err != nil {
		return bundle{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid project bundle", err)
	}
	var docBytes []byte
	media := map[string][]byte{}
	for _, zf := range zr.File {
		name := cleanZipName(zf.Name)
		if name == "" || strings.HasSuffix(name, "/") {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return bundle{}, apperr.Wrap(apperr.ErrInvalidRequest, "read project bundle member", err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return bundle{}, apperr.Wrap(apperr.ErrInvalidRequest, "read project bundle member", err)
		}
		switch {
		case name == documentName:
			docBytes = b
		case strings.HasPrefix(name, mediaPrefix):
			id := strings.TrimPrefix(name, mediaPrefix)
			if id == "" || strings.Contains(id, "/") {
				return bundle{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid media member: "+name, nil)
			}
			media[id] = b
		default:
			// ignore unknown members for forward compatibility
		}
	}
	if docBytes == nil {
		return bundle{}, apperr.Wrap(apperr.ErrInvalidRequest, "project bundle missing project.json", nil)
	}
	doc, err := unmarshalDocument(docBytes)
	if err != nil {
		return bundle{}, err
	}
	if err := doc.validate(); err != nil {
		return bundle{}, err
	}
	return bundle{doc: doc, media: media}, nil
}

func writeBundle(path string, b bundle) error {
	if err := b.doc.validate(); err != nil {
		return err
	}
	data, err := marshalBundle(b)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "create project directory", err)
	}
	tmp, err := os.CreateTemp(dir, ".bento-*.tmp")
	if err != nil {
		return apperr.Wrap(apperr.ErrInternal, "create temp project bundle", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return apperr.Wrap(apperr.ErrInternal, "write temp project bundle", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return apperr.Wrap(apperr.ErrInternal, "sync temp project bundle", err)
	}
	if err := tmp.Close(); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "close temp project bundle", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "replace project bundle", err)
	}
	cleanup = false
	return nil
}

func marshalBundle(b bundle) ([]byte, error) {
	docBytes, err := b.doc.marshalJSON()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := addZipFile(zw, documentName, docBytes, fixed); err != nil {
		_ = zw.Close()
		return nil, err
	}
	ids := make([]string, 0, len(b.media))
	for id := range b.media {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := addZipFile(zw, mediaPrefix+id, b.media[id], fixed); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "close project bundle zip", err)
	}
	return buf.Bytes(), nil
}

func addZipFile(zw *zip.Writer, name string, data []byte, t time.Time) error {
	h := &zip.FileHeader{Name: name, Method: zip.Deflate}
	h.Modified = t
	w, err := zw.CreateHeader(h)
	if err != nil {
		return apperr.Wrap(apperr.ErrInternal, "add bundle member "+name, err)
	}
	if _, err := w.Write(data); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "write bundle member "+name, err)
	}
	return nil
}

func cleanZipName(name string) string {
	name = strings.TrimPrefix(name, "./")
	name = strings.TrimPrefix(name, "/")
	return filepath.ToSlash(filepath.Clean("/" + name))[1:]
}
