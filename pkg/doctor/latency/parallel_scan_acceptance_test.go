package latency_test

import (
	"io/fs"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("each scan of 50,000 entries that the job holds to the budget", func() {
	// The time alone would not show it: a scan that lists one folder at a time stays under the job's limit too.
	DescribeTable("lists several folders at once", func(c timedCall) {
		memory, err := madeRepository(smallRepository).inMemory()
		Expect(err).NotTo(HaveOccurred())
		meeting := &meetingRepository{memoryRepository: memory, met: make(chan struct{})}

		Expect(c.scan.timedOn(meeting)()).To(Succeed())

		Expect(meeting.met).To(BeClosed(), "no listing began while another was under way")
	}, entriesOf(budgetedLargeFullScans()))
})

// meetingRepository holds the listing of the first folder below its root until another one begins, or for heldFor.
type meetingRepository struct {
	*memoryRepository
	mu     sync.Mutex
	listed int
	met    chan struct{}
}

// heldFor is long enough for a busy machine to start another goroutine. Only a scan that lists one folder at a time waits
// for all of it.
const heldFor = 5 * time.Second

func (m *meetingRepository) ReadDir(name string) ([]fs.DirEntry, error) {
	if name != "." {
		m.meet()
	}
	return m.memoryRepository.ReadDir(name)
}

func (m *meetingRepository) meet() {
	m.mu.Lock()
	m.listed++
	nth := m.listed
	m.mu.Unlock()
	switch nth {
	case 1:
		select {
		case <-m.met:
		case <-time.After(heldFor):
			m.mu.Lock()
			m.listed = 2
			m.mu.Unlock()
		}
	case 2:
		close(m.met)
	}
}
