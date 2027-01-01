// Package jobsfile reads jobs from disk.
package jobsfile

import (
	"errors"
	"fmt"
	"os"

	"example.com/nightshift/internal/domain"
)

// Load reads and checks the whole file before it returns any job.
func Load(path string) (jobs []domain.Job, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	jobs, err = domain.ParseJobs(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return jobs, nil
}
