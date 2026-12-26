package doctor_test

import (
	"context"
	"fmt"
	"io/fs"
	"math"
	"strings"
	"sync/atomic"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// chunkReadFS serves the file at path 64 KiB per Read, counts the reads, and runs onFirstRead at the first.
type chunkReadFS struct {
	fstest.MapFS
	path        string
	reads       *atomic.Int32
	onFirstRead func()
}

func (c chunkReadFS) Open(name string) (fs.File, error) {
	file, err := c.MapFS.Open(name)
	if err != nil || name != c.path {
		return file, err
	}
	return chunkReadFile{File: file, fs: c}, nil
}

type chunkReadFile struct {
	fs.File
	fs chunkReadFS
}

func (f chunkReadFile) Read(p []byte) (int, error) {
	if f.fs.reads.Add(1) == 1 {
		f.fs.onFirstRead()
	}
	return f.File.Read(p[:min(len(p), 64<<10)])
}

var _ = Describe("Reading a large agent file over an FS that reads in parts (CI on PR 1408)", func() {
	When("the context ends while the file is being read", func() {
		It("stops reading within 256 KiB and returns ctx.Err(), instead of reading the rest first", func() {
			ctx, cancel := context.WithCancel(context.Background())
			DeferCleanup(cancel)
			reads := &atomic.Int32{}
			tree := chunkReadFS{MapFS: instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("text\n", (1<<20-64)/5)),
				path: instructionPath, reads: reads, onFirstRead: cancel}

			_, err := doctor.Run(ctx, doctor.Input{FS: tree})

			Expect(err).To(MatchError(context.Canceled))
			Expect(reads.Load()).To(BeNumerically("<=", 6), "a 1 MiB file takes 16 or more reads of up to 64 KiB; a look comes after the first 256 KiB")
		})
	})
})

// statLyingFS reports size as the size of every file it serves, whatever the file holds, as an archive/zip FS does
// for an entry whose header claims a size of its own.
type statLyingFS struct {
	fstest.MapFS
	size int64
}

func (s statLyingFS) Open(name string) (fs.File, error) {
	file, err := s.MapFS.Open(name)
	if err != nil {
		return file, err
	}
	return statLyingFile{File: file, size: s.size}, nil
}

type statLyingFile struct {
	fs.File
	size int64
}

func (f statLyingFile) Stat() (fs.FileInfo, error) {
	info, err := f.File.Stat()
	if err != nil {
		return nil, err
	}
	return lyingInfo{FileInfo: info, size: f.size}, nil
}

type lyingInfo struct {
	fs.FileInfo
	size int64
}

func (i lyingInfo) Size() int64 { return i.size }

// badCountFS serves the file at path with a Read that returns count, a count outside the buffer it was given.
type badCountFS struct {
	fstest.MapFS
	path  string
	count func(len int) int
}

func (b badCountFS) Open(name string) (fs.File, error) {
	file, err := b.MapFS.Open(name)
	if err != nil || name != b.path {
		return file, err
	}
	return badCountFile{File: file, count: b.count}, nil
}

type badCountFile struct {
	fs.File
	count func(len int) int
}

func (f badCountFile) Read(p []byte) (int, error) {
	if _, err := f.File.Read(p); err != nil {
		return 0, err
	}
	return f.count(len(p)), nil
}

var _ = Describe("A file whose Stat gets its size wrong (review round 5, R5-M1)", func() {
	It("reads a file whose Stat claims the largest size there is, instead of failing the run", func() {
		tree := statLyingFS{MapFS: instructionTree("---\napplyTo: src\n---\n"), size: math.MaxInt64}

		report, err := doctor.Run(context.Background(), doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(report.Facts.ApplyTo).To(Equal(patterns(instructionPath, "src")))
	})

	It("allocates for what small files hold, not for the 1 MiB each Stat claims", Serial, func() {
		files := fstest.MapFS{}
		for i := range 1000 {
			files[fmt.Sprintf(".github/instructions/s%04d.instructions.md", i)] = &fstest.MapFile{Data: []byte("---\napplyTo: src\n---\n")}
		}
		tree := statLyingFS{MapFS: files, size: 1 << 20}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 96<<20), "64 KiB each allocates about 65 MiB; 128 KiB each, 131 MiB; trusting each claim, 1 GiB (review round 6, R6-L4)")
	})

	It("grows toward a claimed size no faster than the file delivers bytes, so files that claim 64 MiB cost little", Serial, func() {
		files := fstest.MapFS{}
		for i := range 20 {
			files[fmt.Sprintf(".github/instructions/m%02d.instructions.md", i)] = &fstest.MapFile{Data: []byte("---\napplyTo: src\n---\n" + strings.Repeat("text\n", 100<<10/5))}
		}
		tree := statLyingFS{MapFS: files, size: 64 << 20}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 64 << 20}}) })

		Expect(used).To(BeNumerically("<", 24<<20), "growing 8 times over allocates about 12 MiB; 32 times, 41 MiB; to each claim at once, 1.3 GiB (R6-L4)")
	})

	It("reads a file of exactly 4 MiB, whose Stat is honest, with no copy to read its end (review round 6, R6-L1)", Serial, func() {
		tree := instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("a", 4<<20-21))

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxFileBytes: 4 << 20}}) })

		Expect(used).To(BeNumerically("<", 6<<20), "a buffer one byte short is copied whole once more to read the end")
	})

	It("reads 200 files of exactly 64 KiB, whose Stat is honest, each into one buffer of its size (review round 6)", Serial, func() {
		files := fstest.MapFS{}
		for i := range 200 {
			files[fmt.Sprintf(".github/instructions/e%03d.instructions.md", i)] = &fstest.MapFile{Data: []byte("---\napplyTo: src\n---\n" + strings.Repeat("a", 64<<10-21))}
		}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: files}) })

		Expect(used).To(BeNumerically("<", 19<<20), "one buffer of 64 KiB and a byte each allocates about 13 MiB; a buffer a byte short, then a copy, 26 MiB")
	})

	It("grows a read of a file whose Stat gives no size no further than max_file_bytes and a byte (R6-L2)", Serial, func() {
		tree := statLyingFS{MapFS: instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("a", 1<<20-21)), size: 0}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 7<<19), "doubling past the limit allocates 4 MiB to read one byte more")
	})

	It("never grows a read past max_file_bytes for a file that claims more", Serial, func() {
		tree := statLyingFS{MapFS: instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("text\n", 2<<20/5)), size: 1 << 30}

		used := allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })

		Expect(used).To(BeNumerically("<", 3<<20), "a 1 MiB limit reads at most 1 MiB and a byte; growing past it allocates 4.6 MiB")
	})
})

var _ = Describe("A file whose Read returns a count outside its buffer (review round 5, R5-L1)", func() {
	DescribeTable("gives an unreadable-file notice, as for any read error, and keeps the run going",
		func(count func(len int) int) {
			tree := badCountFS{MapFS: instructionTree("---\napplyTo: src\n---\n" + strings.Repeat("text\n", 100<<10)),
				path: instructionPath, count: count}

			report, err := doctor.Run(context.Background(), doctor.Input{FS: tree})

			Expect(err).NotTo(HaveOccurred())
			Expect(report.Facts.ApplyTo).To(BeEmpty())
			Expect(report.Notices).To(ContainElement(notice(doctor.NoticeUnreadableFile, instructionPath, true, reason(doctor.ReasonOther))))
		},
		Entry("more bytes than the buffer holds", func(len int) int { return len + 1 }),
		Entry("a negative count", func(int) int { return -1 }),
	)
})
