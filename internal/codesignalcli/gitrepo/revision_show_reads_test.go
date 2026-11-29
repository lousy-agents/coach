package gitrepo

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
)

// Show is the reader answering as the bounded `git show` of one file answered: callers print the message of
// that read, and the kind of the bound is what they classify the failure by.

func showReaderOver(t *testing.T, build func(ctx context.Context, dir string, args ...string) *exec.Cmd, wall time.Duration, object int64) (reader *RevisionFileReader, revision string) {
	t.Helper()
	dir := gitfixture.Init(t)
	gitfixture.CommitFile(t, dir, "small.txt", "tiny\n")
	revision = gitfixture.CommitFile(t, dir, "large.txt", "larger than the limit\n")
	reader, err := NewRevisionFileReaderThrough(build, wall, object, dir, revision)
	if err != nil {
		t.Fatalf("NewRevisionFileReaderThrough: %v", err)
	}
	t.Cleanup(reader.Close)
	return reader, revision
}

func TestShowReportsAFileOverTheLimitAsGitShowDidAndReadsOnPastIt(t *testing.T) {
	reader, _ := showReaderOver(t, ReadCommandContext, time.Minute, 8)

	_, tooLarge := reader.Show("large.txt")
	content, afterErr := reader.Show("small.txt")

	var bound *BoundError
	if !errors.As(tooLarge, &bound) || bound.Kind != BoundStdout {
		t.Fatalf("Show of a file past the limit = %v, want a BoundError of kind BoundStdout", tooLarge)
	}
	if got, want := tooLarge.Error(), "git stdout exceeded 8-byte budget"; got != want {
		t.Errorf("message = %q, want %q: the words of the read it replaces", got, want)
	}
	var objectTooLarge *ObjectTooLargeError
	if errors.As(tooLarge, &objectTooLarge) {
		t.Errorf("Show returned %v, the error of a baseline read, where a read of a revision's file has a bound", tooLarge)
	}
	if afterErr != nil || string(content) != "tiny\n" {
		t.Errorf("the read after it = %q, %v, want the next file's content: the reader is ready for the next request", content, afterErr)
	}
}

func TestShowReportsAGitThatDoesNotAnswerAsGitShowDid(t *testing.T) {
	stalled := func(ctx context.Context, _ string, _ ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "sleep", "120")
	}
	reader, _ := showReaderOver(t, stalled, 100*time.Millisecond, 1<<20)

	_, err := reader.Show("small.txt")

	var bound *BoundError
	if !errors.As(err, &bound) || bound.Kind != BoundTimeout {
		t.Fatalf("Show of a stalled git = %v, want a BoundError of kind BoundTimeout", err)
	}
	if got, want := err.Error(), "git execution timed out after 100ms"; got != want {
		t.Errorf("message = %q, want %q: the words of the read it replaces, without the name of the batch", got, want)
	}
}

func TestShowReturnsAnyOtherFailureAsTheReaderFoundIt(t *testing.T) {
	reader, _ := showReaderOver(t, ReadCommandContext, time.Minute, 1<<20)

	_, err := reader.Show("no-such-file.txt")

	var bound *BoundError
	if err == nil || errors.As(err, &bound) || !strings.Contains(err.Error(), "no-such-file.txt") {
		t.Errorf("Show of a path git does not have = %v, want an error that is not a bound and names the path", err)
	}
}
