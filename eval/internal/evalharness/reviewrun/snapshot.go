package reviewrun

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

// snapshot is what the next step of a block continues: the author's tree and session, and what the session has used.
type snapshot struct {
	base      string
	files     []byte
	session   []byte
	sessionID string
	usage     map[string]reviewrecords.Tokens
	lastCall  int
	calls     []reviewrecords.Call
	tree      reviewrecords.Tree
}

var errCredential = errors.New("the login token is in the agent's files")

// save copies the author's work out of its box. A copy with the credential in it is never kept.
func save(ctx context.Context, box Box, token Secret, base string) (snapshot, error) {
	files, err := box.Get(ctx, repositoryDir)
	if err != nil {
		return snapshot{}, err
	}
	session, err := box.Get(ctx, sessionDir)
	if err != nil {
		return snapshot{}, err
	}
	for _, archive := range [][]byte{files, session} {
		if bytes.Contains(archive, []byte(token.Reveal())) {
			return snapshot{}, errCredential
		}
	}
	tree, err := treeState(ctx, box, base, "end")
	return snapshot{base: base, files: files, session: session, tree: tree}, err
}

// built makes the archive an author session starts from, and the search for the answer key that goes with it.
func built(ctx context.Context, task reviewtasks.Task, marker string) ([]byte, reviewtasks.KeySearch, error) {
	fail := func(err error) ([]byte, reviewtasks.KeySearch, error) { return nil, reviewtasks.KeySearch{}, err }
	dir, err := os.MkdirTemp("", "review-task-")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(dir)
	present, err := task.PresentProblems()
	if err != nil {
		return fail(err)
	}
	if err := task.Build(ctx, dir, reviewtasks.Variant{Problems: present}); err != nil {
		return fail(err)
	}
	search, err := reviewtasks.NewKeySearch(task, dir, marker)
	if err != nil {
		return fail(err)
	}
	archive, err := archiveOf(dir)
	return archive, search, err
}

// StartTree is the hash of a task as the author gets it, the one that its records state. The image's tree-state program
// makes the same from the files in the box.
func StartTree(ctx context.Context, task reviewtasks.Task) (string, error) {
	dir, err := os.MkdirTemp("", "review-task-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	present, err := task.PresentProblems()
	if err != nil {
		return "", err
	}
	if err := task.Build(ctx, dir, reviewtasks.Variant{Problems: present}); err != nil {
		return "", err
	}
	git := func(args ...string) ([]byte, error) {
		command := exec.CommandContext(ctx, "git", append([]string{"-c", "core.quotePath=false"}, args...)...)
		command.Dir = dir
		command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull)
		return command.Output()
	}
	// The unfinished work that an author starts with is in no commit and not in the index.
	if _, err := git("add", "--all"); err != nil {
		return "", err
	}
	listing, err := git("ls-files", "--stage")
	return reviewrecords.SHA256(listing), err
}

func archiveOf(dir string) ([]byte, error) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		header := &tar.Header{Name: filepath.ToSlash(relative), Mode: 0o644 | int64(info.Mode().Perm()&0o111), Size: info.Size(), ModTime: info.ModTime()}
		if entry.IsDir() {
			header.Typeflag, header.Size = tar.TypeDir, 0
			return writer.WriteHeader(header)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", relative)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := writer.WriteHeader(header); err != nil {
			return err
		}
		_, err = writer.Write(data)
		return err
	})
	err = errors.Join(err, writer.Close())
	return archive.Bytes(), err
}

// treeState describes the repository's files as they are, untracked ones included, against the task's first commit.
func treeState(ctx context.Context, box Box, base, moment string) (reviewrecords.Tree, error) {
	output, err := script(ctx, box, "tree-state", base)
	if err != nil {
		return reviewrecords.Tree{}, err
	}
	return parseTree(output, moment)
}

func parseTree(text, moment string) (reviewrecords.Tree, error) {
	hash, diff, found := strings.Cut(text, "\n")
	if !found || len(hash) != 64 {
		return reviewrecords.Tree{}, fmt.Errorf("the tree's state at the %s could not be read", moment)
	}
	return reviewrecords.Tree{At: moment, SHA256: hash, Diff: strings.ToValidUTF8(diff, "\uFFFD")}, nil
}

// script runs one of the image's own programs, whose failure is a fault of the harness.
func script(ctx context.Context, box Box, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var output bytes.Buffer
	code, err := box.Exec(ctx, Command{Args: args, Stdout: &output})
	if err == nil && (!code.Known || code.Code != 0) {
		err = fmt.Errorf("exit %d", code.Code)
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", args[0], err)
	}
	return output.String(), nil
}
