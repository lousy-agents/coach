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
	return judge("model-trial-decision", args, stdout, stderr, func(plan Plan, measured Measurements) (any, error) { return Decide(plan, measured.Sessions) })
}

// AnalyseCommand is `coach-eval model-analysis`.
func AnalyseCommand(args []string, stdout, stderr io.Writer) int {
	return judge("model-analysis", args, stdout, stderr, func(plan Plan, measured Measurements) (any, error) {
		made, err := Analyse(plan, measured.Sessions)
		made.SessionsLeftOut = measured.LeftOut
		return made, err
	})
}

func judge(name string, args []string, stdout, stderr io.Writer, by func(Plan, Measurements) (any, error)) int {
	flags := flag.NewFlagSet("coach-eval "+name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	planFile := flags.String("plan", "", "the study's protocol")
	out := flags.String("out", "", "the file for the result")
	measured := Measurements{LeftOut: []LeftOut{}}
	flags.Func("sessions", "a file of model-measure; give it once for each file", func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var more Measurements
		err = json.Unmarshal(data, &more)
		measured.Sessions, measured.LeftOut = append(measured.Sessions, more.Sessions...), append(measured.LeftOut, more.LeftOut...)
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
	result, err := by(plan, measured)
	if err != nil {
		fmt.Fprintf(stderr, "coach-eval %s: %v\n", name, err)
		return CommandFailed
	}
	return save(*out, result, name, stdout, stderr)
}
