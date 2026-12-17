package layout

import (
	"context"
	"testing"
)

// actionLayout is a valid version 2 layout with a button wired to a navigate
// action and a small registry exercising each action type.
func actionLayout() Layout {
	return Layout{
		Version: CurrentVersion,
		Actions: map[string]Action{
			"edit":    {Type: ActionNavigate, Layout: "detail"},
			"create":  {Type: ActionRecordCreate, Table: "people"},
			"update":  {Type: ActionRecordUpdate, Table: "people", KeyField: "person_id"},
			"delete":  {Type: ActionRecordDelete, Table: "people"},
			"save":    {Type: ActionFormSave, Table: "people"},
			"cancel":  {Type: ActionFormCancel},
			"compute": {Type: ActionScriptRun, Script: "bento.ping()"},
			"help":    {Type: ActionOpenURL, URL: "https://example.com/help"},
		},
		Components: []Component{
			{ID: "go", Type: "button", ActionID: "edit", Rect: Rect{X: 0, Y: 0, W: 120, H: 32},
				Props: map[string]any{"label": "Open"}},
		},
	}
}

func TestValidateAcceptsActions(t *testing.T) {
	if issues := Validate(actionLayout(), NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(actions) = %+v, want none", issues)
	}
}

func TestValidateAcceptsVersionOne(t *testing.T) {
	l := validLayout()
	l.Version = 1
	if issues := Validate(l, NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(v1) = %+v, want none", issues)
	}
}

func TestUpgradedNormalizesOldVersions(t *testing.T) {
	l := Layout{Version: 1}
	if got := l.Upgraded().Version; got != CurrentVersion {
		t.Fatalf("Upgraded(v1).Version = %d, want %d", got, CurrentVersion)
	}
	future := Layout{Version: CurrentVersion + 1}
	if got := future.Upgraded().Version; got != CurrentVersion+1 {
		t.Fatalf("Upgraded(future).Version = %d, want unchanged", got)
	}
}

func TestStoreUpgradesSavedLayouts(t *testing.T) {
	store := NewMemoryStore(nil)
	saved, err := store.Save(context.Background(), "l1", Layout{Version: 1, Components: []Component{
		{ID: "a", Type: "text", Rect: Rect{X: 0, Y: 0, W: 100, H: 20}},
	}})
	if err != nil {
		t.Fatalf("Save(v1) error = %v", err)
	}
	if saved.Layout.Version != CurrentVersion {
		t.Fatalf("saved version = %d, want %d", saved.Layout.Version, CurrentVersion)
	}
}

func TestValidateRejectsBadActions(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Layout)
		code   string
	}{
		{"unknown type", func(l *Layout) { l.Actions["edit"] = Action{Type: "explode"} }, "unknown_action_type"},
		{"missing type", func(l *Layout) { l.Actions["edit"] = Action{} }, "invalid_action"},
		{"empty id", func(l *Layout) { l.Actions[" "] = Action{Type: ActionNavigate, Layout: "x"} }, "empty_action_id"},
		{"navigate without layout", func(l *Layout) { l.Actions["edit"] = Action{Type: ActionNavigate} }, "invalid_action"},
		{"record without table", func(l *Layout) { l.Actions["create"] = Action{Type: ActionRecordCreate} }, "invalid_action"},
		{"form save without table", func(l *Layout) { l.Actions["save"] = Action{Type: ActionFormSave} }, "invalid_action"},
		{"script without source", func(l *Layout) { l.Actions["compute"] = Action{Type: ActionScriptRun} }, "invalid_action"},
		{"relative url", func(l *Layout) { l.Actions["help"] = Action{Type: ActionOpenURL, URL: "/help"} }, "invalid_action"},
		{"unknown reference", func(l *Layout) { l.Components[0].ActionID = "missing" }, "unknown_action"},
		{"non-button reference", func(l *Layout) { l.Components[0].Type = "text" }, "action_not_supported"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := actionLayout()
			tc.mutate(&l)
			if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, tc.code) {
				t.Fatalf("issues = %+v, want %s", issues, tc.code)
			}
		})
	}
}

func TestValidateRequiresFieldName(t *testing.T) {
	layout := Layout{Version: CurrentVersion, Components: []Component{
		{ID: "name", Type: "field", Rect: Rect{X: 0, Y: 0, W: 200, H: 32},
			Props: map[string]any{"label": "Name"}},
	}}
	if issues := Validate(layout, NewDefaultRegistry()); !hasIssue(issues, "missing_property") {
		t.Fatalf("issues = %+v, want missing_property", issues)
	}
	layout.Components[0].Props["field"] = "name"
	if issues := Validate(layout, NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(field) = %+v, want none", issues)
	}
}

func TestResolveCarriesActions(t *testing.T) {
	l := actionLayout()
	model, issues := Resolve(l, NewDefaultRegistry(), ResolveOptions{})
	if len(issues) != 0 {
		t.Fatalf("Resolve issues = %+v", issues)
	}
	if model.Actions["edit"].Type != ActionNavigate {
		t.Fatalf("model actions = %+v, want edit navigate", model.Actions)
	}
	if model.Nodes[0].ActionID != "edit" {
		t.Fatalf("node actions = %+v, want edit", model.Nodes)
	}
	model.Actions["edit"] = Action{Type: ActionOpenURL, URL: "https://example.com"}
	if l.Actions["edit"].Type != ActionNavigate {
		t.Fatalf("render model aliases source actions map")
	}
}
