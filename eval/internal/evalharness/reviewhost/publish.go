package reviewhost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// status tells people who cannot see this computer how far the run is. It holds counts and fixed texts, and nothing
// that a step, an agent or the system said.
type status struct {
	SchemaVersion string    `json:"schema_version"`
	RunID         string    `json:"run_id"`
	State         string    `json:"state"`
	Reasons       []string  `json:"reasons"`
	Blocks        int       `json:"blocks"`
	Finished      int       `json:"finished"`
	Failed        int       `json:"failed"`
	UpdatedAt     time.Time `json:"updated_at"`
	StudyCommit   string    `json:"study_commit"`
	Protocol      *frozen   `json:"protocol"`
	PilotBudget   budgetUse `json:"pilot_budget"`
	Used          usedSoFar `json:"used_under_permission"`
}

// usedSoFar is what this run and earlier ones took of the permission. The size of the sample follows from the rest.
type usedSoFar struct {
	Trials   int     `json:"trials"`
	Tokens   int64   `json:"tokens"`
	RunHours float64 `json:"run_hours"`
}

// blockList lists every try at every block of a phase and every file it left.
type blockList struct {
	SchemaVersion string         `json:"schema_version"`
	RunID         string         `json:"run_id"`
	Phase         string         `json:"phase"`
	RecordsSHA256 string         `json:"records_sha256"`
	Files         []listedFile   `json:"files"`
	HeldBack      map[string]int `json:"held_back"`
	Blocks        []listedBlock  `json:"blocks"`
}

type listedFile struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}

type listedBlock struct {
	BlockID  string    `json:"block_id"`
	Status   string    `json:"status"`
	Attempts []attempt `json:"attempts"`
}

// publishSurely tries for some minutes, for the moments after which nobody would try again.
func (s *session) publishSurely(ctx context.Context, report status) error {
	var err error
	for wait := time.Minute; wait <= 8*time.Minute; wait *= 2 {
		if err = s.publish(ctx, report); err == nil {
			return nil
		}
		if sleepErr := s.Sleep(ctx, wait); sleepErr != nil {
			return errors.Join(err, sleepErr)
		}
	}
	return err
}

// publish pushes the status, the lists of blocks and every record so far, so that nothing is lost with this computer.
// Nobody may look at results by arm before the last block (the protocol's stopping rule).
func (s *session) publish(ctx context.Context, report status) error {
	s.publishing.Lock()
	defer s.publishing.Unlock()
	files, pilot, err := s.outgoing(report)
	if err == nil {
		if err = s.push(ctx, files); err != nil && ctx.Err() == nil {
			// Everything in the clone can be made again, and a damaged one would stop every later push.
			if err = os.RemoveAll(s.Home.resultsClone(s.study())); err == nil {
				err = s.push(ctx, files)
			}
		}
	}
	if err != nil {
		return fmt.Errorf("the push to %s failed: %w", s.study().Results, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.PilotPushed != pilot {
		s.state.PilotPushed = pilot
		return s.save()
	}
	return nil
}

// outgoing makes the files beside the records, and scans them like a record.
func (s *session) outgoing(report status) (files map[string][]byte, pilot string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	report.SchemaVersion, report.RunID, report.UpdatedAt = "1", s.state.RunID, s.Now().UTC()
	report.StudyCommit, report.Protocol, report.PilotBudget = s.state.Commit, s.state.Frozen, s.state.PilotBudget
	report.Used.Trials, report.Used.Tokens = s.spent()
	report.Used.RunHours = s.Permission.Caps.RunHours - s.hoursLeft(report.UpdatedAt).Hours()
	files = map[string][]byte{}
	documents := map[string]any{"status.json": report}
	for _, phase := range []string{phasePilot, phaseConfirmatory, phaseLabelling} {
		if len(s.state.Blocks[phase]) == 0 {
			continue
		}
		list, err := s.list(phase)
		if err != nil {
			return nil, "", err
		}
		if phase == phasePilot {
			pilot = list.RecordsSHA256
		}
		documents[phase+"-blocks.json"] = list
	}
	for name, document := range documents {
		if files[name], err = encodeJSON(document); err != nil {
			return nil, "", err
		}
		hits, err := s.store(phasePilot).Scan(files[name])
		if err != nil {
			return nil, "", err
		}
		if len(hits) > 0 {
			return nil, "", fmt.Errorf("%s holds private data at %s (%s)", name, hits[0].Path, hits[0].Kind)
		}
	}
	return files, pilot, nil
}

// list needs s.mu. The hash of all records is that of the lines "<sha256>  <name>", as sha256sum prints them.
func (s *session) list(phase string) (blockList, error) {
	list := blockList{SchemaVersion: "1", RunID: s.state.RunID, Phase: phase, Files: []listedFile{}, HeldBack: map[string]int{}}
	entries, err := os.ReadDir(s.Home.path("records", phase))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return blockList{}, err
	}
	var lines strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(s.Home.path("records", phase, entry.Name()))
		if err != nil {
			return blockList{}, err
		}
		file := listedFile{Name: entry.Name(), SHA256: reviewrecords.SHA256(data)}
		list.Files = append(list.Files, file)
		_, _ = fmt.Fprintf(&lines, "%s  %s\n", file.SHA256, file.Name)
		if strings.HasSuffix(entry.Name(), ".held.json") {
			list.HeldBack[strings.Split(entry.Name(), ".")[1]]++
		}
	}
	list.RecordsSHA256 = reviewrecords.SHA256([]byte(lines.String()))
	for _, id := range sortedKeys(s.state.Blocks[phase]) {
		attempts := s.state.Blocks[phase][id]
		list.Blocks = append(list.Blocks, listedBlock{BlockID: id, Status: blockStatus(attempts), Attempts: attempts})
	}
	return list, nil
}

// push makes the results branch hold the files, on top of whatever it has.
func (s *session) push(ctx context.Context, files map[string][]byte) error {
	clone, remote := s.Home.resultsClone(s.study()), s.Remotes.Results
	if err := freshClone(ctx, clone, remote, s.study().Results); err != nil {
		return err
	}
	target := filepath.Join(clone, filepath.FromSlash(s.study().Records))
	for name, data := range files {
		if err := replaceFile(filepath.Join(target, name), data); err != nil {
			return err
		}
	}
	for _, phase := range []string{phasePilot, phaseConfirmatory, phaseLabelling} {
		if _, listed := files[phase+"-blocks.json"]; !listed {
			if err := os.RemoveAll(filepath.Join(target, phase+"-blocks.json")); err != nil {
				return err
			}
		}
		if err := mirror(s.Home.path("records", phase), filepath.Join(target, phase)); err != nil {
			return err
		}
	}
	if _, err := gitOutput(ctx, clone, "add", "--all", "--", s.study().Records); err != nil {
		return err
	}
	if _, err := gitOutput(ctx, clone, "diff", "--cached", "--quiet"); err != nil {
		if _, err := gitOutput(ctx, clone, "commit", "--quiet", "--message", "Review study: records and status"); err != nil {
			return err
		}
	}
	_, err := gitOutput(ctx, clone, "push", "--quiet", remote, "HEAD:refs/heads/"+s.study().Results)
	return err
}

// freshClone leaves an own repository on the newest commit of the results branch, or on none if there is no branch
// yet. The commits have a neutral author, because the owner's name and address are nobody's business here.
func freshClone(ctx context.Context, clone, remote, branch string) error {
	if err := os.MkdirAll(clone, 0o700); err != nil {
		return err
	}
	setup := [][]string{
		{"init", "--quiet", "--initial-branch=results"},
		{"config", "user.name", "review study runner"}, {"config", "user.email", "review-study@localhost"},
		{"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", "/dev/null"}, {"config", "core.autocrlf", "false"},
	}
	for _, args := range setup {
		if _, err := gitOutput(ctx, clone, args...); err != nil {
			return err
		}
	}
	there, err := gitOutput(ctx, clone, "ls-remote", remote, "refs/heads/"+branch)
	if err != nil {
		return err
	}
	if strings.TrimSpace(there) == "" {
		return nil
	}
	if _, err := gitOutput(ctx, clone, "fetch", "--quiet", "--no-tags", remote, "+refs/heads/"+branch+":refs/remotes/results"); err != nil {
		return err
	}
	_, err = gitOutput(ctx, clone, "reset", "--quiet", "--hard", "refs/remotes/results")
	return err
}

// mirror makes target hold exactly the files of dir, and none when this run has no such directory: an earlier run's
// files beside this one's would be read as one run.
func mirror(dir, target string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return err
		}
		if err := replaceFile(filepath.Join(target, entry.Name()), data); err != nil {
			return err
		}
	}
	return nil
}

func encodeJSON(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(value)
	return buffer.Bytes(), err
}

// tryPush asks the remote whether it would take a push, and sends nothing.
func tryPush(ctx context.Context, clone, remote, branch string) error {
	if err := os.RemoveAll(clone); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(clone) }()
	if err := freshClone(ctx, clone, remote, branch); err != nil {
		return err
	}
	if _, err := gitOutput(ctx, clone, "commit", "--quiet", "--allow-empty", "--message", "Check"); err != nil {
		return err
	}
	_, err := gitOutput(ctx, clone, "push", "--quiet", "--dry-run", remote, "HEAD:refs/heads/"+branch)
	return err
}
