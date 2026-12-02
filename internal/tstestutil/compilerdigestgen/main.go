// Command compiler-digests writes, or checks, the table of tree digests of the published TypeScript compiler packages that
// Coach runs a project's own compiler against. The digests come from the registry's tarballs, whose integrity is checked first
// against the lockfile of js/semantics, and never from an installed node_modules.
//
//	go run ./internal/tstestutil/compilerdigestgen -write internal/codesignalcli/tstoolchain/published_compiler_digests.go
//	go run ./internal/tstestutil/compilerdigestgen -check [-all-platforms]
package main

import (
	"bytes"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/lousy-agents/coach/internal/codesignalcli/compilerdigest"
)

const lockfile = "js/semantics/package-lock.json"

type lockPackage struct {
	Version   string `json:"version"`
	Resolved  string `json:"resolved"`
	Integrity string `json:"integrity"`
}

func main() {
	write := flag.String("write", "", "write the table to this Go file")
	writeStubs := flag.String("write-stubs", "", "write the table of the stub and variant digests, which only the stub build accepts, to this Go file")
	check := flag.Bool("check", false, "recompute the digests and fail when the table differs")
	all := flag.Bool("all-platforms", false, "with -check, every platform's native package and not only this one's")
	flag.Parse()
	if err := run(*write, *writeStubs, *check, *all); err != nil {
		fmt.Fprintln(os.Stderr, "compiler-digests:", err)
		os.Exit(1)
	}
}

func run(write, writeStubs string, check, all bool) error {
	packages, err := publishedPackages()
	if err != nil {
		return err
	}
	if check && !all {
		packages = thisPlatformOnly(packages)
	}
	digests := map[string]string{}
	stubs := map[string][]string{}
	for key, pkg := range packages {
		tarball, err := fetchTarball(pkg)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		digest, err := compilerdigest.OfTarball(bytes.NewReader(tarball))
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		digests[key] = digest
		accepted, err := stubDigestsOf(key, tarball)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		stubs[key] = accepted
	}
	if check {
		if err := compareToTable(digests); err != nil {
			return err
		}
		return compareToStubTable(stubs)
	}
	if writeStubs != "" {
		if err := writeStubTable(writeStubs, stubs); err != nil {
			return err
		}
	}
	return writeTable(write, digests)
}

// publishedPackages are the compiler packages the lockfile pins, keyed "<name>@<version>".
func publishedPackages() (map[string]lockPackage, error) {
	data, err := os.ReadFile(lockfile)
	if err != nil {
		return nil, err
	}
	var lock struct {
		Packages map[string]lockPackage `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	found := map[string]lockPackage{}
	for path, pkg := range lock.Packages {
		name, isCompiler := strings.CutPrefix(path, "node_modules/")
		if !isCompiler || (name != "typescript" && !strings.HasPrefix(name, "@typescript/typescript-")) {
			continue
		}
		found[name+"@"+pkg.Version] = pkg
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("%s pins no compiler package", lockfile)
	}
	return found, nil
}

func thisPlatformOnly(packages map[string]lockPackage) map[string]lockPackage {
	native := "@typescript/typescript-" + runtime.GOOS + "-" + npmArch() + "@"
	kept := map[string]lockPackage{}
	for key, pkg := range packages {
		if strings.HasPrefix(key, "typescript@") || strings.HasPrefix(key, native) {
			kept[key] = pkg
		}
	}
	return kept
}

func npmArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	}
	return runtime.GOARCH
}

func fetchTarball(pkg lockPackage) ([]byte, error) {
	client := &http.Client{Timeout: 5 * time.Minute}
	response, err := client.Get(pkg.Resolved)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", pkg.Resolved, response.Status)
	}
	tarball, err := io.ReadAll(io.LimitReader(response.Body, 512<<20))
	if err != nil {
		return nil, err
	}
	if err := verifyIntegrity(tarball, pkg.Integrity); err != nil {
		return nil, err
	}
	return tarball, nil
}

// verifyIntegrity is the check npm makes before it unpacks a tarball: the sha512 the lockfile records.
func verifyIntegrity(tarball []byte, integrity string) error {
	encoded, found := strings.CutPrefix(integrity, "sha512-")
	if !found {
		return fmt.Errorf("integrity %q is not sha512", integrity)
	}
	want, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return err
	}
	got := sha512.Sum512(tarball)
	if !bytes.Equal(got[:], want) {
		return fmt.Errorf("the tarball does not match the integrity %s of the lockfile", integrity)
	}
	return nil
}

func writeTable(path string, digests map[string]string) error {
	keys := make([]string, 0, len(digests))
	for key := range digests {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("// Code generated by go run ./internal/tstestutil/compilerdigestgen; DO NOT EDIT.\n\npackage tstoolchain\n\n")
	out.WriteString("// publishedCompilerDigests are the tree digests of the compiler packages as npm publishes them, keyed \"<name>@<version>\", computed\n")
	out.WriteString("// from the registry's tarballs after their integrity was checked against js/semantics/package-lock.json.\n")
	out.WriteString("var publishedCompilerDigests = map[string]string{\n")
	for _, key := range keys {
		fmt.Fprintf(&out, "\t%q: %q,\n", key, digests[key])
	}
	out.WriteString("}\n")
	formatted, err := format.Source([]byte(out.String()))
	if err != nil {
		return err
	}
	return os.WriteFile(path, formatted, 0o644)
}

func compareToTable(digests map[string]string) error {
	table, err := os.ReadFile("internal/codesignalcli/tstoolchain/published_compiler_digests.go")
	if err != nil {
		return err
	}
	var drifted []string
	for key, digest := range digests {
		if !regexp.MustCompile(regexp.QuoteMeta(fmt.Sprintf("%q:", key)) + `\s+` + regexp.QuoteMeta(fmt.Sprintf("%q,", digest))).Match(table) {
			drifted = append(drifted, key)
		}
	}
	if len(drifted) > 0 {
		sort.Strings(drifted)
		return fmt.Errorf("the table differs from the registry for %s", strings.Join(drifted, ", "))
	}
	return nil
}
