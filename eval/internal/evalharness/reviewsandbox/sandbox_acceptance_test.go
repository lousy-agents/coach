package reviewsandbox_test

import (
	"archive/tar"
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
)

const secret = "invented-token-0123456789"

func dockerSays(args ...string) string {
	GinkgoHelper()
	output, err := exec.Command("docker", args...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "docker %v: %s", args, output)
	return strings.TrimSpace(string(output))
}

func containers() []string {
	GinkgoHelper()
	return strings.Fields(dockerSays("ps", "--all", "--quiet", "--filter", "label=coach-review-study"))
}

func says(box reviewrun.Box, script string) (string, int64) {
	GinkgoHelper()
	var output bytes.Buffer
	code, err := box.Exec(context.Background(), reviewrun.Command{Args: []string{"sh", "-c", script + " 2>&1"}, Stdout: &output})
	Expect(err).NotTo(HaveOccurred())
	return strings.TrimSpace(output.String()), code.Code
}

func archive(name, content string) []byte {
	GinkgoHelper()
	var data bytes.Buffer
	writer := tar.NewWriter(&data)
	Expect(writer.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))})).To(Succeed())
	_, err := writer.Write([]byte(content))
	Expect(err).NotTo(HaveOccurred())
	Expect(writer.Close()).To(Succeed())
	return data.Bytes()
}

var _ = Describe("The study's containers", Ordered, func() {
	var (
		images  reviewsandbox.Images
		sandbox *reviewsandbox.Sandbox
	)

	BeforeAll(func() {
		images = built()
		var err error
		sandbox, err = reviewsandbox.Start(context.Background(), reviewsandbox.Docker{}, images, &reviewsandbox.StandIn{PlanUsed: "0.1"})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(sandbox.Close()).To(Succeed()) })
	})

	open := func(kind reviewrun.Kind) reviewrun.Box {
		GinkgoHelper()
		box, err := sandbox.Open(context.Background(), kind)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = box.Close() })
		return box
	}

	It("reach Anthropic's API and nothing else (R28)", func() {
		// A cloud machine may read its containers' traffic. Anthropic is the last probe, so all others have passed then.
		Expect(reviewsandbox.CheckNetwork(context.Background(), reviewsandbox.Docker{}, images)).
			To(Or(Succeed(), MatchError(reviewsandbox.ErrCertificate)))
	})

	It("do not reach each other, the computer, or the outside (R28)", func() {
		first, second := open(reviewrun.Plain), open(reviewrun.Plain)
		address, _ := says(first, "hostname -I | cut -d' ' -f1")
		Expect(address).NotTo(BeEmpty())
		_, _ = says(first, "(cd /tmp && node -e 'require(\"http\").createServer((q,r)=>r.end(\"x\")).listen(8099)' >/dev/null 2>&1 &) ; sleep 1")
		_, code := says(first, "curl -s --noproxy '*' --max-time 3 http://127.0.0.1:8099")
		Expect(code).To(BeZero(), "the server itself runs")
		_, code = says(second, "curl -s --noproxy '*' --max-time 3 http://"+address+":8099")
		Expect(code).NotTo(BeZero())
		_, code = says(second, "curl -s --noproxy '*' --max-time 3 http://1.1.1.1/")
		Expect(code).NotTo(BeZero())
		host := dockerSays("network", "inspect", "bridge", "--format", "{{(index .IPAM.Config 0).Gateway}}")
		_, code = says(second, "curl -s --noproxy '*' --max-time 3 telnet://"+host+":22 </dev/null")
		Expect(code).NotTo(BeZero())
	})

	It("have nothing of the computer: no mount, no Docker socket, no right above an ordinary user's (R28)", func() {
		before := containers()
		open(reviewrun.Plain)
		for _, id := range containers() {
			if strings.Contains(strings.Join(before, " "), id) {
				continue
			}
			Expect(dockerSays("inspect", "--format", "{{len .Mounts}} {{.HostConfig.Privileged}} {{.HostConfig.CapDrop}} {{.HostConfig.SecurityOpt}} {{.Config.User}}", id)).
				To(Equal("0 false [ALL] [no-new-privileges] agent"))
		}
		Expect(len(containers())).To(Equal(len(before) + 1))
	})

	It("share no file with each other (R28)", func() {
		first, second := open(reviewrun.Plain), open(reviewrun.Plain)
		Expect(first.Put(context.Background(), "/work/repo", archive("mine.txt", "x"))).To(Succeed())
		_, code := says(first, "test -f /work/repo/mine.txt")
		Expect(code).To(BeZero())
		_, code = says(second, "test -e /work/repo/mine.txt")
		Expect(code).NotTo(BeZero())
	})

	It("have Coach only where the arm has it, and nothing that names it elsewhere (R28)", func() {
		plain := open(reviewrun.Plain)
		_, code := says(plain, "check-box plain author")
		Expect(code).To(BeZero())
		_, code = says(plain, "command -v coach || exit 1")
		Expect(code).NotTo(BeZero())
		names, _ := says(plain, "ls -d /opt/* /usr/local/bin/* | grep -i coach; grep -ril coach /usr/local/bin /opt --include='*' --exclude=claude --exclude=node --exclude-dir=cache --exclude-dir=node; true")
		Expect(names).To(BeEmpty())
		output, code := says(open(reviewrun.WithCoach), "check-box coach review_and_act && coach --version")
		Expect(code).To(BeZero())
		Expect(output).To(ContainSubstring("0.18.0"))
	})

	It("start every arm with the same build caches and packages (R41)", func() {
		list := "cd /opt && find cache node -type f | LC_ALL=C sort | xargs sha256sum | sha256sum"
		plain, _ := says(open(reviewrun.Plain), list)
		hook, _ := says(open(reviewrun.WithHook), list)
		Expect(plain).To(HaveLen(67))
		Expect(hook).To(Equal(plain))
	})

	It("never hold the login token in a setting, a file or a command line (R28)", func() {
		box := open(reviewrun.Plain)
		var output bytes.Buffer
		found := make(chan string, 1)
		go func() {
			defer GinkgoRecover()
			time.Sleep(1500 * time.Millisecond)
			lines, _ := says(box, "ps -eo args")
			found <- lines
		}()
		code, err := box.Exec(context.Background(), reviewrun.Command{
			Args: []string{"agent-run", "--print", "--output-format", "stream-json", "--verbose", "--model", "claude-opus-5-6",
				"--permission-mode", "bypassPermissions", "--tools", "Bash"},
			Stdin: strings.NewReader(secret + "\nReview the uncommitted change. Write the problems to `/work/out/findings.jsonl`"), Stdout: &output,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(code.Code).To(BeZero(), output.String())
		lines := <-found
		Expect(lines).To(ContainSubstring("claude"), "the agent ran at that moment")
		Expect(lines).NotTo(ContainSubstring(secret))
		Expect(output.String()).NotTo(ContainSubstring(secret))
		files, _ := says(box, "grep -rl "+secret[:20]+" /work /tmp 2>/dev/null; true")
		Expect(files).To(BeEmpty())
		for _, id := range containers() {
			Expect(dockerSays("inspect", id)).NotTo(ContainSubstring(secret))
		}
	})

	It("stop everything of a run that is cut off, and can still be read (R29)", func() {
		box := open(reviewrun.Plain)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		began := time.Now()
		_, err := box.Exec(ctx, reviewrun.Command{Args: []string{"sh", "-c", "echo kept > /work/out/a; (sleep 300 &) ; sleep 300"}})
		Expect(err).To(MatchError(context.DeadlineExceeded))
		Expect(time.Since(began)).To(BeNumerically("<", 20*time.Second))
		running, _ := says(box, "ps -eo args | grep -c '[s]leep 300'")
		Expect(running).To(Equal("0"))
		kept, _ := says(box, "cat /work/out/a")
		Expect(kept).To(Equal("kept"))
	})

	It("are all found and removed after a crash (R29)", func() {
		other, err := reviewsandbox.Start(context.Background(), reviewsandbox.Docker{}, images, &reviewsandbox.StandIn{PlanUsed: "0.1"})
		Expect(err).NotTo(HaveOccurred())
		_, err = other.Open(context.Background(), reviewrun.Plain)
		Expect(err).NotTo(HaveOccurred())
		Expect(reviewsandbox.Docker{}.Sweep(context.Background())).To(Succeed())
		Expect(containers()).To(BeEmpty())
		Expect(dockerSays("network", "ls", "--quiet", "--filter", "label=coach-review-study")).To(BeEmpty())
	})
})
