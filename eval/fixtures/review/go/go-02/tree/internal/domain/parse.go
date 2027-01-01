package domain

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// ParseJobs reads one job per line:
//
//	rotate-logs: logrotate --state "/var/lib/my state" /etc/logrotate.conf
//
// Blank lines and lines that start with # are skipped. Single and double quotes
// keep spaces in a word; there are no escapes and no shell.
func ParseJobs(r io.Reader) ([]Job, error) {
	var jobs []Job
	firstLine := make(map[string]int)
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		job, err := parseJob(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if before, dup := firstLine[job.Name]; dup {
			return nil, fmt.Errorf("line %d: job %q is already on line %d", n, job.Name, before)
		}
		firstLine[job.Name] = n
		jobs = append(jobs, job)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, errors.New("no jobs")
	}
	return jobs, nil
}

func parseJob(line string) (Job, error) {
	name, rest, found := strings.Cut(line, ":")
	if !found {
		return Job{}, errors.New(`want "name: program arguments"`)
	}
	words, err := splitWords(rest)
	if err != nil {
		return Job{}, err
	}
	job := Job{Name: strings.TrimSpace(name), Command: words}
	return job, job.Validate()
}

func splitWords(s string) ([]string, error) {
	var (
		words  []string
		word   strings.Builder
		inWord bool
		quote  rune
	)
	for _, r := range s + " " {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(r)
		case r == '"' || r == '\'':
			quote, inWord = r, true
		case !unicode.IsSpace(r):
			word.WriteRune(r)
			inWord = true
		case inWord:
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("quote %c is not closed", quote)
	}
	return words, nil
}
