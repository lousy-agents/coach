package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeReleaseDownload writes a release's files where the script asks for them.
const fakeReleaseDownload = `#!/bin/sh
[ "$1 $2 $3 $4 $5" = "release download v1.2.3 --repo lousy-agents/coach" ] || exit 9
[ -z "$FAKE_NO_RELEASE" ] || exit 1
echo archive > "$7/coach_linux_x86_64.tar.gz"
echo sums > "$7/checksums.txt"
echo bundle > "$7/checksums.txt.bundle"
`

// fakeSignatureCheck accepts one signer, and fails for every other as cosign does.
const fakeSignatureCheck = `#!/bin/sh
printf '%s\n' "$@" > "$FAKE_COSIGN_LOG"
while [ "$#" -gt 1 ]; do
  [ "$1" != --certificate-identity ] || identity="$2"
  shift
done
[ "$(cat "$1")" = sums ] || exit 9
[ "$identity" = "$FAKE_SIGNER" ]
`

var _ = Describe("downloading a release's archives to pack them for npm (#1533)", func() {
	const signer = "https://github.com/lousy-agents/coach/.github/workflows/release.yml@refs/tags/v1.2.3"

	var root, folder string

	BeforeEach(func() {
		root = GinkgoT().TempDir()
		folder = filepath.Join(root, "made", "archives")
		Expect(os.MkdirAll(filepath.Join(root, "bin"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "bin", "gh"), []byte(fakeReleaseDownload), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(root, "bin", "cosign"), []byte(fakeSignatureCheck), 0o755)).To(Succeed())
	})

	download := func(environment ...string) (string, error) {
		command := exec.Command("../../.github/scripts/fetch-release-archives.sh", "v1.2.3", folder)
		command.Env = append([]string{
			"PATH=" + filepath.Join(root, "bin") + ":" + os.Getenv("PATH"),
			"GITHUB_REPOSITORY=lousy-agents/coach",
			"FAKE_COSIGN_LOG=" + filepath.Join(root, "cosign.log"),
			"TMPDIR=" + root,
		}, environment...)
		output, err := command.CombinedOutput()
		return string(output), err
	}

	It("hands over the files when the release workflow signed the checksums for this tag", func() {
		output, err := download("FAKE_SIGNER=" + signer)

		Expect(err).NotTo(HaveOccurred(), output)
		Expect(filepath.Join(folder, "checksums.txt")).To(BeARegularFile())
		Expect(filepath.Join(folder, "coach_linux_x86_64.tar.gz")).To(BeARegularFile())
		arguments, err := os.ReadFile(filepath.Join(root, "cosign.log"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(arguments)).To(ContainSubstring("--certificate-oidc-issuer\nhttps://token.actions.githubusercontent.com\n"))
	})

	DescribeTable("hands over nothing, so nothing can be packed",
		func(message string, environment ...string) {
			output, err := download(environment...)

			Expect(err).To(HaveOccurred())
			Expect(output).To(ContainSubstring(message))
			Expect(folder).NotTo(BeADirectory())
		},
		Entry("when another tag's run signed the checksums", "cosign could not confirm that the release workflow signed checksums.txt for v1.2.3. Its reason is above",
			"FAKE_SIGNER=https://github.com/lousy-agents/coach/.github/workflows/release.yml@refs/tags/v1.2.2"),
		Entry("when another workflow signed the checksums", "cosign could not confirm that the release workflow signed checksums.txt for v1.2.3. Its reason is above",
			"FAKE_SIGNER=https://github.com/lousy-agents/coach/.github/workflows/ci.yml@refs/tags/v1.2.3"),
		Entry("when the release can't be downloaded", "could not download the release v1.2.3",
			"FAKE_SIGNER="+signer, "FAKE_NO_RELEASE=1"),
	)
})
