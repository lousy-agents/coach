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
	checkout, err := noArguments(args, "")
	if err == nil {
		err = PrintPins(context.Background(), checkout, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

func noArguments(args []string, flag string) (checkout string, err error) {
	for _, arg := range args {
		if flag == "" || arg != flag {
			return "", fmt.Errorf("unknown argument %q%s", arg, map[bool]string{true: ". The only one is " + flag}[flag != ""])
		}
	}
	return os.Getwd()
}

func onHost(args []string, flag string, stdout, stderr io.Writer, run func(ctx context.Context, host *Host, set bool) int) int {
	checkout, err := noArguments(args, flag)
	if err == nil {
		// The checkout's own path may come from inside it, and everything else is found from its root.
		var root string
		if root, err = gitOutput(context.Background(), checkout, "rev-parse", "--show-toplevel"); err == nil {
			checkout = strings.TrimSpace(root)
		}
	}
	var host *Host
	if err == nil {
		host, err = NewHost(checkout, stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\nNothing was started.\n", err)
		return 2
	}
	// Closing the terminal does not end the study. Ctrl-C does, and the next start goes on from there.
	signal.Ignore(syscall.SIGHUP)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, host, len(args) > 0)
}
