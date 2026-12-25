package doctor_test

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/gomega"
)

// machineSpec is one machine-independence spec (plan §11.2). Calling it builds the spec's checkouts with real git;
// the function it returns checks them through a checker, so the same check runs against the library and against a
// stub, and a failure while building is never mistaken for the stub failing the check.
type machineSpec func() func(checker)

// checkedReport is the part of a report's JSON the specs read beyond comparing whole reports.
type checkedReport struct {
	Complete bool             `json:"complete"`
	Notices  []checkedNotice  `json:"notices"`
	Findings []checkedFinding `json:"findings"`
	Facts    struct {
		AgentFiles []string `json:"agent_files"`
		Files      []string `json:"files"`
		Edges      []struct {
			From   string `json:"from"`
			Target struct {
				Text string `json:"text"`
			} `json:"target"`
			To     string `json:"to"`
			Status string `json:"status"`
		} `json:"edges"`
	} `json:"facts"`
}

type checkedNotice struct {
	Code       string `json:"code"`
	Path       string `json:"path"`
	Incomplete bool   `json:"incomplete"`
}

// checkedFinding is what a finding says of where it is and what it is about.
type checkedFinding struct {
	RuleID string `json:"rule_id"`
	Path   string `json:"path"`
	Range  struct {
		StartLine int `json:"start_line"`
	} `json:"range"`
	Subject struct {
		Text string `json:"text"`
	} `json:"subject"`
}

func reportOf(body string) checkedReport {
	var report checkedReport
	Expect(json.Unmarshal([]byte(body), &report)).To(Succeed())
	return report
}

// edgeTo is the status and resolved path of the edge whose target text is target.
func (r checkedReport) edgeTo(target string) [2]string {
	for _, edge := range r.Facts.Edges {
		if edge.Target.Text == target {
			return [2]string{edge.Status, edge.To}
		}
	}
	return [2]string{"no edge", ""}
}

// brokenReferences is where each broken reference is, in report order.
func (r checkedReport) brokenReferences() []placedReference {
	placed := []placedReference{}
	for _, finding := range r.Findings {
		if finding.RuleID == brokenReference {
			placed = append(placed, placedReference{path: finding.Path, line: finding.Range.StartLine, target: finding.Subject.Text})
		}
	}
	return placed
}

func (r checkedReport) noticeAt(code, path string) bool {
	for _, notice := range r.Notices {
		if notice.Code == code && notice.Path == path {
			return true
		}
	}
	return false
}

// developersHome is a HOME a developer could have: global excludes that hide agent files, both through
// core.excludesFile and XDG_CONFIG_HOME's git/ignore, and Claude memory files of the user's own.
func developersHome() (home, config string) {
	home = emptyHome()
	config = filepath.Join(home, ".config")
	files := map[string]string{
		".gitconfig":              "[core]\n\texcludesFile = " + filepath.Join(home, "excludes") + "\n",
		"excludes":                "CLAUDE.md\nAGENTS.md\n",
		".config/git/ignore":      "*.md\n.claude/\n",
		"CLAUDE.md":               "@notes.md\n",
		"notes.md":                "Notes from the user's home\n",
		".claude/CLAUDE.md":       "@~/notes.md\n",
		"docs/guide.md":           "A home folder's own guide\n",
		".claude/agents/local.md": "---\nname: local\ndescription: The user's own agent\n---\n",
	}
	for name, content := range files {
		at := filepath.Join(home, filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(at), 0o755)).To(Succeed())
		Expect(os.WriteFile(at, []byte(content), 0o644)).To(Succeed())
	}
	return home, config
}
