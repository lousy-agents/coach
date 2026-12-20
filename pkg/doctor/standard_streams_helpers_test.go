package doctor_test

import (
	"io"
	"os"

	. "github.com/onsi/gomega"
)

// captureStandardStreams runs act with stdout and stderr redirected to one pipe and returns what was written.
func captureStandardStreams(act func()) string {
	reader, writer, err := os.Pipe()
	Expect(err).NotTo(HaveOccurred())
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = writer, writer
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()

	act()

	Expect(writer.Close()).To(Succeed())
	written, err := io.ReadAll(reader)
	Expect(err).NotTo(HaveOccurred())
	return string(written)
}
