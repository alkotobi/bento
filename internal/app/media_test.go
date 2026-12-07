package app

import (
	"context"
	"testing"

	"bento/core/apperr"
	"bento/internal/logx"
	"bento/internal/project"
)

func TestAssetBytesLoadsStoredBlob(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	ctx := context.Background()
	asset, err := a.projects.PutAsset(ctx, project.AssetInput{
		Name: "logo.png", MIME: "image/png", Data: []byte("png-bytes"),
	})
	if err != nil {
		t.Fatalf("PutAsset error = %v", err)
	}

	mime, data, err := a.AssetBytes(ctx, asset.ID)
	if err != nil {
		t.Fatalf("AssetBytes error = %v", err)
	}
	if mime != "image/png" || string(data) != "png-bytes" {
		t.Fatalf("AssetBytes = %q %q, want image/png png-bytes", mime, string(data))
	}
}

func TestAssetBytesMissingIsNotFound(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	_, _, err := a.AssetBytes(context.Background(), "missing")
	if !apperr.Is(err, apperr.ErrMediaNotFound) {
		t.Fatalf("error = %v, want ErrMediaNotFound", err)
	}
}
