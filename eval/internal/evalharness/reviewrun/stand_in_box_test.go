package reviewrun_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// visit is what one agent process could see, as its box recorded it.
type visit struct {
	kind   reviewrun.Kind
	args   []string
	token  string
	prompt string
	files  map[string]string
	resume string
}

func (v visit) role() string {
	for text, role := range map[string]string{"REVIEW": "review", "ACT": "act", "TOOL": "review_and_act"} {
		if strings.HasPrefix(v.prompt, text) {
			return role
		}
	}
	return "author"
}

// agent plays Claude Code in a box: it may change the box's files, and writes its event stream.
type agent func(ctx context.Context, v visit, b *standInBox, events io.Writer) (reviewrun.ExitCode, error)

// standInSandbox gives out boxes whose files are in memory. Its programs do what the image's do, as far as the block
// can tell.
type standInSandbox struct {
	agent  agent
	visits []visit
	// spoil changes a box after it was filled, before the block inspects it.
	spoil func(role string, b *standInBox)
	// refuse makes the image's own box check fail for this kind.
	refuse reviewrun.Kind
	opened int
	closed int
}

type standInBox struct {
	sandbox *standInSandbox
	kind    reviewrun.Kind
	files   map[string]string
}

func (s *standInSandbox) Open(_ context.Context, kind reviewrun.Kind) (reviewrun.Box, error) {
	s.opened++
	return &standInBox{sandbox: s, kind: kind, files: map[string]string{}}, nil
}

func (b *standInBox) Close() error { b.sandbox.closed++; return nil }

func (b *standInBox) Put(_ context.Context, dir string, archive []byte) error {
	reader := tar.NewReader(bytes.NewReader(archive))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag == tar.TypeReg {
			data, err := io.ReadAll(reader)
			if err != nil {
				return err
			}
			b.files[path.Join(dir, header.Name)] = string(data)
		}
	}
}

func (b *standInBox) Get(_ context.Context, dir string) ([]byte, error) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, name := range b.under(dir) {
		data := b.files[name]
		header := &tar.Header{Name: strings.TrimPrefix(name, dir+"/"), Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg}
		if err := writer.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := writer.Write([]byte(data)); err != nil {
			return nil, err
		}
	}
	err := writer.Close()
	if len(b.under(dir)) == 0 {
		return nil, fs.ErrNotExist
	}
	return archive.Bytes(), err
}

func (b *standInBox) under(dir string) []string {
	var names []string
	for name := range b.files {
		if strings.HasPrefix(name, dir+"/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func (b *standInBox) Exec(ctx context.Context, command reviewrun.Command) (reviewrun.ExitCode, error) {
	ok := reviewrun.ExitCode{Known: true}
	switch command.Args[0] {
	case "git":
		fmt.Fprintln(command.Stdout, "base-commit")
	case "tree-state":
		state := ""
		for _, name := range b.under("/work/repo") {
			if !strings.Contains(name, "/.git/") {
				state += name + "\x00" + b.files[name] + "\x00"
			}
		}
		fmt.Fprintf(command.Stdout, "%x\ndiff against %s\n", sha256.Sum256([]byte(state)), command.Args[1])
	case "reviewer-copy":
		for _, name := range b.under("/work/repo") {
			if strings.HasPrefix(name, "/work/repo/.lousy-agents/") || strings.HasPrefix(name, "/work/repo/.git/") {
				delete(b.files, name)
			}
		}
	case "check-box":
		if b.sandbox.refuse != "" && b.kind == b.sandbox.refuse {
			return reviewrun.ExitCode{Code: 1, Known: true}, nil
		}
		if b.sandbox.spoil != nil {
			b.sandbox.spoil(command.Args[2], b)
		}
	case "prepare-workspace":
	case "agent-run":
		return b.runAgent(ctx, command)
	default:
		return ok, fmt.Errorf("the image has no program %q", command.Args[0])
	}
	return ok, nil
}

func (b *standInBox) runAgent(ctx context.Context, command reviewrun.Command) (reviewrun.ExitCode, error) {
	input, err := io.ReadAll(command.Stdin)
	if err != nil {
		return reviewrun.ExitCode{}, err
	}
	token, prompt, _ := strings.Cut(string(input), "\n")
	v := visit{kind: b.kind, args: command.Args, token: token, prompt: prompt, files: map[string]string{}}
	for name, data := range b.files {
		v.files[name] = data
	}
	if i := slices.Index(command.Args, "--resume"); i >= 0 {
		v.resume = command.Args[i+1]
	}
	b.sandbox.visits = append(b.sandbox.visits, v)
	return b.sandbox.agent(ctx, v, b, command.Stdout)
}
