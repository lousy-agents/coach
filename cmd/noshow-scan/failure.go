package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	exitFailed  = 1
	exitRefused = 2
)

// failure is why the command prints no report.
type failure struct {
	exitCode        int
	cause, nextStep string
}

// writeTo escapes the cause, which may quote the request or the repository.
func (f *failure) writeTo(stderr io.Writer) {
	fmt.Fprintf(stderr, "noshow-scan: %s\nnext step: %s\n", printable(f.cause), f.nextStep)
}

func refused(cause string) *failure {
	return &failure{exitRefused, cause, "send one request that matches cmd/noshow-scan/schemas/1/request.schema.json on stdin"}
}

func refusedArgument(argument string) *failure {
	return &failure{exitRefused, "the argument " + strconv.Quote(argument) + " is not accepted", "run noshow-scan with no argument and send the request on stdin"}
}

func refusedIgnoredRoot() *failure {
	return &failure{exitRefused, "ignored holds \"./\": git ignores the whole root, so there is nothing to scan",
		"scan a folder that git does not ignore, or send disable_ignore true and no ignored list"}
}

func cannotScan(root string, err error) *failure {
	return &failure{exitFailed, "the root " + strconv.Quote(root) + " could not be scanned: " + err.Error(),
		"check that root is a folder that this user may list, then run again"}
}

func pastDeadline() *failure {
	return &failure{exitFailed, "the deadline passed before the scan was done", "send a later deadline, or lower the limits"}
}

func cannotWrite(err error) *failure {
	return &failure{exitFailed, "the report could not be written: " + err.Error(), "check what reads stdout, then run again"}
}

// printable replaces every character that a terminal or a log could act on with its Go escape.
func printable(text string) string {
	var escaped strings.Builder
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&escaped, `\x%02x`, text[0])
		case unicode.IsPrint(r):
			escaped.WriteRune(r)
		default:
			escaped.WriteString(strings.Trim(strconv.QuoteRuneToASCII(r), "'"))
		}
		text = text[size:]
	}
	return escaped.String()
}
