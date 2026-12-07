package app

import (
	"context"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/layout"
	"bento/internal/logx"
)

func TestLayoutComponentsListsSchemas(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	resp, err := a.Transport().Call(context.Background(), protocol.NewRequest("l1", "layout.components", nil))
	if err != nil || !resp.OK {
		t.Fatalf("layout.components: %v %+v", err, resp)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("result type = %T", resp.Result)
	}
	if result["version"] != layout.CurrentVersion {
		t.Fatalf("version = %#v", result["version"])
	}
	schemas, ok := result["components"].([]layout.ComponentSchema)
	if !ok || len(schemas) == 0 {
		t.Fatalf("components = %#v", result["components"])
	}
}

func TestLayoutValidateReportsIssues(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	ctx := context.Background()

	valid := layout.Layout{Version: layout.CurrentVersion, Components: []layout.Component{
		{ID: "a", Type: "text", Rect: layout.Rect{W: 10, H: 10}},
	}}
	resp, err := a.Transport().Call(ctx, protocol.NewRequest("l2", "layout.validate", map[string]any{"layout": valid}))
	if err != nil || !resp.OK {
		t.Fatalf("layout.validate: %v %+v", err, resp)
	}
	result := resp.Result.(map[string]any)
	if result["valid"] != true {
		t.Fatalf("valid result = %#v", result)
	}

	invalid := layout.Layout{Version: 99, Components: []layout.Component{
		{ID: "a", Type: "text", Rect: layout.Rect{W: 10, H: 10}},
	}}
	resp, err = a.Transport().Call(ctx, protocol.NewRequest("l3", "layout.validate", map[string]any{"layout": invalid}))
	if err != nil || !resp.OK {
		t.Fatalf("layout.validate invalid: %v %+v", err, resp)
	}
	result = resp.Result.(map[string]any)
	if result["valid"] != false {
		t.Fatalf("invalid result = %#v", result)
	}
	if issues, ok := result["issues"].([]layout.Issue); !ok || len(issues) == 0 {
		t.Fatalf("issues = %#v", result["issues"])
	}
}

func TestLayoutResolveBindsData(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	doc := layout.Layout{Version: layout.CurrentVersion, Components: []layout.Component{
		{ID: "name", Type: "text", Rect: layout.Rect{W: 100, H: 20},
			Binding: &layout.Binding{Source: layout.BindingField, Field: "name"}},
	}}
	resp, err := a.Transport().Call(context.Background(), protocol.NewRequest("l4", "layout.resolve",
		map[string]any{"layout": doc, "width": 800, "data": map[string]any{"name": "Ada"}}))
	if err != nil || !resp.OK {
		t.Fatalf("layout.resolve: %v %+v", err, resp)
	}
	model, ok := resp.Result.(layout.RenderModel)
	if !ok {
		t.Fatalf("result type = %T", resp.Result)
	}
	if model.Breakpoint != "tablet" || len(model.Nodes) != 1 {
		t.Fatalf("model = %+v", model)
	}
	if !model.Nodes[0].Bound || model.Nodes[0].Props["text"] != "Ada" {
		t.Fatalf("node = %+v", model.Nodes[0])
	}
}

func TestLayoutResolveRejectsInvalidLayout(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	resp, err := a.Transport().Call(context.Background(), protocol.NewRequest("l5", "layout.resolve",
		map[string]any{"layout": layout.Layout{Version: 0}}))
	if err != nil {
		t.Fatalf("transport error: %v", err)
	}
	if resp.OK || resp.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("resolve invalid = %+v", resp)
	}
}
