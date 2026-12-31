package evalharness_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalharness"
)

func moduleWithGoMod(requirements string) string {
	directory := GinkgoT().TempDir()
	goMod := "module example.com/eval\n\ngo 1.26.0\n\n" + requirements
	Expect(os.WriteFile(filepath.Join(directory, "go.mod"), []byte(goMod), 0o644)).To(Succeed())
	return directory
}

var _ = Describe("the Gremlins version that a module's go.mod requires", func() {
	It("is the pinned one in eval/go.mod (R2)", func() {
		_, err := evalharness.ResolveGremlins(filepath.Join("..", ".."), nil)

		Expect(err).NotTo(HaveOccurred())
	})

	It("is refused when it is not the pinned one, naming the file, both versions and the command that restores the pin (R2)", func() {
		module := moduleWithGoMod("require github.com/go-gremlins/gremlins v0.5.1\n")

		_, err := evalharness.ResolveGremlins(module, nil)

		Expect(err).To(MatchError(And(
			ContainSubstring(filepath.Join(module, "go.mod")),
			ContainSubstring("requires gremlins v0.5.1"),
			ContainSubstring("the pinned version is "+evalharness.PinnedGremlinsVersion),
			ContainSubstring("go get -tool github.com/go-gremlins/gremlins/cmd/gremlins@"+evalharness.PinnedGremlinsVersion),
			ContainSubstring("go mod edit -go="+evalgen.GoDirective+" && go mod tidy"),
		)))
	})

	It("is refused when go.mod requires no Gremlins at all (R2)", func() {
		module := moduleWithGoMod("")

		_, err := evalharness.ResolveGremlins(module, nil)

		Expect(err).To(MatchError(And(
			ContainSubstring(filepath.Join(module, "go.mod")),
			ContainSubstring("requires no gremlins"),
			ContainSubstring("the pinned version is "+evalharness.PinnedGremlinsVersion),
		)))
	})

	It("says why, when go.mod cannot be read (R2)", func() {
		module := moduleWithGoMod("not a directive\n")

		_, err := evalharness.ResolveGremlins(module, nil)

		Expect(err).To(MatchError(And(
			ContainSubstring(filepath.Join(module, "go.mod")),
			ContainSubstring("unknown directive"),
		)))
	})
})
