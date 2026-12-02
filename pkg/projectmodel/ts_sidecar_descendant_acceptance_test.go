//go:build unix

package projectmodel_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// The Node sidecar starts a native compiler process that inherits its stdout. A timeout that kills only the sidecar then
// leaves the pipe open, and the call, which reads to the end of the pipe, stays blocked until that process exits (#1109).
var _ = Describe("the TypeScript sidecar client keeps its deadline when a descendant of the sidecar holds the sidecar's stdout (#1109)", func() {
	const grace = time.Second
	const timeout = 300 * time.Millisecond

	optsWithDescendant := func(mode string) (projectmodel.TSSidecarOptions, string) {
		pidFile := filepath.Join(GinkgoT().TempDir(), "descendant.pid")
		opts := sidecarOptsWithMode(mode)
		opts.Args = append(opts.Args, "--pid-file="+pidFile)
		opts.Timeout = timeout
		return opts, pidFile
	}

	descendantGone := func(pidFile string) bool {
		data, err := os.ReadFile(pidFile)
		if err != nil {
			return false
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			return false
		}
		return syscall.Kill(pid, 0) == syscall.ESRCH
	}

	killRecordedProcess := func(pidFile string) {
		data, err := os.ReadFile(pidFile)
		if err != nil {
			return
		}
		if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}

	When("the sidecar hangs past the timeout", func() {
		It("reports the timeout within the timeout plus a bounded grace, and leaves no descendant running", func() {
			opts, pidFile := optsWithDescendant("hang_with_descendant")

			start := time.Now()
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), tsSidecarSnapshot(), testMeta(), opts)
			elapsed := time.Since(start)

			Expect(err).NotTo(HaveOccurred())
			Expect(elapsed).To(BeNumerically("<", timeout+grace), "the call outlived its deadline: a descendant holds the sidecar's stdout")
			diag, found := diagnosticWithCode(model.Coverage.Diagnostics, projectmodel.DiagBackendUnavailable)
			Expect(found).To(BeTrue(), "diagnostics: %+v", model.Coverage.Diagnostics)
			Expect(diag.Message).To(ContainSubstring("timed out"))
			Eventually(func() bool { return descendantGone(pidFile) }, 2*time.Second, 50*time.Millisecond).Should(BeTrue(), "the descendant outlived the call")
		})
	})

	When("a descendant of the sidecar has left its process group, so killing the group does not end it", func() {
		It("still returns within the bound, because the call stops reading the pipe", func() {
			opts, pidFile := optsWithDescendant("hang_with_detached_descendant")
			DeferCleanup(func() { killRecordedProcess(pidFile) })

			start := time.Now()
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), tsSidecarSnapshot(), testMeta(), opts)
			elapsed := time.Since(start)

			Expect(err).NotTo(HaveOccurred())
			Expect(elapsed).To(BeNumerically("<", timeout+2*grace), "the call waited for a descendant outside the sidecar's process group")
			diag, found := diagnosticWithCode(model.Coverage.Diagnostics, projectmodel.DiagBackendUnavailable)
			Expect(found).To(BeTrue(), "diagnostics: %+v", model.Coverage.Diagnostics)
			Expect(diag.Message).To(ContainSubstring("timed out"))
		})
	})

	When("the caller cancels the context while a descendant holds the stdout", func() {
		It("returns promptly and says it was canceled", func() {
			opts, _ := optsWithDescendant("hang_with_descendant")
			opts.Timeout = 0
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(200*time.Millisecond, cancel)

			start := time.Now()
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(ctx, tsSidecarSnapshot(), testMeta(), opts)
			elapsed := time.Since(start)

			Expect(err).NotTo(HaveOccurred())
			Expect(elapsed).To(BeNumerically("<", 200*time.Millisecond+grace))
			diag, _ := diagnosticWithCode(model.Coverage.Diagnostics, projectmodel.DiagBackendUnavailable)
			Expect(diag.Message).To(ContainSubstring("canceled"))
		})
	})

	When("the sidecar writes more than the response budget while a descendant holds the stdout", func() {
		It("fails with the oversized-output message inside the same bound", func() {
			opts, pidFile := optsWithDescendant("oversized_with_descendant")
			opts.Timeout = 10 * time.Second

			start := time.Now()
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), tsSidecarSnapshot(), testMeta(), opts)
			elapsed := time.Since(start)

			Expect(err).NotTo(HaveOccurred())
			Expect(elapsed).To(BeNumerically("<", 3*time.Second))
			diag, found := diagnosticWithCode(model.Coverage.Diagnostics, projectmodel.DiagBackendUnavailable)
			Expect(found).To(BeTrue(), "diagnostics: %+v", model.Coverage.Diagnostics)
			Expect(diag.Message).To(ContainSubstring("exceeded"))
			Eventually(func() bool { return descendantGone(pidFile) }, 2*time.Second, 50*time.Millisecond).Should(BeTrue(), "the descendant outlived the call")
		})
	})

	When("the sidecar answers and exits normally", func() {
		It("is not delayed or changed", func() {
			opts := sidecarOptsWithMode("happy")

			start := time.Now()
			model, err := projectmodel.BuildTypeScriptModelViaSidecar(context.Background(), tsSidecarSnapshot(), testMeta(), opts)
			elapsed := time.Since(start)

			Expect(err).NotTo(HaveOccurred())
			Expect(model.Coverage.Complete).To(BeTrue())
			Expect(elapsed).To(BeNumerically("<", 2*time.Second))
		})
	})
})
