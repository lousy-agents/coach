package reviewhost

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

// CheckCommand is `coach-eval review-host-check`: 0 when the study can start, and 2 when it cannot.
func CheckCommand(args []string, stdout, stderr io.Writer) int {
	return onHost(args, "", stdout, stderr, func(ctx context.Context, host *Host, _ bool) int {
		release, err := host.Home.Lock()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%v. The check would slow it down\n", err)
			return 2
		}
		defer release()
		if _, ok := host.Check(ctx); !ok {
			return 2
		}
		return 0
	})
}

// StartCommand is `coach-eval review-start [--fresh]`: 0 when the study is done, 1 when it stopped before its end, and
// 2 when a check failed and nothing started.
func StartCommand(args []string, stdout, stderr io.Writer) int {
	return onHost(args, "--fresh", stdout, stderr, func(ctx context.Context, host *Host, fresh bool) int {
		return host.Start(ctx, fresh)
	})
}

// PinsCommand is `coach-eval review-pins`: it prints the values that the protocol has to state.
func PinsCommand(args []string, stdout, stderr io.Writer) int {
	checkout, err := checkoutRoot(args, "")
	if err == nil {
		err = PrintPins(context.Background(), checkout, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

// ImageCommand is `coach-eval review-image`: it prints the agents' image by its content, for the grading. It builds the
// image when this computer does not have it, so that the grading can be repeated without running the study.
func ImageCommand(args []string, stdout, stderr io.Writer) int {
	checkout, err := checkoutRoot(args, "")
	var s *study
	if err == nil {
		s, err = openStudy(checkout)
	}
	if err == nil {
		s.log = stderr
		err = s.findOrBuild(context.Background())
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	_, _ = fmt.Fprintf(stdout, "sha256:%s\n", s.images.Agent.ID)
	return 0
}

// checkoutRoot refuses unknown arguments, and finds the checkout from any directory in it.
func checkoutRoot(args []string, flag string) (string, error) {
	for _, arg := range args {
		if flag == "" || arg != flag {
			return "", fmt.Errorf("unknown argument %q%s", arg, map[bool]string{true: ". The only one is " + flag}[flag != ""])
		}
	}
	here, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := gitOutput(context.Background(), here, "rev-parse", "--show-toplevel")
	return strings.TrimSpace(root), err
}

func onHost(args []string, flag string, stdout, stderr io.Writer, run func(ctx context.Context, host *Host, set bool) int) int {
	checkout, err := checkoutRoot(args, flag)
	var host *Host
	if err == nil {
		host, err = NewHost(checkout, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\nNothing was started.\n", err)
		return 2
	}
	// Closing the terminal does not end the study. Ctrl-C does, and the next start goes on from there.
	signal.Ignore(syscall.SIGHUP, syscall.SIGPIPE)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, host, len(args) > 0)
}
