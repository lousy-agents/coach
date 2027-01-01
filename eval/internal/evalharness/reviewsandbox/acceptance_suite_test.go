package reviewsandbox_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

func TestReviewSandboxAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "eval/internal/evalharness/reviewsandbox acceptance suite")
}

// requireDocker makes a computer without Docker fail these specs, where they would otherwise be skipped.
const requireDocker = "REVIEW_SANDBOX_REQUIRE_DOCKER"

// built finds the images for the sample tasks or builds them, which takes a minute or two and needs the network.
func built() reviewsandbox.Images {
	GinkgoHelper()
	docker := reviewsandbox.Docker{}
	if _, err := docker.Server(context.Background()); err != nil {
		if os.Getenv(requireDocker) != "" {
			Fail("Docker does not answer: " + err.Error())
		}
		Skip("Docker does not answer. Set " + requireDocker + "=1 to make this a failure")
	}
	recipe := reviewsandbox.Recipe{Docker: docker, HookScript: filepath.Join("..", "..", "evalgen", "coach-self-review.sh"), Cache: cacheDir()}
	for _, name := range []string{"go-sample", "ts-sample"} {
		task, err := reviewtasks.Load(filepath.Join("..", "reviewtasks", "testdata", name))
		Expect(err).NotTo(HaveOccurred())
		recipe.Tasks = append(recipe.Tasks, task)
	}
	images, err := recipe.Find(context.Background())
	if errors.Is(err, reviewsandbox.ErrNoImages) {
		images, err = recipe.Build(context.Background(), GinkgoWriter)
	}
	Expect(err).NotTo(HaveOccurred())
	return images
}

func cacheDir() string {
	GinkgoHelper()
	dir, err := os.UserCacheDir()
	Expect(err).NotTo(HaveOccurred())
	return filepath.Join(dir, "coach-review-study-tests")
}
