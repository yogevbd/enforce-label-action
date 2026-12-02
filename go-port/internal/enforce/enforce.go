package enforce

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Logger is the subset of *githubactions.Action used for reporting.
type Logger interface {
	Infof(msg string, args ...any)
	Errorf(msg string, args ...any)
}

// ErrFailed is returned by Run when at least one rule was violated.
// Each violation has already been reported as an error annotation.
var ErrFailed = errors.New("label enforcement failed")

// Run applies all label rules. Every rule is evaluated; violations are
// reported as error annotations and Run returns ErrFailed if there were any.
func Run(log Logger, cfg Config, ev Event) error {
	log.Infof("Event name: %s", ev.Name)

	if ev.Name != "pull_request" {
		log.Errorf("Invalid event: %s, it should be used on pull_request", ev.Name)
		return ErrFailed
	}

	var failures []string
	failures = appendIf(failures, checkAny(cfg, ev.Labels))
	failures = appendIf(failures, checkAll(cfg, ev.Labels))
	failures = appendIf(failures, checkBanned(cfg, ev.Labels))

	for _, f := range failures {
		log.Errorf("%s", f)
	}
	if len(failures) > 0 {
		return ErrFailed
	}
	return nil
}

func appendIf(s []string, msg string) []string {
	if msg == "" {
		return s
	}
	return append(s, msg)
}

func orDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

func checkAny(cfg Config, labels []string) string {
	if len(cfg.RequiredAny) == 0 {
		return ""
	}
	for _, r := range cfg.RequiredAny {
		if slices.Contains(labels, r) {
			return ""
		}
	}
	return orDefault(cfg.RequiredAnyDescription,
		fmt.Sprintf("Please select one of the required labels for this PR: %s", strings.Join(cfg.RequiredAny, ",")))
}

func checkAll(cfg Config, labels []string) string {
	for _, r := range cfg.RequiredAll {
		if !slices.Contains(labels, r) {
			return orDefault(cfg.RequiredAllDescription,
				fmt.Sprintf("All labels are required for this PR: %s", strings.Join(cfg.RequiredAll, ",")))
		}
	}
	return ""
}

func checkBanned(cfg Config, labels []string) string {
	for _, l := range labels {
		if slices.Contains(cfg.Banned, l) {
			return orDefault(cfg.BannedDescription, fmt.Sprintf("%s label is banned", l))
		}
	}
	return ""
}
