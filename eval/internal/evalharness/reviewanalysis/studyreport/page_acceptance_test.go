package studyreport_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis/studyreport"
)

var pageData = regexp.MustCompile(`(?s)<script type="application/json" id="data">(.*?)</script>`)

var _ = Describe("coach-eval review-report", func() {
	var dir string
	BeforeEach(func() { dir = GinkgoT().TempDir() })

	file := func(name, content string) string {
		path := filepath.Join(dir, name)
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return path
	}
	page := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		return studyreport.RunPage(args, &stdout, &stderr), stdout.String(), stderr.String()
	}
	const scanned = `{"coach":{"version":"v0.18.0"},"languages":{"go":{"tasks":[{"task":"go-01","problems":[],"clean":{"flags":[]}}]}}}`
	const text = `{"headline":"H </script><b>","answer":["a"],"scope":["s"],"scan":["c"],"method":["m"],"limits":["l"],"rerun":["r"],"commands":["x"]}`

	It("(R31) carries the analysis and the scan as they are, and no text can end the data early", func() {
		code, html, stderr := page("--analysis", file("a.json", `{"phase":"confirmatory","records":{"count":18}}`), "--scan", file("s.json", scanned), "--text", file("t.json", text))
		Expect(code).To(Equal(0), stderr)

		var data struct {
			Analysis, Scan map[string]any
			Text           struct{ Headline string }
		}
		found := pageData.FindStringSubmatch(html)
		Expect(found).NotTo(BeNil())
		Expect(json.Unmarshal([]byte(found[1]), &data)).To(Succeed())
		Expect(data.Analysis).To(HaveKeyWithValue("records", HaveKeyWithValue("count", 18.0)))
		Expect(data.Scan).To(HaveKey("coach"))
		Expect(data.Text.Headline).To(Equal("H </script><b>"))
	})

	It("(R31) works without agent results", func() {
		code, html, _ := page("--scan", file("s.json", scanned), "--text", file("t.json", text))
		Expect(html).To(ContainSubstring("<title>What Coach finds by itself</title>"))
		Expect(code).To(Equal(0))
		Expect(html).To(ContainSubstring(`"analysis":null`))
	})

	DescribeTable("(R31) exits 2 without printing a page", func(args func() []string, message string) {
		code, html, stderr := page(args()...)
		Expect(code).To(Equal(2))
		Expect(html).To(BeEmpty())
		Expect(stderr).To(ContainSubstring(message))
	},
		Entry("an empty scan", func() []string { return []string{"--scan", file("s.json", `{}`), "--text", file("t.json", text)} }, "no languages"),
		Entry("a scan without words for it", func() []string {
			return []string{"--scan", file("s.json", scanned), "--text", file("t.json", strings.Replace(text, `"scan":["c"]`, `"scan":[]`, 1))}
		}, "scan is empty"),
		Entry("a scan of nothing", func() []string {
			return []string{"--scan", file("s.json", `{"coach":{"version":"v0.18.0"},"languages":{"go":{"tasks":null}}}`), "--text", file("t.json", text)}
		}, "go"),
		Entry("a scan with a task that was not finished", func() []string {
			return []string{"--scan", file("s.json", `{"languages":{"go":{"tasks":[{"task":"go-01","problems":null,"clean":{"flags":[]}}]}}}`), "--text", file("t.json", text)}
		}, "go-01"),
		Entry("a pilot", func() []string {
			return []string{"--analysis", file("a.json", `{"phase":"pilot"}`), "--text", file("t.json", text)}
		}, "pilot"),
		Entry("no text", func() []string { return []string{"--scan", file("s.json", `{}`)} }, "--text"),
		Entry("neither results nor a scan", func() []string { return []string{"--text", file("t.json", text)} }, "--analysis or --scan"),
		Entry("a part of the text missing", func() []string {
			return []string{"--scan", file("s.json", scanned), "--text", file("t.json", `{"headline":"H"}`)}
		}, "limits"),
	)
})
