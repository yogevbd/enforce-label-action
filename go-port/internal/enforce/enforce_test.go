package enforce

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethvargo/go-githubactions"
)

func newAction(inputs map[string]string) (*githubactions.Action, *bytes.Buffer) {
	var buf bytes.Buffer
	a := githubactions.New(
		githubactions.WithWriter(&buf),
		githubactions.WithGetenv(func(k string) string {
			if v, ok := strings.CutPrefix(k, "INPUT_"); ok {
				return inputs[v]
			}
			return ""
		}),
	)
	return a, &buf
}

func TestRun(t *testing.T) {
	prEvent := func(labels ...string) Event { return Event{Name: "pull_request", Labels: labels} }

	tests := []struct {
		name   string
		inputs map[string]string
		event  Event
		errors []string // exact expected annotations, in order
	}{
		{name: "no inputs passes", event: prEvent("foo")},
		{name: "any: present", inputs: map[string]string{"REQUIRED_LABELS_ANY": "bug,feature"}, event: prEvent("feature")},
		{
			name:   "any: custom message",
			inputs: map[string]string{"REQUIRED_LABELS_ANY": "bug,feature", "REQUIRED_LABELS_ANY_DESCRIPTION": "Custom any"},
			event:  prEvent("help"),
			errors: []string{"Custom any"},
		},
		{
			name:   "any: default message",
			inputs: map[string]string{"REQUIRED_LABELS_ANY": "bug,feature"},
			event:  prEvent("help"),
			errors: []string{"Please select one of the required labels for this PR: bug,feature"},
		},
		{name: "any: no labels fails", inputs: map[string]string{"REQUIRED_LABELS_ANY": "bug"}, event: prEvent(),
			errors: []string{"Please select one of the required labels for this PR: bug"}},
		{name: "all: present", inputs: map[string]string{"REQUIRED_LABELS_ALL": "bug,feature"}, event: prEvent("bug", "feature", "x")},
		{
			name:   "all: custom message",
			inputs: map[string]string{"REQUIRED_LABELS_ALL": "bug,feature", "REQUIRED_LABELS_ALL_DESCRIPTION": "Custom all"},
			event:  prEvent("bug"),
			errors: []string{"Custom all"},
		},
		{
			name:   "all: default message",
			inputs: map[string]string{"REQUIRED_LABELS_ALL": "bug,feature"},
			event:  prEvent("bug"),
			errors: []string{"All labels are required for this PR: bug,feature"},
		},
		{name: "banned: absent", inputs: map[string]string{"BANNED_LABELS": "wip"}, event: prEvent("bug")},
		{
			name:   "banned: custom message",
			inputs: map[string]string{"BANNED_LABELS": "wip,dnm", "BANNED_LABELS_DESCRIPTION": "Custom banned"},
			event:  prEvent("dnm"),
			errors: []string{"Custom banned"},
		},
		{
			name:   "banned: default message",
			inputs: map[string]string{"BANNED_LABELS": "wip,dnm"},
			event:  prEvent("bug", "wip"),
			errors: []string{"wip label is banned"},
		},
		{
			name:   "no trimming of list entries",
			inputs: map[string]string{"REQUIRED_LABELS_ANY": "bug, feature"},
			event:  prEvent("feature"),
			errors: []string{"Please select one of the required labels for this PR: bug, feature"},
		},
		{
			name:   "all three failures reported in order",
			inputs: map[string]string{"REQUIRED_LABELS_ANY": "a", "REQUIRED_LABELS_ALL": "b", "BANNED_LABELS": "c"},
			event:  prEvent("c"),
			errors: []string{
				"Please select one of the required labels for this PR: a",
				"All labels are required for this PR: b",
				"c label is banned",
			},
		},
		{
			name:   "wrong event",
			event:  Event{Name: "push"},
			errors: []string{"Invalid event: push, it should be used on pull_request"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, buf := newAction(tc.inputs)
			err := Run(a, NewConfig(a), tc.event)

			var got []string
			for _, line := range strings.Split(buf.String(), "\n") {
				// go-githubactions writes \r\n on Windows.
				line = strings.TrimRight(line, "\r")
				if msg, ok := strings.CutPrefix(line, "::error::"); ok {
					got = append(got, msg)
				}
			}
			if strings.Join(got, "|") != strings.Join(tc.errors, "|") {
				t.Errorf("annotations = %q, want %q", got, tc.errors)
			}
			if wantFail := len(tc.errors) > 0; wantFail != errors.Is(err, ErrFailed) {
				t.Errorf("err = %v, want failure=%v", err, wantFail)
			}
			if !strings.Contains(buf.String(), "Event name: "+tc.event.Name) {
				t.Errorf("event name not logged: %q", buf.String())
			}
		})
	}
}

func TestLoadEvent(t *testing.T) {
	write := func(t *testing.T, body string) string {
		p := filepath.Join(t.TempDir(), "event.json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("labels", func(t *testing.T) {
		ev, err := LoadEvent("pull_request", write(t, `{"pull_request":{"labels":[{"name":"a"},{"name":"b"}]}}`))
		if err != nil || strings.Join(ev.Labels, ",") != "a,b" {
			t.Fatalf("got %v, %v", ev, err)
		}
	})
	t.Run("missing labels is empty", func(t *testing.T) {
		ev, err := LoadEvent("pull_request", write(t, `{}`))
		if err != nil || len(ev.Labels) != 0 {
			t.Fatalf("got %v, %v", ev, err)
		}
	})
	t.Run("non-PR event does not read file", func(t *testing.T) {
		if _, err := LoadEvent("push", "/does/not/exist"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("missing file", func(t *testing.T) {
		if _, err := LoadEvent("pull_request", "/does/not/exist"); err == nil {
			t.Fatal("want error")
		}
	})
	t.Run("bad json", func(t *testing.T) {
		if _, err := LoadEvent("pull_request", write(t, `{`)); err == nil {
			t.Fatal("want error")
		}
	})
}
