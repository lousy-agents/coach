// Command noshow-scan runs noshow over one repository for a program that is not written in Go. It reads one request
// as a JSON object on stdin and prints {"schema_version","report"} on stdout, with noshow's report unchanged. When it
// cannot scan, it prints no report: it exits 2 for a request it refuses and 1 for a scan it cannot make, and names a
// cause and a next step on stderr. README.md states the contract.
package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Without this a closed stdout ends the process by signal, with no cause on stderr.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// response is what a scan prints, as schemas/1/response.schema.json describes it.
type response struct {
	SchemaVersion string `json:"schema_version"`
	Report        any    `json:"report"`
}

func run(arguments []string, stdin io.Reader, stdout, stderr io.Writer) int {
	body, failed := answerTo(context.Background(), arguments, stdin)
	if failed == nil {
		if _, err := stdout.Write(body); err != nil {
			failed = cannotWrite(err)
		}
	}
	if failed != nil {
		failed.writeTo(stderr)
		return failed.exitCode
	}
	return 0
}

func answerTo(ctx context.Context, arguments []string, stdin io.Reader) ([]byte, *failure) {
	if len(arguments) > 0 {
		return nil, refusedArgument(arguments[0])
	}
	asked, failed := readRequest(stdin)
	if failed != nil {
		return nil, failed
	}
	ctx, cancel := context.WithDeadline(ctx, asked.deadline)
	defer cancel()
	report, failed := scan(ctx, asked, openOnDisk)
	if failed != nil {
		return nil, failed
	}
	return encode(ctx, report)
}

// encode gives no answer once ctx has ended, which it may do while a large report is written out.
func encode(ctx context.Context, report any) ([]byte, *failure) {
	body, err := json.Marshal(response{SchemaVersion: schemaVersion, Report: report})
	switch {
	case err != nil:
		return nil, cannotWrite(err)
	case ctx.Err() != nil:
		return nil, pastDeadline()
	}
	return append(body, '\n'), nil
}
