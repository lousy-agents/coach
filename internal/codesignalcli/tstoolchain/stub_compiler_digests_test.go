package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/compilerstubs"
	"strings"
	"testing"
)

func splitPackageKey(key string) (name, version string) {
	at := strings.LastIndex(key, "@")
	return key[:at], key[at+1:]
}

// A stub that changes without its record being regenerated is not the stub the build for specs accepts, so the specs that
// install it fail; this is where the record is held to the stubs that the specs write.
func TestTheRecordedStubsAreTheStubsThatSpecsInstall(t *testing.T) {
	for key, recorded := range stubCompilerDigests {
		name, version := splitPackageKey(key)
		var stub string
		if name == "typescript" {
			stub = compilerstubs.CompilerDigest(version)
		} else {
			stub = compilerstubs.NativeDigest(name, version)
		}
		if len(recorded) == 0 || recorded[0] != stub {
			t.Errorf("%s: the recorded stub is %v, want %s from tstestutil; regenerate with go run ./internal/tstestutil/compilerdigestgen -write-stubs", key, recorded, stub)
		}
	}
}

func TestEveryPublishedPackageHasItsStubRecorded(t *testing.T) {
	for key := range publishedCompilerDigests {
		if len(stubCompilerDigests[key]) == 0 {
			t.Errorf("%s has no stub recorded", key)
		}
	}
}
