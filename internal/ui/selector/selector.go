package selector

import (
	"fmt"
	"ssh-mgr/internal/ui"
	"time"

	"context"
	"ssh-mgr/internal/config_man"
	"ssh-mgr/internal/ping"

	"github.com/AlecAivazis/survey/v2"
)

type ServerSelector interface {
	Select([]config_man.Server) (config_man.Server, error)
}

type SurveySelector struct {
	Timeout time.Duration
}

func (s SurveySelector) Select(ss []config_man.Server) (config_man.Server, error) {
	if len(ss) == 0 {
		return config_man.Server{}, fmt.Errorf("no servers to choose from")
	}

	// check hosts before menu
	ctx := context.Background()
	timeout := s.Timeout
	if timeout == 0 {
		timeout = 1200 * time.Millisecond
	}
	results := ping.CheckMany(ctx, ss, timeout, 16)

	// creating menu
	opts := make([]string, len(ss))
	for i, srv := range ss {
		r := results[i]
		lat := ""
		if r.Up {
			lat = fmt.Sprintf(" ~%s", r.Latency.Truncate(time.Millisecond))
		}
		opts[i] = fmt.Sprintf("%s  %s  (%s@%s:%d) [%s]%s",
			ui.StatusDot(r.Up),
			srv.Name, srv.User, srv.Host, srv.Port, srv.Method, lat,
		)
	}

	var picked string
	err := survey.AskOne(&survey.Select{
		Message: "Select a server:",
		Options: opts,
	}, &picked)
	if err != nil {
		return config_man.Server{}, err
	}

	// finding user selected choice
	var idx int
	for i, o := range opts {
		if o == picked {
			idx = i
			break
		}
	}
	return ss[idx], nil
}
