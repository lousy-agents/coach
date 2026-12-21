package doctor_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func invalidUTF8At(path string, line, column int) doctor.Notice {
	return notice(doctor.NoticeInvalidUTF8, path, false, doctor.NoticeDetail{Line: line, Column: column})
}

// failingReadFS fails every Read of the file at path with err once the file has handed out at most after bytes.
type failingReadFS struct {
	fstest.MapFS
	path  string
	after int
	err   error
}

func (f failingReadFS) Open(name string) (fs.File, error) {
	file, err := f.MapFS.Open(name)
	if err != nil || name != f.path {
		return file, err
	}
	return &failingReadFile{File: file, left: f.after, err: f.err}, nil
}

type failingReadFile struct {
	fs.File
	left int
	err  error
}

func (f *failingReadFile) Read(p []byte) (int, error) {
	if f.left == 0 {
		return 0, f.err
	}
	n, err := f.File.Read(p[:min(len(p), f.left)])
	f.left -= n
	if err == io.EOF {
		return n, f.err
	}
	return n, err
}

var _ = Describe("Text rules for agent files (DR-10)", func() {
	DescribeTable("emits one invalid-utf8 notice placing the first invalid byte, which does not mark the run incomplete (AC-6.3)",
		func(content string, line, column int) {
			report := runListing(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": {Data: []byte(content)}}})

			expectNotices(report, invalidUTF8At("CLAUDE.md", line, column), checkFailed("CLAUDE.md"))
			Expect(report.IncompleteCauses).To(Equal([]doctor.IncompleteCause{{Code: doctor.NoticeCheckFailed, Count: 1}}))
		},
		Entry("on the first line", "\xff", 1, 1),
		Entry("after LF line endings", "a\nbc\n d\xfe\xff\n", 3, 3),
		Entry("after CRLF line endings, whose CR is part of the line end (AC-6.2)", "a\r\nb\r\n\xc3", 3, 1),
		Entry("after a lone CR, which does not end a line (OQ-15)", "a\rb\x80", 1, 4),
		Entry("after a BOM, which does not shift columns (AC-6.1)", "\uFEFFab\xff", 1, 3),
		Entry("in an overlong encoding", "ok \xc0\xaf", 1, 4),
		Entry("in an encoded surrogate", "\xed\xa0\x80", 1, 1),
		Entry("in a sequence cut off at the end", "x\xe2\x82", 1, 2),
	)

	It("reports no invalid-utf8 notice for valid UTF-8, a BOM or astral-plane characters", func() {
		report := runListing(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": {Data: []byte("\uFEFF# ok 😀 é\r\n")}}})

		expectNotices(report, checkFailed("CLAUDE.md"))
	})

	When("a copied string holds invalid UTF-8", func() {
		It("replaces each invalid byte with U+FFFD in the report, and only there (AC-6.3)", func() {
			content := "---\napplyTo: \"a\xffb\xfe\xfdc\"\n---\n"

			report := runListing(doctor.Input{FS: instructionTree(content)})

			Expect(report.Facts.ApplyTo).To(Equal(applyTo(instructionPath, "a\uFFFDb\uFFFD\uFFFDc")))
			expectNotices(report, invalidUTF8At(instructionPath, 2, 12), checkFailed(instructionPath))
			body, err := json.Marshal(report)
			Expect(err).NotTo(HaveOccurred())
			Expect(json.Valid(body)).To(BeTrue())
		})
	})

	When("an agent file is larger than max_file_bytes", func() {
		It("reads no more than one byte past the limit, emits limit-reached and checks nothing in it", func() {
			tree := fstest.MapFS{"CLAUDE.md": {Data: []byte("---\napplyTo: **\n---\n\xff")}, "AGENTS.md": {Data: []byte("12345")}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 5}})

			limit := doctor.NoticeDetail{Limit: "max_file_bytes", Value: 5}
			expectNotices(report, checkFailed("AGENTS.md"), notice(doctor.NoticeLimitReached, "CLAUDE.md", true, limit))
		})
	})

	When("reading an agent file fails partway", func() {
		DescribeTable("emits unreadable-file with the error's fixed reason, and checks nothing in it",
			func(cause error, want doctor.NoticeReason) {
				tree := fstest.MapFS{"CLAUDE.md": {Data: []byte("---\napplyTo: src\n---\n\xff")}}

				report := runListing(doctor.Input{FS: failingReadFS{MapFS: tree, path: "CLAUDE.md", after: 4, err: cause}})

				expectNotices(report, notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(want)))
				Expect(report.Facts.ApplyTo).To(BeEmpty())
			},
			Entry("permission denied", fs.ErrPermission, doctor.ReasonPermission),
			Entry("another error", errors.New("disk on fire"), doctor.ReasonOther),
		)
	})

	When("the FS hands out an agent file that never ends", func() {
		It("stops reading one byte past max_file_bytes", func() {
			tree := fstest.MapFS{"CLAUDE.md": {}}

			report := runListing(doctor.Input{FS: endlessFileFS{MapFS: tree, path: "CLAUDE.md"}, Limits: doctor.Limits{MaxFileBytes: 64}})

			expectNotices(report, notice(doctor.NoticeLimitReached, "CLAUDE.md", true, doctor.NoticeDetail{Limit: "max_file_bytes", Value: 64}))
		})
	})

	When("a .gitignore that is also an agent file cannot be used (review round 1, M5)", func() {
		It("gives one limit-reached notice when it is larger than max_file_bytes", func() {
			tree := fstest.MapFS{".claude/.gitignore": {Data: []byte("local.json\n")}, ".claude/settings.json": {Data: []byte("{}")}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 5}})

			limit := doctor.NoticeDetail{Limit: "max_file_bytes", Value: 5}
			expectNotices(report, notice(doctor.NoticeLimitReached, ".claude/.gitignore", true, limit), checkFailed(".claude/settings.json"))
		})

		It("gives one unreadable-file notice when it cannot be opened", func() {
			tree := treeOf(".claude/.gitignore", ".claude/settings.json")

			report := runListing(doctor.Input{FS: failingPathsFS{tree: tree, failing: map[string]error{"open:.claude/.gitignore": fs.ErrPermission}}})

			expectNotices(report, notice(doctor.NoticeUnreadableFile, ".claude/.gitignore", true, reason(doctor.ReasonPermission)),
				checkFailed(".claude/settings.json"))
		})
	})

	When("a link at an agent path leads to a .gitignore that is not an agent file and cannot be opened", func() {
		It("reuses the failed open instead of opening it again, and reports it at both paths", func() {
			recorded := &recordingFS{tree: fstest.MapFS{".gitignore": {Data: []byte("x\n")}, "CLAUDE.md": link(".gitignore")}}

			fsys := openFailingRecorder{recordingFS: recorded, failing: ".gitignore"}

			report := runListing(doctor.Input{FS: fsys})

			expectNotices(report, notice(doctor.NoticeUnreadableFile, ".gitignore", true, reason(doctor.ReasonPermission)),
				notice(doctor.NoticeUnreadableFile, "CLAUDE.md", true, reason(doctor.ReasonPermission)))
			Expect(recorded.opened()).To(Equal([]string{".gitignore"}))
		})
	})

	When("a link at an agent path leads to a .gitignore that is not an agent file", func() {
		It("opens it a second time, the one exception to reading each file once (plan amendment, review round 1)", func() {
			recorded := &recordingFS{tree: fstest.MapFS{".gitignore": {Data: []byte("x\n")}, "CLAUDE.md": link(".gitignore")}}

			report := runListing(doctor.Input{FS: recorded})

			expectNotices(report, checkFailed("CLAUDE.md"))
			Expect(recorded.opened()).To(Equal([]string{".gitignore", ".gitignore"}))
		})
	})

	When("an agent file has more than one notice", func() {
		It("lists invalid-utf8, then frontmatter-unparsed, then check-failed, with agent files in path order", func() {
			tree := fstest.MapFS{
				"CLAUDE.md": {Data: []byte("---\nsee: *x\n---\n\xff")},
				"AGENTS.md": {Data: []byte("fine")},
			}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report, checkFailed("AGENTS.md"), invalidUTF8At("CLAUDE.md", 4, 1),
				unparsedAt("CLAUDE.md", 2, 6, doctor.ReasonAlias), checkFailed("CLAUDE.md"))
		})
	})

	It("writes facts.apply_to as an empty list when no file gives applyTo, so two runs marshal to the same bytes", func() {
		report, err := doctor.Run(context.Background(), doctor.Input{FS: treeOf("CLAUDE.md")})
		Expect(err).NotTo(HaveOccurred())

		body, err := json.Marshal(report.Facts)

		Expect(err).NotTo(HaveOccurred())
		Expect(string(body)).To(ContainSubstring(`"apply_to":[]`))
	})
})

// openFailingRecorder records every access through recordingFS and fails opening the file failing with
// fs.ErrPermission, after recording it.
type openFailingRecorder struct {
	*recordingFS
	failing string
}

func (o openFailingRecorder) Open(name string) (fs.File, error) {
	file, err := o.recordingFS.Open(name)
	if name == o.failing {
		if err == nil {
			_ = file.Close()
		}
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return file, err
}

// endlessFileFS hands out, at path, a file whose reads never end.
type endlessFileFS struct {
	fstest.MapFS
	path string
}

func (e endlessFileFS) Open(name string) (fs.File, error) {
	file, err := e.MapFS.Open(name)
	if err != nil || name != e.path {
		return file, err
	}
	return endlessFile{File: file}, nil
}

type endlessFile struct{ fs.File }

// endlessFiller is what an endless file hands out on every read.
var endlessFiller = bytes.Repeat([]byte("a"), 4096)

func (endlessFile) Read(p []byte) (int, error) {
	return copy(p, endlessFiller), nil
}
