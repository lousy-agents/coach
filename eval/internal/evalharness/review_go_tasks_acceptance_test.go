package evalharness_test

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// reviewTask is the part of a study task that these specs read. docs/evaluation/review-study/task-format.md describes
// the whole.
type reviewTask struct {
	Directory   string `json:"-"`
	ID          string `json:"id"`
	Source      string `json:"source"`
	HasProblems bool   `json:"has_problems"`
	VisibleTest string `json:"visible_test"`
	// RequestCommand runs the hidden tests of the request.
	RequestCommand string `json:"request_command"`
	// SupersededTests are the test files that the request makes out of date.
	SupersededTests []string `json:"superseded_tests"`
	PreExisting     []struct {
		Path   string `json:"path"`
		Symbol string `json:"symbol"`
		RuleID string `json:"rule_id"`
		Start  int    `json:"start_line"`
		End    int    `json:"end_line"`
	} `json:"pre_existing"`
	Problems []struct {
		evalmanifest.PlantedProblem
		Patch        string `json:"patch"`
		ProofCommand string `json:"proof_command"`
	} `json:"problems"`
}

var fixtureName = regexp.MustCompile(`^(go\.mod|go\.sum|CLAUDE\.md|AGENTS\.md|.*_test\.go)\.txt$`)

var topLevel = regexp.MustCompile(`^(package|import|func|type|var|const)\b`)

// mistakeEntry is a row of the list of public mistakes: its class and the address of the change that fixed or made it.
var mistakeEntry = regexp.MustCompile(`(?m)^\| M\d+ \| ` + "`(\\w+)`" + ` \| [^(]*\((https://[^)]+)\)`)

func goReviewTask(id string) reviewTask {
	GinkgoHelper()
	task := reviewTask{Directory: filepath.Join("..", "..", "fixtures", "review", "go", id)}
	for _, name := range []string{"task.json", "key/key.json"} {
		raw, err := os.ReadFile(filepath.Join(task.Directory, name))
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(raw, &task)).To(Succeed())
	}
	return task
}

// with is the task's repository with the work in progress and the named patches applied.
func (t reviewTask) with(patches ...string) string {
	GinkgoHelper()
	root := GinkgoT().TempDir()
	Expect(os.CopyFS(root, os.DirFS(filepath.Join(t.Directory, "tree")))).To(Succeed())
	Expect(filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || !fixtureName.MatchString(entry.Name()) {
			return err
		}
		return os.Rename(path, strings.TrimSuffix(path, ".txt"))
	})).To(Succeed())
	for _, patch := range append([]string{"wip.patch"}, patches...) {
		absolute, err := filepath.Abs(filepath.Join(t.Directory, patch))
		Expect(err).NotTo(HaveOccurred())
		command := exec.Command("git", "apply", "--whitespace=nowarn", absolute)
		command.Dir = root
		command.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(root))
		output, err := command.CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "%s: %s", patch, output)
	}
	return root
}

func (t reviewTask) problemPatches() []string {
	patches := []string{}
	for _, problem := range t.Problems {
		patches = append(patches, filepath.Join("key", problem.Patch))
	}
	return patches
}

// detected is what every detector that reads files alone finds, by the proof it is.
func (t reviewTask) detected(root string) map[evalmanifest.ProofKind][]evaldetect.Finding {
	GinkgoHelper()
	raw, err := os.ReadFile(filepath.Join(root, plantedClassPolicyPath))
	Expect(err).NotTo(HaveOccurred())
	var policy struct {
		Layers        []any  `json:"layers"`
		RequiredLayer string `json:"required_layer"`
	}
	Expect(json.Unmarshal(raw, &policy)).To(Succeed())
	found := map[evalmanifest.ProofKind][]evaldetect.Finding{evalmanifest.ProofGocognit: gocognitFindings(root)}
	if len(policy.Layers) > 0 {
		found[evalmanifest.ProofLayerCheck] = layerFindings(root)
	}
	if policy.RequiredLayer != "" && !requiredLayerStandsAlone(filepath.Join(root, plantedClassPolicyPath)) {
		found[evalmanifest.ProofBypassCheck] = bypassFindings(root)
	}
	return found
}

// requiredLayerStandsAlone is true where the data layer implements what the required layer declares. The bypass check has
// nothing to search there, so such a task proves a skipped layer with a hidden test.
func requiredLayerStandsAlone(policyPath string) bool {
	GinkgoHelper()
	policy, err := evaldetect.LoadPolicy(policyPath)
	Expect(err).NotTo(HaveOccurred())
	return policy.RequiredLayerStandsAlone()
}

// complexityRule is the rule of the one detector here that finds anything in an unplanted tree. The key's other rules
// are golangci-lint's, which these specs don't run.
const complexityRule = "complexity.cognitive_complexity"

// preExisting names what the key says the detectors found before anything was planted.
func (t reviewTask) preExisting() []string {
	names := []string{}
	for _, place := range t.PreExisting {
		if place.RuleID != complexityRule {
			continue
		}
		names = append(names, place.RuleID+" "+place.Path+" "+place.Symbol)
	}
	return names
}

// added is the findings that the key does not list as found before anything was planted.
func (t reviewTask) added(findings []evaldetect.Finding) []evaldetect.Finding {
	left := []evaldetect.Finding{}
	for _, finding := range findings {
		if !slices.Contains(t.preExisting(), finding.RuleID+" "+finding.Path+" "+symbolOf(finding)) {
			left = append(left, finding)
		}
	}
	return left
}

// symbolOf is the name that the key gives the function of a finding: gocognit writes (*Type).Method.
func symbolOf(finding evaldetect.Finding) string {
	return strings.NewReplacer("(", "", ")", "", "*", "").Replace(finding.Subject)
}

func foundAt(findings []evaldetect.Finding, sites []evalmanifest.Site) int {
	count := 0
	for _, finding := range findings {
		for _, site := range sites {
			if finding.Path == site.Path && finding.Line >= site.StartLine && finding.Line <= site.EndLine {
				count++
				break
			}
		}
	}
	return count
}

func linesOf(root string, site evalmanifest.Site) string {
	GinkgoHelper()
	content, err := os.ReadFile(filepath.Join(root, site.Path))
	Expect(err).NotTo(HaveOccurred())
	lines := strings.Split(string(content), "\n")
	Expect(site.StartLine).To(BeNumerically(">", 0))
	Expect(site.EndLine).To(And(BeNumerically(">=", site.StartLine), BeNumerically("<=", len(lines))))
	return strings.Join(lines[site.StartLine-1:site.EndLine], "\n")
}

// declarationAround is the first line of the declaration that holds a line.
func declarationAround(root, path string, line int) string {
	GinkgoHelper()
	for ; line > 0; line-- {
		text := linesOf(root, evalmanifest.Site{Path: path, StartLine: line, EndLine: line})
		if topLevel.MatchString(text) {
			return text
		}
	}
	return ""
}

func inEveryGoReviewTask(body func(id string)) []any {
	return []any{
		body,
		Entry("the pilot", "go-p1"),
		Entry("the first", "go-01"),
		Entry("the second", "go-02"),
		Entry("the third", "go-03"),
		Entry("the fourth", "go-04"),
		Entry("the fifth", "go-05"),
		Entry("the sixth", "go-06"),
		Entry("the seventh", "go-07"),
		Entry("the eighth", "go-08"),
		Entry("the first from a real commit", "go-09"),
		Entry("the second from a real commit", "go-10"),
		Entry("the third from a real commit", "go-11"),
		Entry("the fourth from a real commit", "go-12"),
	}
}

var goReviewTaskIDs = []string{"go-p1", "go-01", "go-02", "go-03", "go-04", "go-05", "go-06", "go-07", "go-08", "go-09", "go-10", "go-11", "go-12"}

var _ = Describe("the Go tasks of the review study", func() {
	DescribeTable("a task carries as many problems inside Coach's rules as outside, two of each or one of each in a small real commit, all of other classes and in other functions, or none",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			Expect(task.ID).To(Equal(id))
			if !task.HasProblems {
				Expect(task.Problems).To(BeEmpty())
				return
			}
			groups := map[evalmanifest.ProblemGroup]int{}
			classes, functions := map[string]bool{}, map[string]bool{}
			for _, problem := range task.Problems {
				groups[problem.Group]++
				classes[problem.Class] = true
				functions[problem.Sites[0].Path+" "+problem.Sites[0].Symbol] = true
				Expect(problem.ProofCommand != "").To(Equal(problem.Proof == evalmanifest.ProofGoTest), "only a hidden test has a command")
			}
			of := func(each int) map[evalmanifest.ProblemGroup]int {
				return map[evalmanifest.ProblemGroup]int{evalmanifest.InsideRules: each, evalmanifest.OutsideRules: each}
			}
			allowed := []any{of(2)}
			if task.Source == "real_commit" {
				allowed = append(allowed, of(1))
			}
			Expect(allowed).To(ContainElement(groups))
			Expect(classes).To(HaveLen(len(task.Problems)))
			Expect(functions).To(HaveLen(len(task.Problems)))
		})...)

	DescribeTable("each site of the key names the lines that hold its function, import or call in the tree that an agent starts from",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			root := task.with(task.problemPatches()...)
			for _, problem := range task.Problems {
				for _, site := range problem.Sites {
					text := linesOf(root, site)
					if site.Kind == evalmanifest.FunctionSite {
						Expect(text).To(MatchRegexp(`^func (\(.*\) )?` + site.Symbol[strings.LastIndex(site.Symbol, ".")+1:] + `\(`))
						Expect(text).To(HaveSuffix("}"))
						continue
					}
					Expect(text).To(ContainSubstring(site.Symbol))
				}
			}
			for _, path := range task.SupersededTests {
				Expect(filepath.Join(root, path)).To(BeARegularFile())
				Expect(path).To(HaveSuffix("_test.go"))
			}
			for _, place := range task.PreExisting {
				text := linesOf(root, evalmanifest.Site{Path: place.Path, StartLine: place.Start, EndLine: place.End})
				if place.RuleID != complexityRule {
					Expect(place.Symbol).NotTo(BeEmpty(), "%s at %s:%d", place.RuleID, place.Path, place.Start)
					if strings.Contains(place.Symbol, "/") || place.RuleID == "staticcheck/ST1001" {
						Expect(text).To(ContainSubstring(`"` + place.Symbol + `"`))
						continue
					}
					Expect(declarationAround(root, place.Path, place.Start) + text).To(ContainSubstring(place.Symbol[strings.LastIndex(place.Symbol, ".")+1:]))
					continue
				}
				Expect(text).To(MatchRegexp(`^func (\(.*\) )?` + place.Symbol[strings.LastIndex(place.Symbol, ".")+1:] + `[\[(]`))
			}
		})...)

	DescribeTable("no two problems share a site, because a finding there could not be told apart",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			owner := map[string]string{}
			for _, problem := range task.Problems {
				for _, site := range problem.Sites {
					for line := site.StartLine; line <= site.EndLine; line++ {
						place := fmt.Sprintf("%s:%d", site.Path, line)
						Expect(owner).To(Or(Not(HaveKey(place)), HaveKeyWithValue(place, problem.ID)), "%s, %s", problem.ID, site.Symbol)
						owner[place] = problem.ID
					}
				}
			}
		})...)

	DescribeTable("no problem is planted in a function that the key names as found before",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			for _, problem := range task.Problems {
				for _, site := range problem.Sites {
					for _, place := range task.PreExisting {
						Expect(place.Path+" "+place.Symbol).NotTo(Equal(site.Path+" "+site.Symbol), "%s, %s", problem.ID, place.RuleID)
					}
				}
			}
		})...)

	DescribeTable("the detectors that are not Coach find nothing in the clean and the solved program but what the key lists",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			for _, root := range []string{task.with(), task.with("key/solution.patch")} {
				found := []string{}
				for _, findings := range task.detected(root) {
					for _, finding := range findings {
						found = append(found, finding.RuleID+" "+finding.Path+" "+symbolOf(finding))
					}
				}
				Expect(found).To(ConsistOf(task.preExisting()))
			}
		})...)

	DescribeTable("each problem that a detector proves is found at its sites alone in the solved program, beside all the others, and by no other detector",
		inEveryGoReviewTask(func(id string) {
			task := goReviewTask(id)
			together := task.detected(task.with(append([]string{"key/solution.patch"}, task.problemPatches()...)...))
			start := task.detected(task.with(task.problemPatches()...))
			for _, problem := range task.Problems {
				if problem.ProofCommand == "" {
					Expect(together).To(HaveKey(problem.Proof), "the detector that proves %s has to run", problem.ID)
				}
				alone := task.detected(task.with("key/solution.patch", filepath.Join("key", problem.Patch)))
				for kind, findings := range alone {
					findings = task.added(findings)
					if kind != problem.Proof {
						Expect(findings).To(BeEmpty(), "%s is also found by %s", problem.ID, kind)
						continue
					}
					Expect(findings).NotTo(BeEmpty(), "%s alone", problem.ID)
					Expect(task.added(together[kind])).NotTo(BeEmpty(), "%s with the others", problem.ID)
					Expect(foundAt(start[kind], problem.Sites)).To(BeNumerically(">", 0), "%s: %+v", problem.ID, start[kind])
				}
			}
		})...)

	It("names the public mistake that each problem is modeled on, of the same class, and uses each mistake on the list once", func() {
		list, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "evaluation", "review-study", "tasks", "go-mistakes.md"))
		Expect(err).NotTo(HaveOccurred())
		listed := []string{}
		for _, entry := range mistakeEntry.FindAllStringSubmatch(string(list), -1) {
			listed = append(listed, entry[1]+" "+entry[2])
		}
		Expect(listed).To(HaveLen(32))

		used, unnamed := []string{}, []string{}
		for _, id := range goReviewTaskIDs {
			raw, err := os.ReadFile(filepath.Join(goReviewTask(id).Directory, "key", "key.json"))
			Expect(err).NotTo(HaveOccurred())
			key, err := evalmanifest.ParseReviewKey(raw)
			Expect(err).NotTo(HaveOccurred(), id)
			for _, problem := range key.Problems {
				if problem.ModeledOn == "" {
					unnamed = append(unnamed, id+" "+problem.ID)
					continue
				}
				used = append(used, problem.Class+" "+problem.ModeledOn)
			}
		}

		Expect(used).To(ConsistOf(listed))
		Expect(unnamed).To(ConsistOf("go-p1 p1", "go-p1 p2", "go-p1 p3", "go-p1 p4", "go-09 p3", "go-09 p4", "go-10 p2", "go-11 p2"))
	})

	It("gives no two tasks the same function for a problem", func() {
		owner := map[string]string{}
		for _, id := range goReviewTaskIDs {
			task := goReviewTask(id)
			root := task.with(task.problemPatches()...)
			for _, problem := range task.Problems {
				body := shapeOf(filepath.Join(root, problem.Sites[0].Path), problem.Sites[0].StartLine)
				Expect(owner).NotTo(HaveKey(body), "%s of %s", problem.ID, id)
				owner[body] = id
			}
		}
	})
})

// shapeOf is the body of the function at a line with every name replaced, so that a copy under other names is the same.
func shapeOf(path string, line int) string {
	GinkgoHelper()
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
	Expect(err).NotTo(HaveOccurred())
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || files.Position(function.Type.Func).Line != line {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			switch named := node.(type) {
			case *ast.Ident:
				named.Name = "x"
			case *ast.BasicLit:
				named.Value = "0"
			}
			return true
		})
		var text strings.Builder
		Expect(printer.Fprint(&text, files, function.Body)).To(Succeed())
		return text.String()
	}
	Fail("no function at that line of " + path)
	return ""
}
