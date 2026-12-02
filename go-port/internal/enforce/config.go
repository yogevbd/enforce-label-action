// Package enforce implements the label rules of the enforce-label action.
package enforce

import "strings"

// Getter is the subset of *githubactions.Action needed to read inputs.
type Getter interface {
	GetInput(name string) string
}

// Config holds every action input, parsed once.
type Config struct {
	RequiredAny            []string
	RequiredAnyDescription string
	RequiredAll            []string
	RequiredAllDescription string
	Banned                 []string
	BannedDescription      string
}

// NewConfig reads the action inputs.
func NewConfig(g Getter) Config {
	return Config{
		RequiredAny:            list(g.GetInput("REQUIRED_LABELS_ANY")),
		RequiredAnyDescription: g.GetInput("REQUIRED_LABELS_ANY_DESCRIPTION"),
		RequiredAll:            list(g.GetInput("REQUIRED_LABELS_ALL")),
		RequiredAllDescription: g.GetInput("REQUIRED_LABELS_ALL_DESCRIPTION"),
		Banned:                 list(g.GetInput("BANNED_LABELS")),
		BannedDescription:      g.GetInput("BANNED_LABELS_DESCRIPTION"),
	}
}

// list splits a comma separated input. Entries are deliberately NOT trimmed,
// matching the behaviour of the JavaScript action.
func list(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}
