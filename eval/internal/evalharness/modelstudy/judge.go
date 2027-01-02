package modelstudy

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

// DecideCommand is `coach-eval model-trial-decision`.
func DecideCommand(args []string, stdout, stderr io.Writer) int {
	return judge("model-trial-decision", args, stdout, stderr, func(plan Plan, sessions []Session) (any, error) { return Decide(plan, sessions) })
}

// AnalyseCommand is `coach-eval model-analysis`.
func AnalyseCommand(args []string, stdout, stderr io.Writer) int {
	return judge("model-analysis", args, stdout, stderr, func(plan Plan, sessions []Session) (any, error) { return Analyse(plan, sessions) })
}

func judge(name string, args []string, stdout, stderr io.Writer, by func(Plan, []Session) (any, error)) int {
	flags := flag.NewFlagSet("coach-eval "+name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	planFile := flags.String("plan", "", "the study's protocol")
	out := flags.String("out", "", "the file for the result")
	var sessions []Session
	flags.Func("sessions", "a file of model-measure; give it once for each file", func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var more []Session
		err = json.Unmarshal(data, &more)
		sessions = append(sessions, more...)
		return err
	})
	if flags.Parse(args) != nil {
		return CommandInput
	}
	plan, err := ReadPlan(*planFile)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval %s: %v\n", name, err)
		return CommandInput
	}
	result, err := by(plan, sessions)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval %s: %v\n", name, err)
		return CommandFailed
	}
	return save(*out, result, name, stdout, stderr)
}
