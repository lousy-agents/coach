package reviewsandbox

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

const (
	anthropicHost = "api.anthropic.com:443"
	// label marks everything this package creates, so that leftovers of a crash can be found and removed.
	label = "coach-review-study"

	processorsPerAgent = 2
	memoryPerAgentMiB  = 3072
)

// Sandbox opens Docker containers. Each has a network of its own whose only other member is the gateway: the filter
// that lets through nothing but Anthropic's API, or the stand-in for the model.
type Sandbox struct {
	docker  Docker
	images  Images
	name    string
	gateway string
	standIn bool
	count   atomic.Int64
}

// StandIn asks for the scripted stand-in in place of the model. PlanUsed is how full it says the plan's window is.
type StandIn struct{ PlanUsed string }

// Start starts the gateway. A run with a stand-in has no filter, so its agents cannot reach Anthropic at all.
func Start(ctx context.Context, docker Docker, images Images, standIn *StandIn) (*Sandbox, error) {
	s := &Sandbox{docker: docker, images: images, name: fmt.Sprintf("coach-review-%d", time.Now().UnixNano()), standIn: standIn != nil}
	s.gateway = s.name + "-gateway"
	args := []string{"run", "--detach", "--name", s.gateway, "--label", label, "--cap-drop", "ALL", "--security-opt", "no-new-privileges"}
	program := "/opt/study/egress-filter.mjs"
	if standIn != nil {
		program = "/opt/study/stand-in-model.mjs"
		args = append(args, "--network", "none", "--env", "STANDIN_PLAN_USED="+standIn.PlanUsed)
	} else {
		args = append(args, "--env", "ALLOWED_HOSTS="+anthropicHost)
	}
	if _, err := docker.output(ctx, append(args, images.Coach.Tag, "node", program)...); err != nil {
		return nil, err
	}
	for range 50 {
		if logs, err := docker.output(ctx, "logs", s.gateway); err == nil && strings.Contains(logs, "ready") {
			return s, nil
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), s.Close())
		case <-time.After(200 * time.Millisecond):
		}
	}
	return nil, errors.Join(errors.New("the network gateway did not start"), s.Close())
}

// Open starts one container on a network of its own.
func (s *Sandbox) Open(ctx context.Context, kind reviewrun.Kind) (reviewrun.Box, error) {
	name := fmt.Sprintf("%s-%d", s.name, s.count.Add(1))
	b := &box{docker: s.docker, name: name, gateway: s.gateway}
	if _, err := s.docker.output(ctx, "network", "create", "--internal", "--label", label,
		"--opt", "com.docker.network.bridge.gateway_mode_ipv4=isolated", name); err != nil {
		return nil, err
	}
	if s.standIn {
		// A container that starts without a network cannot be given one, so the stand-in is attached by its first box.
		_, _ = s.docker.output(ctx, "network", "disconnect", "none", s.gateway)
	}
	if _, err := s.docker.output(ctx, "network", "connect", "--alias", "gateway", name, s.gateway); err != nil {
		return nil, errors.Join(err, b.Close())
	}
	image := s.images.Coach.Tag
	if kind == reviewrun.Plain {
		image = s.images.Agent.Tag
	}
	args := []string{
		"run", "--detach", "--name", name, "--label", label, "--network", name, "--init",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--pids-limit", "2048",
		"--cpus", fmt.Sprint(processorsPerAgent), "--memory", fmt.Sprintf("%dm", memoryPerAgentMiB),
	}
	if s.standIn {
		args = append(args, "--env", "ANTHROPIC_BASE_URL=http://gateway:8080")
	} else {
		args = append(args, "--env", "HTTPS_PROXY=http://gateway:3128", "--env", "HTTP_PROXY=http://gateway:3128")
	}
	if _, err := s.docker.output(ctx, append(args, image, "sleep", "infinity")...); err != nil {
		return nil, errors.Join(err, b.Close())
	}
	return b, nil
}

// Close removes the gateway.
func (s *Sandbox) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err := s.docker.output(ctx, "rm", "--force", "--volumes", s.gateway)
	return err
}

// Sweep removes the containers and networks that an interrupted run left behind.
func (d Docker) Sweep(ctx context.Context) error {
	containers, err := d.output(ctx, "ps", "--all", "--quiet", "--filter", "label="+label)
	if err != nil {
		return err
	}
	for _, id := range strings.Fields(containers) {
		if _, err := d.output(ctx, "rm", "--force", "--volumes", id); err != nil {
			return err
		}
	}
	_, err = d.output(ctx, "network", "prune", "--force", "--filter", "label="+label)
	return err
}
