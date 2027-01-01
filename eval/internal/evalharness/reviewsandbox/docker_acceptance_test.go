package reviewsandbox_test

import (
	"context"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
)

var _ = Describe("A Docker that takes calls and never answers", func() {
	It("holds the runner for a limited time only (R29)", func() {
		stuck := filepath.Join(GinkgoT().TempDir(), "docker")
		Expect(os.WriteFile(stuck, []byte("#!/bin/sh\nsleep 60 &\nwait\n"), 0o700)).To(Succeed())
		started := time.Now()
		_, err := reviewsandbox.Docker{Program: stuck, Limit: time.Second}.Server(context.Background())
		Expect(err).To(MatchError(ContainSubstring("did not answer")))
		Expect(time.Since(started)).To(BeNumerically("<", 15*time.Second))
	})
})
