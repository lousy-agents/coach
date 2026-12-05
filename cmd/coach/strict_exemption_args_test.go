package main

import (
	"slices"
	"strings"
)

const strictFlag = "--fail-on-incomplete-coverage"

func isCodesignalStrictRun(args []string) bool {
	return slices.Contains(args, "codesignal") && slices.Contains(args, strictFlag)
}

func jsonRerunArgs(args []string) []string {
	rerun := make([]string, 0, len(args)+1)
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == strictFlag:
		case args[i] == "--format" && i+1 < len(args):
			i++
		case strings.HasPrefix(args[i], "--format="):
		default:
			rerun = append(rerun, args[i])
		}
	}
	return append(rerun, "--format=json")
}

func outputFormat(args []string) string {
	format := "text"
	for i, arg := range args {
		switch {
		case arg == "--format" && i+1 < len(args):
			format = args[i+1]
		case strings.HasPrefix(arg, "--format="):
			format = strings.TrimPrefix(arg, "--format=")
		}
	}
	return format
}
