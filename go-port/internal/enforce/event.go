package enforce

import (
	"encoding/json"
	"fmt"
	"os"
)

// Event is the part of the GitHub event payload this action cares about.
type Event struct {
	Name   string
	Labels []string
}

type payload struct {
	PullRequest struct {
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	} `json:"pull_request"`
}

// LoadEvent builds an Event from the event name and the payload file at path.
// The file is only read for pull_request events.
func LoadEvent(name, path string) (Event, error) {
	ev := Event{Name: name}
	if name != "pull_request" {
		return ev, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ev, fmt.Errorf("reading event payload: %w", err)
	}
	var p payload
	if err := json.Unmarshal(data, &p); err != nil {
		return ev, fmt.Errorf("parsing event payload: %w", err)
	}
	for _, l := range p.PullRequest.Labels {
		ev.Labels = append(ev.Labels, l.Name)
	}
	return ev, nil
}
