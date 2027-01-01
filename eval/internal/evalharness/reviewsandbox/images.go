package reviewsandbox

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

//go:embed image/Dockerfile image/bin
var imageFiles embed.FS

// Images are the study's two images on this computer. Recipe is the hash of everything they are made of, so it is the
// same on every computer; the image IDs are not.
type Images struct {
	Recipe  string
	Agent   Image
	Coach   Image
	HookSHA string
	Arch    string
}

type Image struct {
	Tag string
	// ID is the SHA-256 of the image on this computer.
	ID string
}

// CoachBinarySHA is the pinned executable's hash for this computer's architecture.
func (i Images) CoachBinarySHA() string { return architectures[i.Arch].coachBinary }

// Recipe says what the images are made of.
type Recipe struct {
	Docker Docker
	Tasks  []reviewtasks.Task
	// HookScript is the path of Coach's documented hook script.
	HookScript string
	// Cache keeps downloads between builds.
	Cache string
}

var ErrNoImages = errors.New("the images have not been built")

// Find returns the images when both are there.
func (r Recipe) Find(ctx context.Context) (Images, error) {
	images, err := r.describe(ctx)
	if err != nil {
		return Images{}, err
	}
	for _, image := range []*Image{&images.Agent, &images.Coach} {
		id, err := r.Docker.output(ctx, "image", "inspect", "--format", "{{.Id}}", image.Tag)
		if err != nil {
			return images, ErrNoImages
		}
		image.ID = strings.TrimPrefix(strings.TrimSpace(id), "sha256:")
	}
	return images, nil
}

func (r Recipe) describe(ctx context.Context) (Images, error) {
	arch, err := r.Docker.output(ctx, "version", "--format", "{{.Server.Arch}}")
	if err != nil {
		return Images{}, err
	}
	images, err := r.Hash()
	if err != nil {
		return Images{}, err
	}
	images.Arch = strings.TrimSpace(arch)
	if _, known := architectures[images.Arch]; !known {
		return Images{}, fmt.Errorf("Docker runs on %s, and the study has files for amd64 and arm64 only", images.Arch)
	}
	return images, nil
}

// Hash names the images by what they are made of, without asking Docker.
func (r Recipe) Hash() (Images, error) {
	hookSHA, err := hashFile(r.HookScript)
	if err != nil {
		return Images{}, err
	}
	tasks, err := reviewtasks.HashSet(r.Tasks)
	if err != nil {
		return Images{}, err
	}
	recipe := sha256.New()
	fmt.Fprintln(recipe, architectures, everywhere, hookSHA, tasks)
	err = fs.WalkDir(imageFiles, "image", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := imageFiles.ReadFile(name)
		fmt.Fprintf(recipe, "%s %x\n", name, sha256.Sum256(data))
		return err
	})
	if err != nil {
		return Images{}, err
	}
	hash := hex.EncodeToString(recipe.Sum(nil))
	tag := hash[:16]
	return Images{
		Recipe: hash, HookSHA: hookSHA,
		Agent: Image{Tag: "coach-review-agent:" + tag}, Coach: Image{Tag: "coach-review-coach:" + tag},
	}, nil
}

// Build makes both images. progress gets Docker's own output.
func (r Recipe) Build(ctx context.Context, progress io.Writer) (Images, error) {
	images, err := r.describe(ctx)
	if err != nil {
		return Images{}, err
	}
	dir, err := os.MkdirTemp("", "review-images-")
	if err != nil {
		return Images{}, err
	}
	defer removeAll(dir)
	if err := r.fill(ctx, dir, images.Arch); err != nil {
		return Images{}, err
	}
	for target, tag := range map[string]string{"agent": images.Agent.Tag, "coach": images.Coach.Tag} {
		build := r.Docker.command(ctx, "build", "--target", target, "--tag", tag, dir)
		build.Stdout, build.Stderr = progress, progress
		if err := build.Run(); err != nil {
			return Images{}, fmt.Errorf("building the %s image: %w", target, err)
		}
	}
	return r.Find(ctx)
}

// fill writes the whole build context.
func (r Recipe) fill(ctx context.Context, dir, arch string) error {
	pins := architectures[arch]
	fetched := filepath.Join(dir, "fetched")
	for name, pin := range map[string]pinnedFile{"claude": pins.claude, "jq": pins.jq, "coach": pins.coach} {
		if err := place(ctx, r.Cache, pin, filepath.Join(fetched, name)); err != nil {
			return err
		}
		if err := os.Chmod(filepath.Join(fetched, name), 0o755); err != nil {
			return err
		}
	}
	if hash, err := hashFile(filepath.Join(fetched, "coach")); err != nil || hash != pins.coachBinary {
		return fmt.Errorf("the coach executable has the SHA-256 %s, not the pinned %s: %w", hash, pins.coachBinary, err)
	}
	for _, pin := range append(pins.node, everywhere...) {
		if err := place(ctx, r.Cache, pin, filepath.Join(fetched, "node", "node_modules", pin.into)); err != nil {
			return err
		}
	}
	if err := copyFile(r.HookScript, filepath.Join(fetched, "coach-self-review.sh"), 0o755); err != nil {
		return err
	}
	if err := copyEmbedded(dir); err != nil {
		return err
	}
	return r.fillTasks(ctx, fetched)
}

func copyEmbedded(dir string) error {
	return fs.WalkDir(imageFiles, "image", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := imageFiles.ReadFile(name)
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(dir, strings.TrimPrefix(name, "image/")), strings.NewReader(string(data)), 0o755)
	})
}

// fillTasks adds each task's tree as an agent gets it, for the warm build caches, and the Go modules it needs. The directories are
// numbered, because a task's ID may not be anywhere an agent can read.
func (r Recipe) fillTasks(ctx context.Context, fetched string) error {
	modules := filepath.Join(fetched, "go-mod")
	if err := errors.Join(os.MkdirAll(modules, 0o755), os.MkdirAll(filepath.Join(fetched, "warm"), 0o755)); err != nil {
		return err
	}
	for i, task := range r.Tasks {
		dir := filepath.Join(fetched, "warm", fmt.Sprintf("%02d", i))
		tree := filepath.Join(dir, "tree")
		present, err := task.PresentProblems()
		if err != nil {
			return err
		}
		if err := errors.Join(os.MkdirAll(tree, 0o755), task.Build(ctx, tree, reviewtasks.Variant{Problems: present})); err != nil {
			return err
		}
		if err := os.RemoveAll(filepath.Join(tree, ".git")); err != nil {
			return err
		}
		for name, text := range map[string]string{"name": task.ID, "visible-test": task.VisibleTest} {
			if err := writeFile(filepath.Join(dir, name), strings.NewReader(text), 0o644); err != nil {
				return err
			}
		}
		if _, err := os.Stat(filepath.Join(tree, "go.sum")); err != nil {
			continue
		}
		download := exec.CommandContext(ctx, "go", "mod", "download")
		download.Dir = tree
		download.Env = append(os.Environ(), "GOMODCACHE="+modules, "GOFLAGS=-modcacherw", "GOTOOLCHAIN=local", "GOWORK=off")
		if output, err := download.CombinedOutput(); err != nil {
			return fmt.Errorf("go mod download for %s: %w: %s", task.ID, err, output)
		}
	}
	return nil
}

// removeAll also removes directories that are not writable.
func removeAll(dir string) {
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			_ = os.Chmod(path, 0o755)
		}
		return nil
	})
	_ = os.RemoveAll(dir)
}
