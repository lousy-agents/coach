package reviewtasks_test

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

func archiveOf(files map[string]string) []byte {
	GinkgoHelper()
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	for name, content := range files {
		Expect(writer.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))})).To(Succeed())
		_, err := writer.Write([]byte(content))
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(writer.Close()).To(Succeed())
	return buffer.Bytes()
}

var _ = Describe("searching what an agent can read for the answer key", func() {
	var search reviewtasks.KeySearch

	BeforeEach(func() {
		task := sample("go-sample")
		received := built(task, reviewtasks.Variant{Problems: []string{"p1", "p2", "p3", "p4"}})
		var err error
		search, err = reviewtasks.NewKeySearch(task, received, "study-marker-1")
		Expect(err).NotTo(HaveOccurred())
	})

	find := func(content string, withLines bool) []string {
		GinkgoHelper()
		found, err := search.Find(archiveOf(map[string]string{"work/a.txt": content}), withLines)
		Expect(err).NotTo(HaveOccurred())
		return found
	}

	DescribeTable("finds (R40)",
		func(content func() string, reason string) {
			Expect(find(content(), true)).To(ConsistOf(ContainSubstring(reason)))
		},
		Entry("a whole file of the key", func() string { return fileIn("testdata/go-sample", "key/solution.patch") }, "is key/solution.patch"),
		Entry("one line of the solution", func() string { return "x\n\treturn service.Label(parcel.ID, parcel.Weight), nil\n" }, "holds a line of key/"),
		Entry("the task's ID", func() string { return "see go-sample\n" }, "task's ID"),
		Entry("the study's marker", func() string { return "study-marker-1" }, "marker"),
	)

	It("does not report the tree the agent received (R40)", func() {
		dir := built(sample("go-sample"), reviewtasks.Variant{Problems: []string{"p1", "p2", "p3", "p4"}})
		files := map[string]string{}
		Expect(filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err == nil && entry.IsDir() && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			if err == nil && !entry.IsDir() {
				relative, _ := filepath.Rel(dir, path)
				files[relative] = fileIn(dir, relative)
			}
			return err
		})).To(Succeed())

		found, err := search.Find(archiveOf(files), true)

		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeEmpty())
	})

	It("leaves single lines out once the author has worked, because the author may write the same line (R40)", func() {
		Expect(find("\treturn service.Label(parcel.ID, parcel.Weight), nil\n", false)).To(BeEmpty())
	})

	It("does not take an ID inside a longer word for the task's (R40)", func() {
		Expect(find("cargo-samples", true)).To(BeEmpty())
	})

	It("fails on an archive that it cannot read, instead of finding nothing (R40)", func() {
		_, err := search.Find([]byte("not a tar archive, but long enough to be read as a header"), true)

		Expect(err).To(HaveOccurred())
	})
})
