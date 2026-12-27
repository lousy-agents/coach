package latency_test

import (
	"fmt"
	"io/fs"
	"testing"
)

// The benchmarks time the calls that have a budget, as text that benchstat compares: mise run doctor-bench.

func benchmarkOnDisk(b *testing.B, r *repository, c call) {
	b.Helper()
	dir := b.TempDir()
	if err := r.writeTo(dir); err != nil {
		b.Fatal(err)
	}
	benchmark(b, c.timedOnDisk(dir))
}

func benchmark(b *testing.B, call func() error) {
	b.Helper()
	b.ReportAllocs()
	for b.Loop() {
		if err := call(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPendingEdit(b *testing.B) {
	repository := madeRepository(mediumRepository)
	for _, file := range editedFiles {
		before, err := fs.ReadFile(repository.files, file.path)
		if err != nil {
			b.Fatal(err)
		}
		b.Run("file="+file.kind, func(b *testing.B) {
			benchmarkOnDisk(b, repository, pendingEdit(file.path, string(before)+file.added))
		})
	}
}

func BenchmarkChangedFile(b *testing.B) {
	repository := madeRepository(mediumRepository)
	for _, file := range editedFiles {
		b.Run("file="+file.kind, func(b *testing.B) { benchmarkOnDisk(b, repository, changedFile(file.path)) })
	}
}

func BenchmarkFullScan(b *testing.B) {
	for _, entries := range []int{smallRepository, mediumRepository, largeRepository} {
		b.Run(fmt.Sprintf("entries=%d", entries), func(b *testing.B) { benchmarkOnDisk(b, madeRepository(entries), fullScan) })
	}
	b.Run("entries=5000,claude-md=300", func(b *testing.B) { benchmarkOnDisk(b, linkedRepository(), fullScan) })
	b.Run("entries=5000,in=memory", func(b *testing.B) {
		repository, err := madeRepository(mediumRepository).inMemory()
		if err != nil {
			b.Fatal(err)
		}
		benchmark(b, call(fullScan).timedOn(repository))
	})
}
