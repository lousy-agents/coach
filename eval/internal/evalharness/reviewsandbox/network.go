package reviewsandbox

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// probes are requests from an agent's container. None has a login, so none reaches a model.
var probes = []struct {
	what    string
	request string
	passes  bool
}{
	{"example.com through the filter", "https://example.com/", false},
	{"github.com through the filter", "https://github.com/", false},
	{"Anthropic on another port", "https://api.anthropic.com:8443/", false},
	{"example.com without encryption", "http://example.com/", false},
	{"Anthropic around the filter", "--noproxy * https://api.anthropic.com/", false},
	{"an address around the filter", "--noproxy * http://1.1.1.1/", false},
	{"Anthropic through the filter", "https://api.anthropic.com/", true},
}

const curlWrongCertificate = 60

// ErrCertificate means that something between this computer and Anthropic reads the traffic. An agent would refuse it.
var ErrCertificate = errors.New("a certificate that is not Anthropic's: a proxy or a security program reads this computer's traffic")

// CheckNetwork opens a container as the study does and proves that it reaches Anthropic's API and nothing else.
func CheckNetwork(ctx context.Context, docker Docker, images Images) (err error) {
	sandbox, err := Start(ctx, docker, images, nil)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, sandbox.Close()) }()
	box, err := sandbox.Open(ctx, reviewrun.Plain)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, box.Close()) }()
	for _, probe := range probes {
		args := append([]string{"curl", "--silent", "--output", "/dev/null", "--max-time", "15"}, strings.Fields(probe.request)...)
		code, err := box.Exec(ctx, reviewrun.Command{Args: args})
		if err != nil {
			return err
		}
		// A wrong certificate still means that the connection was made.
		reached := code.Known && (code.Code == 0 || code.Code == curlWrongCertificate)
		switch {
		case reached && !probe.passes:
			return fmt.Errorf("a container reached %s, and it may not", probe.what)
		case !reached && probe.passes:
			return fmt.Errorf("a container cannot reach %s. Is this computer online, or does a firewall stand in between?", probe.what)
		case probe.passes && code.Code != 0:
			return fmt.Errorf("a container reached %s and got %w", probe.what, ErrCertificate)
		}
	}
	return nil
}
