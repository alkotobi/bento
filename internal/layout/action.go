package layout

import (
	"net/url"
	"sort"
	"strings"
)

// ActionType classifies a layout action a host executes when a button is
// activated (ADR-019).
type ActionType string

const (
	// ActionNavigate switches to a saved layout, carrying the current record.
	ActionNavigate ActionType = "navigate"
	// ActionRecordCreate inserts a record from the layout's field inputs.
	ActionRecordCreate ActionType = "record.create"
	// ActionRecordUpdate updates the current record from the field inputs.
	ActionRecordUpdate ActionType = "record.update"
	// ActionRecordDelete deletes the current record.
	ActionRecordDelete ActionType = "record.delete"
	// ActionFormSave creates or updates the current record from the layout's
	// field inputs, choosing insert when no record id is in context.
	ActionFormSave ActionType = "form.save"
	// ActionFormCancel discards unsaved field edits by reverting to the loaded
	// baseline record.
	ActionFormCancel ActionType = "form.cancel"
	// ActionScriptRun runs an inline script through the scripting service.
	ActionScriptRun ActionType = "script.run"
	// ActionOpenURL opens an absolute http(s) URL in the host.
	ActionOpenURL ActionType = "openUrl"
)

// Action is one entry in a layout's action registry. Type selects the behaviour;
// the remaining fields carry that type's parameters. Actions are data, never
// handlers, so layouts stay structured JSON (ADR-019).
type Action struct {
	// Type selects the action behaviour.
	Type ActionType `json:"type"`
	// Layout is the target saved layout id for a navigate action.
	Layout string `json:"layout,omitempty"`
	// Table is the target table for record actions.
	Table string `json:"table,omitempty"`
	// KeyField is the single key column used to identify the current record for
	// record.update/delete; empty means "id".
	KeyField string `json:"keyField,omitempty"`
	// Script is the inline script source for script.run.
	Script string `json:"script,omitempty"`
	// URL is the absolute http(s) target for openUrl.
	URL string `json:"url,omitempty"`
}

// validateActions checks the action registry and returns problems sorted by path.
// It reports empty ids and each action's own validation issues.
func validateActions(path string, actions map[string]Action) []Issue {
	if len(actions) == 0 {
		return nil
	}
	ids := make([]string, 0, len(actions))
	for id := range actions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var issues []Issue
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			issues = append(issues, issue(path+"[]", "empty_action_id", "action id is required"))
			continue
		}
		issues = append(issues, actions[id].validate(path+"."+id)...)
	}
	return issues
}

// validate reports whether a has the parameters its type requires.
func (a Action) validate(path string) []Issue {
	switch a.Type {
	case ActionNavigate:
		if strings.TrimSpace(a.Layout) == "" {
			return []Issue{issue(path+".layout", "invalid_action", "navigate action requires a layout id")}
		}
	case ActionRecordCreate, ActionRecordUpdate, ActionRecordDelete, ActionFormSave:
		if strings.TrimSpace(a.Table) == "" {
			return []Issue{issue(path+".table", "invalid_action", string(a.Type)+" action requires a table")}
		}
	case ActionFormCancel:
		return nil
	case ActionScriptRun:
		if strings.TrimSpace(a.Script) == "" {
			return []Issue{issue(path+".script", "invalid_action", "script.run action requires source")}
		}
	case ActionOpenURL:
		if strings.TrimSpace(a.URL) == "" {
			return []Issue{issue(path+".url", "invalid_action", "openUrl action requires a url")}
		}
		if !isAbsoluteHTTPURL(a.URL) {
			return []Issue{issue(path+".url", "invalid_action", "openUrl requires an absolute http or https url")}
		}
	case "":
		return []Issue{issue(path+".type", "invalid_action", "action type is required")}
	default:
		return []Issue{issue(path+".type", "unknown_action_type", "unknown action type: "+string(a.Type))}
	}
	return nil
}

// isAbsoluteHTTPURL reports whether raw parses to an absolute http(s) URL.
func isAbsoluteHTTPURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

// copyActions returns a shallow copy of the action registry so a render model
// does not alias the source layout's map.
func copyActions(actions map[string]Action) map[string]Action {
	if len(actions) == 0 {
		return nil
	}
	out := make(map[string]Action, len(actions))
	for id, action := range actions {
		out[id] = action
	}
	return out
}
