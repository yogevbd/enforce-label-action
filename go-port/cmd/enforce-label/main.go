// Command enforce-label is the entrypoint of the enforce-label GitHub Action.
package main

import (
	"errors"
	"os"

	"github.com/sethvargo/go-githubactions"

	"github.com/pieterocp/enforce-label-action/internal/enforce"
)

func main() {
	os.Exit(run(githubactions.New()))
}

func run(action *githubactions.Action) int {
	cfg := enforce.NewConfig(action)

	ev, err := enforce.LoadEvent(action.Getenv("GITHUB_EVENT_NAME"), action.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		action.Errorf("%v", err)
		return 1
	}
	if err := enforce.Run(action, cfg, ev); err != nil {
		if !errors.Is(err, enforce.ErrFailed) {
			action.Errorf("%v", err)
		}
		return 1
	}
	return 0
}
