package conformance

import (
	"encoding/json"
	"os"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// specAssumptions are what every report lists under inputs.harness_assumptions. Like walkedTreeReport, it runs while
// Ginkgo builds its tree.
func specAssumptions() []doctor.HarnessAssumption {
	body, err := os.ReadFile("../spec/assumptions.json")
	if err != nil {
		panic(err)
	}
	var file struct{ Assumptions []doctor.HarnessAssumption }
	if err := json.Unmarshal(body, &file); err != nil {
		panic(err)
	}
	return file.Assumptions
}

func indentedAssumptions() string {
	body, err := json.MarshalIndent(specAssumptions(), "    ", "  ")
	if err != nil {
		panic(err)
	}
	return string(body)
}
