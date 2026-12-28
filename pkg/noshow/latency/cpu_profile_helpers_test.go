package latency_test

import (
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// profileOf runs a call that was too slow again, for half a second, under the CPU profiler, and says where the profile is.
func profileOf(name string, call func() error) string {
	GinkgoHelper()
	if *profiles == "" {
		return ""
	}
	Expect(os.MkdirAll(*profiles, 0o755)).To(Succeed())
	path := filepath.Join(*profiles, strings.Map(asFileName, name)+".pprof")
	file, err := os.Create(path)
	Expect(err).NotTo(HaveOccurred())
	defer file.Close()
	Expect(pprof.StartCPUProfile(file)).To(Succeed())
	defer pprof.StopCPUProfile()
	for start := time.Now(); time.Since(start) < 500*time.Millisecond; {
		Expect(call()).To(Succeed())
	}
	return " Its CPU profile is " + path
}

func asFileName(r rune) rune {
	if strings.ContainsRune(" ,.'/", r) {
		return '-'
	}
	return r
}
