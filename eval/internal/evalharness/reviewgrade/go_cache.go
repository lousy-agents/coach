package reviewgrade

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os/exec"
)

// warmGo compiles what tests need of Go's standard library, with and without the race detector. No code of a task runs
// while the volume can be written. The file at the end says that it is complete.
const warmGo = `[ -f /go-cache/complete ] && exit 0
export HOME=/tmp GOCACHE=/go-cache/go-build
mkdir /tmp/warm && cd /tmp/warm || exit 1
printf 'module warm\n' > go.mod
printf 'package warm\nimport "testing"\nfunc TestWarm(t *testing.T) {}\n' > warm_test.go
go build std && go build -race std && go test -json . && go test -race -json . && go test -c -o /tmp/warm.test . &&
go tool test2json /tmp/warm.test -test.v=test2json && chmod -R a+rX /go-cache && touch /go-cache/complete`

// WarmGoCache gives the volume with the compiled standard library of an image, and fills it the first time. Without it
// each command compiles that library again, which takes longer than the test.
func WarmGoCache(ctx context.Context, image string) (string, error) {
	volume := fmt.Sprintf("review-grade-go-%x", sha256.Sum256([]byte(image+warmGo)))[:40]
	output, err := exec.CommandContext(ctx, "docker", "run", "--rm", "--pull", "never", "--network", "none", "--cap-drop", "ALL",
		"--mount", "type=volume,source="+volume+",target=/go-cache", "--entrypoint", "sh", image, "-c", warmGo).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("compiling Go's standard library in %s: %w: %s", image, err, output)
	}
	return volume, nil
}
