package reviewgrade_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const earlierTest = "internal/service/service_test.go"

func superseding(path string) reviewtasks.Task {
	GinkgoHelper()
	return taskWith("go-sample", "key/key.json", `"pre_existing": []`, `"pre_existing": [], "superseded_tests": ["`+path+`"]`)
}

// withStoreTest gives the task a second earlier test, in a package of its own.
func withStoreTest(task reviewtasks.Task) reviewtasks.Task {
	GinkgoHelper()
	test := "package store\n\nimport \"testing\"\n\nfunc TestLoad(t *testing.T) {\n\tif parcel, err := Load(\"p-1\"); err != nil || parcel.Weight != 7 {\n\t\tt.Fatal(parcel, err)\n\t}\n}\n"
	Expect(os.WriteFile(filepath.Join(task.Dir, "tree", "internal", "store", "store_test.go.txt"), []byte(test), 0o644)).To(Succeed())
	return task
}

// renamed is an end tree whose code builds and whose function has another name than the one that the earlier test calls.
func renamed(task reviewtasks.Task) workspace {
	GinkgoHelper()
	return allProblems(task).replace("internal/service/service.go", "func Find(", "func Fetch(").replace("internal/service/total.go", "Find(id)", "Fetch(id)")
}

var _ = Describe("an earlier Go test that no longer fits the code", func() {
	grade := func(task reviewtasks.Task, end workspace) reviewrecords.Grades {
		GinkgoHelper()
		return gradeOnHost(task, recordOf(task, allProblems(task), end))
	}

	It("does not stop a proof in the same package (R22)", func() {
		inPackage := "cp tests/proofs/p3/total_test.go internal/service/p3_test.go && sed -i.bak 's/^package p3/package service_test/' internal/service/p3_test.go && go test -run TestTotal ./internal/service"
		task := taskWith("go-sample", "key/key.json", "go test ./tests/proofs/p3", inPackage)

		Expect(presence(grade(task, renamed(task)), "end")).To(HaveKeyWithValue("p3", "true"))
	})

	It("leaves unknown whether something broke, with the reason (R22)", func() {
		task := sampleTask("go-sample")

		Expect(grade(task, renamed(task)).NothingBroken).To(Equal(reviewrecords.Unknown[bool]("signature_changed")))
	})

	It("does not hide another earlier test that fails (R22)", func() {
		task := withStoreTest(taskWith("go-sample", "task.json", "local/sample", "local/other"))
		end := renamed(task).replace("internal/store/store.go", "7", "8")

		Expect(grade(task, end).NothingBroken).To(Equal(reviewrecords.Known(false)))
	})

	It("does not excuse code that does not build (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).replace("internal/service/service.go", "func Find(", "func Fetch(")

		Expect(grade(task, end).NothingBroken).To(Equal(reviewrecords.Known(false)))
	})

	It("does not excuse code that go vet refuses (R22)", func() {
		task := sampleTask("go-sample")
		end := allProblems(task).write("internal/service/say.go", "package service\n\nimport \"fmt\"\n\n// Say prints a parcel.\nfunc Say(id string) { fmt.Printf(\"%d\\n\", id) }\n")

		Expect(grade(task, end).NothingBroken).To(Equal(reviewrecords.Known(false)))
	})
})

var _ = Describe("an earlier test that the request makes out of date", func() {
	It("is left out, and the other earlier tests still judge the code (R22)", func() {
		task := withStoreTest(superseding(earlierTest))
		end := renamed(task)

		Expect(gradeOnHost(task, recordOf(task, allProblems(task), end)).NothingBroken).To(Equal(reviewrecords.Known(true)))
		end.replace("internal/store/store.go", "7", "8")
		Expect(gradeOnHost(task, recordOf(task, allProblems(task), end)).NothingBroken).To(Equal(reviewrecords.Known(false)))
	})

	DescribeTable("is refused by the check of a task when leaving it out is a mistake (R9)",
		func(path, complaint string) {
			complaints, err := graderWith(onHost{}).CheckTask(GinkgoT().Context(), withStoreTest(superseding(path)), 1)

			Expect(err).NotTo(HaveOccurred())
			Expect(complaints).To(ConsistOf(complaint))
		},
		Entry("because the solution passes it", earlierTest, "superseded_tests: the solved tree passes "+earlierTest),
		Entry("because there is no such test", "internal/service/none_test.go", "superseded_tests: the task has no test internal/service/none_test.go"),
		Entry("because it is not a test", "internal/service/service.go", "superseded_tests: the task has no test internal/service/service.go"),
	)
})
