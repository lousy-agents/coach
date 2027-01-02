package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	refusedExit = 2
	failedExit  = 1
)

// expectNoReport asserts a run that failed closed: the exit code, no report, and a cause and next step that hold no
// character a terminal would act on.
func expectNoReport(result outcome, exitCode int, cause string) {
	GinkgoHelper()
	Expect(result.exitCode).To(Equal(exitCode), "stderr: %s", result.stderr)
	Expect(result.stdout).To(BeEmpty())
	lines := strings.Split(strings.TrimSuffix(string(result.stderr), "\n"), "\n")
	Expect(lines).To(HaveLen(2), "stderr: %q", result.stderr)
	Expect(lines[0]).To(HavePrefix("noshow-scan: "))
	Expect(lines[0]).To(ContainSubstring(cause))
	Expect(lines[1]).To(HavePrefix("next step: "))
	for _, r := range strings.Join(lines, "") {
		Expect(unicode.IsPrint(r)).To(BeTrue(), "stderr holds %U: %q", r, result.stderr)
	}
}

var _ = Describe("a request that noshow-scan refuses", func() {
	var root string

	BeforeEach(func() { root = GinkgoT().TempDir() })

	DescribeTable("exits 2 with no report, a cause and a next step",
		func(change func(request map[string]any), cause string) {
			request := requestFor(root)
			change(request)

			expectNoReport(invoke(invocation{stdin: encoded(request)}), refusedExit, cause)
		},
		Entry("no schema_version", func(r map[string]any) { delete(r, "schema_version") }, "schema_version"),
		Entry("an unknown schema_version", func(r map[string]any) { r["schema_version"] = "2" }, `schema_version "2"`),
		Entry("an unknown schema_version with fields this one lacks", func(r map[string]any) {
			r["schema_version"], r["new"] = "2", true
		}, `schema_version "2"`),
		Entry("control characters in the schema_version", func(r map[string]any) { r["schema_version"] = "1\x1b]0;x\x07\n" }, "schema_version"),
		Entry("an unknown field", func(r map[string]any) { r["rules"] = []string{} }, `"rules"`),
		Entry("control characters in an unknown field", func(r map[string]any) { r["x\x1b[2J\r\u202e"] = 1 }, "unknown field"),
		Entry("a field in another case", func(r map[string]any) { r["Root"] = r["root"] }, `"Root"`),
		Entry("an unknown limit", func(r map[string]any) { r["limits"] = map[string]any{"max_time": 1} }, `"limits.max_time"`),
		Entry("a negative limit", func(r map[string]any) { r["limits"] = map[string]any{"max_depth": -1} }, "limit"),
		Entry("a limit that is no number", func(r map[string]any) { r["limits"] = map[string]any{"max_depth": "1"} }, "max_depth"),
		Entry("limits that are no object", func(r map[string]any) { r["limits"] = 1 }, "limits"),
		Entry("a null disable_ignore", func(r map[string]any) { r["disable_ignore"] = nil }, `"disable_ignore" is null`),
		Entry("a null ignored list beside disable_ignore", func(r map[string]any) { r["ignored"], r["disable_ignore"] = nil, true }, `"ignored" is null`),
		Entry("a null limit", func(r map[string]any) { r["limits"] = map[string]any{"max_depth": nil} }, `"limits.max_depth" is null`),
		Entry("no root", func(r map[string]any) { delete(r, "root") }, "root"),
		Entry("a relative root", func(r map[string]any) { r["root"] = "." }, "root"),
		Entry("no ignored list", func(r map[string]any) { delete(r, "ignored") }, "ignored"),
		Entry("a null ignored list", func(r map[string]any) { r["ignored"] = nil }, "ignored"),
		Entry("an ignored entry that is empty", func(r map[string]any) { r["ignored"] = []string{""} }, "ignored[0]"),
		Entry("an ignored entry above the root", func(r map[string]any) { r["ignored"] = []string{"../a"} }, "ignored[0]"),
		Entry("an absolute ignored entry", func(r map[string]any) { r["ignored"] = []string{"/a"} }, "ignored[0]"),
		Entry("the root as an ignored entry, which git prints when it ignores the whole folder", func(r map[string]any) {
			r["ignored"] = []string{"a.log", "./"}
		}, "git ignores the whole root"),
		Entry("the root written without a slash as an ignored entry", func(r map[string]any) { r["ignored"] = []string{"."} }, "ignored[0]"),
		Entry("an ignored entry that holds a NUL", func(r map[string]any) { r["ignored"] = []string{"a\x00b"} }, "ignored[0]"),
		Entry("a list together with disable_ignore", func(r map[string]any) {
			r["ignored"], r["disable_ignore"] = []string{"a"}, true
		}, "disable_ignore"),
		Entry("no deadline", func(r map[string]any) { delete(r, "deadline") }, "deadline"),
		Entry("a deadline that is no RFC 3339 time", func(r map[string]any) { r["deadline"] = "10s" }, "deadline"),
	)

	DescribeTable("exits 2 for input that is not one request",
		func(input func(valid []byte) []byte, cause string) {
			body := input(encoded(requestFor(root)))

			expectNoReport(invoke(invocation{stdin: body}), refusedExit, cause)
		},
		Entry("nothing", func([]byte) []byte { return nil }, "JSON object"),
		Entry("text that is not JSON", func([]byte) []byte { return []byte("scan \x1b[31m") }, "JSON object"),
		Entry("an array", func(v []byte) []byte { return append([]byte("["), append(v, ']')...) }, "JSON object"),
		Entry("two requests", func(v []byte) []byte { return append(append([]byte{}, v...), v...) }, "JSON object"),
		Entry("a field given twice", func(v []byte) []byte {
			return bytes.Replace(v, []byte("{"), []byte(`{"root":"/",`), 1)
		}, "twice"),
		Entry("bytes that are not UTF-8", func(v []byte) []byte {
			return bytes.Replace(v, []byte(`"ignored":[]`), []byte("\"ignored\":[\"a\xff\"]"), 1)
		}, "UTF-8"),
		Entry("more than 64 MiB", func(v []byte) []byte {
			return append(v, bytes.Repeat([]byte(" "), 64<<20)...)
		}, "64 MiB"),
	)

	It("exits 2 when it is given an argument, and reads nothing else from it", func() {
		result := invoke(invocation{stdin: encoded(requestFor(root)), arguments: []string{"--root\x1b[31m"}})

		expectNoReport(result, refusedExit, "argument")
	})
})

var _ = Describe("a reader that closes stdout before the answer is written", func() {
	It("gets exit 1 with a cause and a next step, not a process ended by a signal", func() {
		reader, writer, err := os.Pipe()
		Expect(err).NotTo(HaveOccurred())
		Expect(reader.Close()).To(Succeed())
		defer writer.Close()
		command := exec.Command(commandPath)
		command.Stdin = bytes.NewReader(encoded(requestFor(GinkgoT().TempDir())))
		var stderr bytes.Buffer
		command.Stdout, command.Stderr = writer, &stderr

		_ = command.Run()

		expectNoReport(outcome{stderr: stderr.Bytes(), exitCode: command.ProcessState.ExitCode()}, failedExit, "could not be written")
	})
})

var _ = Describe("a scan that noshow-scan cannot make", func() {
	var root string

	BeforeEach(func() { root = GinkgoT().TempDir() })

	failing := func(change func(request map[string]any), cause string) {
		GinkgoHelper()
		request := requestFor(root)
		change(request)
		expectNoReport(invoke(invocation{stdin: encoded(request)}), failedExit, cause)
	}

	When("the root cannot be read", func() {
		It("exits 1 when there is nothing there, escaping what the path holds", func() {
			failing(func(r map[string]any) { r["root"] = filepath.Join(root, "gone\n\x1b[2J\u202e") }, "root")
		})

		It("exits 1 when the root is a file", func() {
			write(root, "file", "")
			failing(func(r map[string]any) { r["root"] = filepath.Join(root, "file") }, "root")
		})

		It("exits 1 when the root may not be listed", func() {
			if os.Geteuid() == 0 {
				Skip("the superuser may list any folder; `mise run acceptance-ci-env` runs this as non-root")
			}
			locked := filepath.Join(root, "locked")
			Expect(os.Mkdir(locked, 0o000)).To(Succeed())
			DeferCleanup(os.Chmod, locked, os.FileMode(0o700))
			failing(func(r map[string]any) { r["root"] = locked }, "root")
		})
	})

	When("the deadline has passed", func() {
		It("exits 1 and prints no report", func() {
			failing(func(r map[string]any) { r["deadline"] = time.Now().Add(-time.Second).Format(time.RFC3339Nano) }, "deadline")
		})
	})
})
