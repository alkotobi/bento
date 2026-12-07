package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"bento/internal/app"
	"bento/internal/layout"
	"bento/internal/logx"
)

func newLayoutRunner() *Runner {
	return New(app.New(fixedClock(), logx.Nop{}).Transport(), nil, nil)
}

func TestLayoutComponentsCommand(t *testing.T) {
	r := newLayoutRunner()
	response := runCLIJSON(t, r, "layout", "components")
	result, ok := response.Result.(map[string]any)
	if !ok {
		t.Fatalf("result type = %T", response.Result)
	}
	components, ok := result["components"].([]any)
	if !ok || len(components) == 0 {
		t.Fatalf("components = %#v", result["components"])
	}
}

func TestLayoutValidateCommand(t *testing.T) {
	r := newLayoutRunner()
	valid := `{"version":1,"components":[{"id":"a","type":"text","rect":{"x":0,"y":0,"w":10,"h":10}}]}`
	response := runCLIJSON(t, r, "layout", "validate", valid)
	result := response.Result.(map[string]any)
	if result["valid"] != true {
		t.Fatalf("valid result = %#v", result)
	}

	invalid := `{"version":99,"components":[]}`
	response = runCLIJSON(t, r, "layout", "validate", invalid)
	result = response.Result.(map[string]any)
	if result["valid"] != false {
		t.Fatalf("invalid result = %#v", result)
	}
	if issues, ok := result["issues"].([]any); !ok || len(issues) == 0 {
		t.Fatalf("issues = %#v", result["issues"])
	}
}

func TestLayoutRenderCommandAppliesBindingAndBreakpoint(t *testing.T) {
	r := newLayoutRunner()
	doc := `{"version":1,"components":[{"id":"name","type":"text","rect":{"x":0,"y":0,"w":100,"h":20},"binding":{"source":"field","field":"name"}}]}`
	response := runCLIJSON(t, r, "layout", "render", doc, "--width", "390", "--data", `{"name":"Ada"}`)

	data, err := json.Marshal(response.Result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var model layout.RenderModel
	if err := json.Unmarshal(data, &model); err != nil {
		t.Fatalf("decode model: %v", err)
	}
	if model.Breakpoint != "mobile" || model.Width != 390 {
		t.Fatalf("model = %+v", model)
	}
	if len(model.Nodes) != 1 || !model.Nodes[0].Bound || model.Nodes[0].Props["text"] != "Ada" {
		t.Fatalf("nodes = %+v", model.Nodes)
	}
}

func TestLayoutRenderRejectsInvalidLayout(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)
	code := r.Run(context.Background(), []string{"layout", "render", `{"version":99}`, "--json"})
	if code == 0 {
		t.Fatalf("expected non-zero exit")
	}
}

func TestLayoutSaveGetListDeleteCommands(t *testing.T) {
	r := newLayoutRunner()
	doc := `{"version":1,"name":"Main","components":[{"id":"a","type":"text","rect":{"x":0,"y":0,"w":10,"h":10}}]}`

	var saved layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "save", doc), &saved)
	if saved.ID != "l1" || saved.Name != "Main" {
		t.Fatalf("saved = %+v", saved)
	}

	var got layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "get", "l1"), &got)
	if got.ID != "l1" || got.Layout.Version != layout.CurrentVersion {
		t.Fatalf("got = %+v", got)
	}

	var list []layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "list"), &list)
	if len(list) != 1 || list[0].ID != "l1" {
		t.Fatalf("list = %+v", list)
	}

	var deleted map[string]bool
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "delete", "l1"), &deleted)
	if !deleted["deleted"] {
		t.Fatalf("delete result = %+v", deleted)
	}

	var missing []layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "list"), &missing)
	if len(missing) != 0 {
		t.Fatalf("list after delete = %+v", missing)
	}
}

func TestLayoutSaveOverwritesWithID(t *testing.T) {
	r := newLayoutRunner()
	first := `{"version":1,"name":"First","components":[]}`
	second := `{"version":1,"name":"Second","components":[]}`

	var saved layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "save", first, "--id", "main"), &saved)
	if saved.ID != "main" || saved.Name != "First" {
		t.Fatalf("first save = %+v", saved)
	}

	decodeCLIResult(t, runCLIJSON(t, r, "layout", "save", second, "--id", "main"), &saved)
	if saved.Name != "Second" {
		t.Fatalf("overwrite = %+v", saved)
	}

	var list []layout.Saved
	decodeCLIResult(t, runCLIJSON(t, r, "layout", "list"), &list)
	if len(list) != 1 || list[0].Name != "Second" {
		t.Fatalf("list after overwrite = %+v", list)
	}
}
