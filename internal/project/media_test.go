package project

import (
	"context"
	"testing"

	"bento/core/apperr"
)

func TestManagerAssetsRoundTrip(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	asset, err := mgr.PutAsset(ctx, AssetInput{Name: "hero.png", MIME: "image/png", Data: []byte{1, 2, 3}})
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if asset.ID != "m1" || asset.SizeBytes != 3 || asset.Kind != "image" {
		t.Fatalf("asset: %+v", asset)
	}
	got, data, err := mgr.GetAsset(ctx, asset.ID)
	if err != nil || got.Name != "hero.png" || string(data) != string([]byte{1, 2, 3}) {
		t.Fatalf("get: %v %+v %v", err, got, data)
	}
	list, err := mgr.ListAssets(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}
	if err := mgr.DeleteAsset(ctx, asset.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, _, err := mgr.GetAsset(ctx, asset.ID); !apperr.Is(err, apperr.ErrMediaNotFound) {
		t.Fatalf("expected media_not_found, got %v", err)
	}
}
