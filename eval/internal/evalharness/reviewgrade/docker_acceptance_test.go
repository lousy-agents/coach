package reviewgrade_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewgrade"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const smallImage = "node:24-alpine"

// standInDocker puts a script in front of docker that writes its arguments to a file and then does what the spec asks.
func standInDocker(script string) (arguments func() string) {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	log := filepath.Join(dir, "arguments")
	content := "#!/bin/sh\necho \"$@\" >> '" + log + "'\n" + script + "\n"
	Expect(os.WriteFile(filepath.Join(dir, "docker"), []byte(content), 0o755)).To(Succeed())
	GinkgoT().Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() string {
		data, err := os.ReadFile(log)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}
}

var _ = Describe("the container that hidden tests run in", func() {
	It("has no network, no credentials and no rights, and is never pulled (R22)", func() {
		GinkgoT().Setenv("ANTHROPIC_API_KEY", "secret-value")
		arguments := standInDocker("exit 11")
		dir := GinkgoT().TempDir()

		outcome, err := reviewgrade.Docker{Image: "sample@sha256:1"}.Run(GinkgoT().Context(), dir, "go test ./...")

		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.ExitCode).To(Equal(1))
		got := arguments()
		for _, argument := range []string{"--network none", "--cap-drop ALL", "--security-opt no-new-privileges", "--pull never", "--rm", "--user 1000:1000", "--cpus 2", "--memory 3g", "source=" + dir + ",target=/tree,readonly", "sample@sha256:1"} {
			Expect(got).To(ContainSubstring(argument))
		}
		Expect(strings.Count(got, "--mount")).To(Equal(1), "nothing but the tree is mounted")
		Expect(got).NotTo(Or(ContainSubstring("secret-value"), ContainSubstring("--env"), ContainSubstring("docker.sock")))
	})

	DescribeTable("that did not run the test is an error and not a failed test (R22)",
		func(code int) {
			standInDocker(fmt.Sprintf("echo 'no daemon' >&2; exit %d", code))

			_, err := reviewgrade.Docker{Image: "sample"}.Run(GinkgoT().Context(), GinkgoT().TempDir(), "true")

			Expect(err).To(MatchError(ContainSubstring("no daemon")))
		},
		Entry("without a daemon", 1), Entry("without the image", 125), Entry("without a shell", 127), Entry("without room for the tree", 97), Entry("after a success of its own", 0),
	)

	It("gets the warm build cache of Go and cannot change it (R22)", func() {
		arguments := standInDocker("exit 10")

		_, err := reviewgrade.Docker{Image: "sample", GoCache: "warm"}.Run(GinkgoT().Context(), GinkgoT().TempDir(), "true")

		Expect(err).NotTo(HaveOccurred())
		Expect(arguments()).To(ContainSubstring("type=volume,source=warm,target=/go-cache,readonly"))
	})

	It("that prints without end is stopped (R22)", func() {
		standInDocker("[ \"$1\" = run ] && exec yes")

		_, err := reviewgrade.Docker{Image: "sample"}.Run(GinkgoT().Context(), GinkgoT().TempDir(), "true")

		Expect(err).To(MatchError(reviewgrade.ErrTooMuchOutput))
	})

	It("is killed by its name when the command takes too long (R22)", func() {
		arguments := standInDocker("[ \"$1\" = run ] && exec sleep 20")

		_, err := reviewgrade.Docker{Image: "sample", Limit: 100 * time.Millisecond}.Run(GinkgoT().Context(), GinkgoT().TempDir(), "true")

		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(arguments()).To(MatchRegexp(`(?m)^kill review-grade-[0-9a-f]+$`))
	})

	It("without an image is refused (R22)", func() {
		_, err := reviewgrade.Docker{}.Run(GinkgoT().Context(), GinkgoT().TempDir(), "true")

		Expect(err).To(MatchError(ContainSubstring("image")))
	})
})

var _ = Describe("a real container", Label("docker"), func() {
	BeforeEach(func() {
		if exec.Command("docker", "image", "inspect", smallImage).Run() != nil {
			Skip("needs Docker and " + smallImage)
		}
	})
	run := func(dir, command string) reviewgrade.Outcome {
		GinkgoHelper()
		outcome, err := reviewgrade.Docker{Image: smallImage}.Run(GinkgoT().Context(), dir, command)
		Expect(err).NotTo(HaveOccurred())
		return outcome
	}

	It("reaches loopback and no other address (R22)", func() {
		serve := `node -e 'const s=require("http").createServer((q,r)=>r.end("x")).listen(0,"127.0.0.1",()=>fetch("http://127.0.0.1:"+s.address().port).then(()=>process.exit(0),()=>process.exit(1)))'`
		reach := `node -e 'require("net").connect(443,"1.1.1.1").on("connect",()=>process.exit(0)).on("error",e=>{console.log(e.code);process.exit(1)})'`

		Expect(run(GinkgoT().TempDir(), serve).ExitCode).To(Equal(0))
		refused := run(GinkgoT().TempDir(), reach)
		Expect(refused.ExitCode).To(Equal(1))
		Expect(refused.Output).To(ContainSubstring("ENETUNREACH"))
	})

	It("works on a copy of the tree at /work/repo and leaves the tree as it is (R22)", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)).To(Succeed())

		outcome := run(dir, "pwd && echo b > a.txt && cat a.txt")

		Expect(outcome).To(Equal(reviewgrade.Outcome{Output: "/work/repo\nb\n"}))
		Expect(os.ReadFile(filepath.Join(dir, "a.txt"))).To(Equal([]byte("a")))
	})

	It("grades a TypeScript task as the host does (R22)", func() {
		task := sampleTask("ts-sample")
		end := allProblems(task).replace("src/service/notify.ts", "void send", "await send")
		record := recordOf(task, allProblems(task), end, perfectReview(task)...)

		contained := gradeWith(reviewgrade.Docker{Image: smallImage}, task, record)

		Expect(contained).To(Equal(gradeOnHost(task, record)))
		Expect(presence(contained, "end")).To(HaveKeyWithValue("p4", "false"))
	})
})

const goImage = "golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e"

var _ = Describe("a real container with Go", Label("docker"), func() {
	It("grades a Go task as the host does, and has a warm cache for the race detector too (R22)", func() {
		if exec.Command("docker", "image", "inspect", goImage).Run() != nil {
			Skip("needs Docker and " + goImage)
		}
		task := sampleTask("go-sample")
		end := allProblems(task).replace("internal/service/total.go", "parcel, _ := Find(id)", "parcel, err := Find(id)\n\t\tif err != nil {\n\t\t\treturn 0, err\n\t\t}")
		record := recordOf(task, allProblems(task), end, perfectReview(task)...)
		cache, err := reviewgrade.WarmGoCache(GinkgoT().Context(), goImage)
		Expect(err).NotTo(HaveOccurred())
		sandbox := reviewgrade.Docker{Image: goImage, GoCache: cache}

		contained := gradeWith(sandbox, task, record)

		Expect(contained).To(Equal(gradeOnHost(task, record)))
		Expect(presence(contained, "end")).To(HaveKeyWithValue("p3", "false"))

		outcome, err := sandbox.Run(GinkgoT().Context(), workspaceOf(task, reviewtasks.Variant{}).dir, "go test -race -json ./...")
		Expect(err).NotTo(HaveOccurred())
		Expect(outcome.ExitCode).To(BeZero(), outcome.Output)
	})
})
