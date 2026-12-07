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
