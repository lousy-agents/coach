package reviewhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
)

const draftFile = "docs/evaluation/review-study/protocol.draft.json"

// computer is an owner's computer on which everything is ready, with stand-ins for what is not on this one.
type computer struct {
	host     *reviewhost.Host
	checkout repository
	home     string
	remote   repository
	env      map[string]string
	pins     reviewhost.Pins
	said     *gbytes.Buffer
	dryRuns  int
	pulls    string
}

func newComputer() *computer {
	GinkgoHelper()
	hash := strings.Repeat("0", 64)
	c := &computer{checkout: newRepository(), remote: newRepository(), home: GinkgoT().TempDir(), env: map[string]string{}, said: gbytes.NewBuffer(), pulls: `[{"number": 77}]`}
	c.pins = reviewhost.Pins{
		CoachVersion: "v0.18.0", CoachCommit: strings.Repeat("1", 40), CoachBinary: map[string]string{"amd64": hash, "arm64": hash},
		HookScript: hash, TypeScript: "7.0.2", CLIVersion: "2.1.358", Images: map[string]string{"go": hash, "typescript": hash},
		Prompts: map[string]string{"author": hash}, Tasks: map[string]map[string]string{"go": {"go-01": hash}, "typescript": {"ts-01": hash}}, Keys: hash,
		TasksWithoutRules: map[string]map[string]string{"go": {"go-01": hash}, "typescript": {"ts-01": hash}},
	}
	c.writeHome("token", "sk-ant-oat01-invented\n", 0o600)
	c.writeHome("private-terms.txt", "invented-codename\n", 0o600)
	c.checkout.git("checkout", "--quiet", "-b", studyBranch)
	c.checkout.commit("study", map[string]string{permissionFile: permissionRecord(nil), draftFile: c.draft(nil)})
	c.remote.commit("start", map[string]string{"README.md": "x"})
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/comments") {
			_, _ = io.WriteString(w, `[]`)
			return
		}
		_, _ = io.WriteString(w, c.pulls)
	}))
	DeferCleanup(api.Close)
	c.host = &reviewhost.Host{
		Checkout: c.checkout.dir, Home: reviewhost.Home(c.home), Out: c.said, Now: func() time.Time { return noon },
		Getenv: func(name string) string { return c.env[name] },
		Remotes: func(context.Context) (reviewhost.Remotes, error) {
			return reviewhost.Remotes{Study: c.checkout.dir, Results: c.remote.dir, API: api.URL}, nil
		},
		Pins: func(context.Context) (reviewhost.Pins, error) { return c.pins, nil },
		Docker: func(context.Context) (reviewhost.Docker, error) {
			return reviewhost.Docker{Version: "29.1.0", Processors: 8, MemoryMiB: 16000}, nil
		},
		Images:  func(context.Context) error { return nil },
		Network: func(context.Context) error { return nil },
		Rehearse: func(context.Context, reviewhost.Protocol) (string, error) {
			c.dryRuns++
			return "2 tasks, 16 records", nil
		},
		StaysAwake:  func(context.Context) error { return nil },
		FreeDiskGiB: func(context.Context) (int, error) { return 100, nil },
		ClockSkew:   func(context.Context) (time.Duration, error) { return time.Second, nil },
	}
	return c
}

func (c *computer) writeHome(name, content string, mode os.FileMode) {
	GinkgoHelper()
	path := filepath.Join(c.home, name)
	Expect(os.WriteFile(path, []byte(content), mode)).To(Succeed())
	Expect(os.Chmod(path, mode)).To(Succeed())
}

func (c *computer) writeState() {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Join(c.home, "state"), 0o700)).To(Succeed())
	c.writeHome(filepath.Join("state", "state.json"), "{}", 0o600)
}

func (c *computer) draft(change func(map[string]any)) string {
	GinkgoHelper()
	document := map[string]any{
		"status": "draft", "protocol_id": "p", "arms": []any{"none", "blind"}, "parallel_runs": 2,
		"pilot": map[string]any{"records_sha256": nil}, "publication": map[string]any{"marker_string": "invented-marker"},
		"sample": map[string]any{"tasks_per_language": 1}, "budget": budget(),
		"clock": map[string]any{"last_start": "2027-01-01T18:00:00Z", "stop_open_runs": "2027-01-01T18:30:00Z"},
		"seeds": map[string]any{"order": "seed", "tasks_sha256": c.pins.Tasks, "keys_sha256": c.pins.Keys},
		"pins": map[string]any{
			"coach":              map[string]any{"version": c.pins.CoachVersion, "commit": c.pins.CoachCommit, "binary_sha256": c.pins.CoachBinary},
			"hook_script_sha256": c.pins.HookScript, "typescript": c.pins.TypeScript, "cli_version": c.pins.CLIVersion,
			"model": "claude-opus-5-6", "effort": "high", "images": c.pins.Images, "prompts_sha256": c.pins.Prompts, "generator_version": "1",
		},
	}
	if change != nil {
		change(document)
	}
	data, err := json.MarshalIndent(document, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}

// useDraft commits another draft and permission, and states the computer's own pins in the draft.
func (c *computer) useDraft(draft map[string]any, permission string) {
	GinkgoHelper()
	var document map[string]any
	Expect(json.Unmarshal([]byte(c.draft(func(own map[string]any) {
		for _, name := range []string{"arms", "cells", "trial", "main", "judging"} {
			own[name] = draft[name]
		}
		own["trial"] = map[string]any{"tasks": []any{"go-01", "ts-01"}, "cells": draft["trial"].(map[string]any)["cells"]}
		own["seeds"].(map[string]any)["tasks_without_rules_sha256"] = c.pins.TasksWithoutRules
	})), &document)).To(Succeed())
	data, err := json.Marshal(document)
	Expect(err).NotTo(HaveOccurred())
	c.checkout.commit("another study", map[string]string{permissionFile: permission, draftFile: string(data)})
}

func (c *computer) check() string {
	c.host.Check(context.Background())
	return string(c.said.Contents())
}

var _ = Describe("The check before the owner leaves", func() {
	var c *computer

	BeforeEach(func() { c = newComputer() })

	It("says that everything is ready, and how to start (R33)", func() {
		_, ok := c.host.Check(context.Background())
		Expect(string(c.said.Contents())).NotTo(ContainSubstring("FAIL"))
		Expect(ok).To(BeTrue())
		Expect(c.said).To(gbytes.Say("Result: ready. Start with: mise run eval-review-start"))
		Expect(c.dryRuns).To(Equal(1))
	})

	It("never prints the token or a private word (R17)", func() {
		c.host.Rehearse = func(context.Context, reviewhost.Protocol) (string, error) { return "", errors.New("x") }
		Expect(c.check()).NotTo(Or(ContainSubstring("sk-ant"), ContainSubstring("invented-codename")))
	})

	DescribeTable("names what is wrong, how to repair it, and starts nothing (R33)", func(spoil func(*computer), says ...string) {
		spoil(c)
		_, ok := c.host.Check(context.Background())
		Expect(ok).To(BeFalse())
		output := string(c.said.Contents())
		Expect(output).To(MatchRegexp(`(?m)^FAIL `))
		for _, part := range says {
			Expect(output).To(ContainSubstring(part))
		}
		Expect(output).To(ContainSubstring("Nothing was started"))
		Expect(output).NotTo(ContainSubstring("Result: ready"))
	},
		Entry("no permission", func(c *computer) {
			c.checkout.git("rm", "--quiet", permissionFile)
			c.checkout.git("commit", "--quiet", "--message", "x")
		}, "Permission", "15.15"),
		Entry("an API key", func(c *computer) { c.env["ANTHROPIC_API_KEY"] = "sk-ant-api-x" }, "unset ANTHROPIC_API_KEY"),
		Entry("no token", func(c *computer) { Expect(os.Remove(filepath.Join(c.home, "token"))).To(Succeed()) }, "claude setup-token"),
		Entry("an empty token file", func(c *computer) { c.writeHome("token", "\n", 0o600) }, "empty"),
		Entry("a token file that others can read", func(c *computer) { c.writeHome("token", "sk-ant-oat01-x", 0o644) }, "chmod 600"),
		Entry("an API key in the token file", func(c *computer) { c.writeHome("token", "sk-ant-api03-x", 0o600) }, "claude setup-token"),
		Entry("more than the token in its file", func(c *computer) { c.writeHome("token", "Your token:\nsk-ant-oat01-x", 0o600) }, "one line"),
		Entry("no private word list", func(c *computer) { Expect(os.Remove(filepath.Join(c.home, "private-terms.txt"))).To(Succeed()) }, "private-terms.txt"),
		Entry("changed files in the checkout", func(c *computer) { c.checkout.write("new.txt", "x") }, "git status"),
		Entry("a commit that is not on the study branch", func(c *computer) {
			c.checkout.git("checkout", "--quiet", "-b", "local")
			c.checkout.commit("local", map[string]string{"x": "y"})
		}, "study branch"),
		Entry("a study branch that cannot be fetched", func(c *computer) {
			c.host.Remotes = func(context.Context) (reviewhost.Remotes, error) {
				return reviewhost.Remotes{Study: "/nowhere", Results: c.remote.dir}, nil
			}
		}, "Study branch"),
		Entry("a results branch that cannot be pushed to", func(c *computer) {
			c.host.Remotes = func(context.Context) (reviewhost.Remotes, error) {
				return reviewhost.Remotes{Study: c.checkout.dir, Results: "/nowhere"}, nil
			}
		}, "Results branch"),
		Entry("a pin the protocol states differently", func(c *computer) { c.pins.CLIVersion = "9" }, "pins.cli_version"),
		Entry("a protocol that the pilot could not complete", func(c *computer) {
			c.checkout.commit("draft", map[string]string{draftFile: c.draft(func(d map[string]any) { delete(d, "pilot") })})
		}, "pilot.records_sha256"),
		Entry("a protocol without an end of the runs", func(c *computer) {
			c.checkout.commit("draft", map[string]string{draftFile: c.draft(func(d map[string]any) { delete(d, "clock") })})
		}, "clock"),
		Entry("no Docker", func(c *computer) {
			c.host.Docker = func(context.Context) (reviewhost.Docker, error) { return reviewhost.Docker{}, errors.New("no answer") }
		}, "Docker"),
		Entry("an old Docker", func(c *computer) {
			c.host.Docker = func(context.Context) (reviewhost.Docker, error) {
				return reviewhost.Docker{Version: "27.5.1", Processors: 8, MemoryMiB: 16000}, nil
			}
		}, "28"),
		Entry("too few processors", func(c *computer) {
			c.host.Docker = func(context.Context) (reviewhost.Docker, error) {
				return reviewhost.Docker{Version: "29.0", Processors: 3, MemoryMiB: 16000}, nil
			}
		}, "processors"),
		Entry("too little memory", func(c *computer) {
			c.host.Docker = func(context.Context) (reviewhost.Docker, error) {
				return reviewhost.Docker{Version: "29.0", Processors: 8, MemoryMiB: 5000}, nil
			}
		}, "memory"),
		Entry("images that cannot be made", func(c *computer) { c.host.Images = func(context.Context) error { return errors.New("no base image") } }, "no base image"),
		Entry("a network that is open or closed too far", func(c *computer) {
			c.host.Network = func(context.Context) error { return errors.New("example.com was reached") }
		}, "example.com"),
		Entry("a full task that fails", func(c *computer) {
			c.host.Rehearse = func(context.Context, reviewhost.Protocol) (string, error) {
				return "", errors.New("the hook did not run")
			}
		}, "the hook did not run"),
		Entry("a computer that may sleep", func(c *computer) {
			c.host.StaysAwake = func(context.Context) error { return errors.New("it runs on its battery") }
		}, "battery"),
		Entry("too little disk", func(c *computer) { c.host.FreeDiskGiB = func(context.Context) (int, error) { return 5, nil } }, "GiB"),
		Entry("totals that cannot hold the whole plan", func(c *computer) {
			c.checkout.commit("small", map[string]string{permissionFile: permissionRecord(func(p map[string]any) { p["caps"].(map[string]any)["trials"] = 15 })})
		}, "trials"),
		Entry("a permission with fewer tokens for a process than the larger budget (R57)", func(c *computer) {
			c.checkout.commit("less", map[string]string{permissionFile: permissionRecord(func(p map[string]any) {
				p["caps"].(map[string]any)["tokens_per_run"] = 9_999_999
			})})
		}, "tokens_per_run"),
		Entry("a permission with fewer turns than the larger budget (R57)", func(c *computer) {
			c.checkout.commit("less", map[string]string{permissionFile: permissionRecord(func(p map[string]any) {
				p["caps"].(map[string]any)["turns_per_run"] = 79
			})})
		}, "turns_per_run"),
		Entry("a permission with less time than the larger budget (R57)", func(c *computer) {
			c.checkout.commit("less", map[string]string{permissionFile: permissionRecord(func(p map[string]any) {
				p["caps"].(map[string]any)["timeout_seconds"] = 1799
			})})
		}, "timeout_seconds"),
		Entry("a protocol whose last start has passed (R57)", func(c *computer) {
			c.checkout.commit("late", map[string]string{draftFile: c.draft(func(p map[string]any) {
				p["clock"] = map[string]any{"last_start": noon.Format(time.RFC3339), "stop_open_runs": "2027-01-01T18:30:00Z"}
			})})
		}, "clock.last_start"),
		Entry("no open final pull request", func(c *computer) { c.pulls = `[]` }, "pull request"),
		Entry("a wrong clock", func(c *computer) {
			c.host.ClockSkew = func(context.Context) (time.Duration, error) { return 5 * time.Minute, nil }
		}, "clock"),
	)

	It("does not run the full task when an earlier check failed, and says so (R33)", func() {
		c.host.Images = func(context.Context) error { return errors.New("no base image") }
		Expect(c.check()).To(MatchRegexp(`(?m)^skip +Full task`))
		Expect(c.dryRuns).To(BeZero())
	})

	It("still runs the full task when only the owner's own files are missing, so that one look finds everything (R33)", func() {
		c.writeHome("token", "", 0o600)
		c.checkout.commit("no record", map[string]string{permissionFile: "{}"})
		said := c.check()
		Expect(said).To(MatchRegexp(`(?m)^FAIL +Permission`))
		Expect(said).To(MatchRegexp(`(?m)^FAIL +Login token`))
		Expect(said).To(MatchRegexp(`(?m)^ok +Protocol draft`), "the draft is not at fault for the missing record")
		Expect(said).To(MatchRegexp(`(?m)^ok +Full task`))
		Expect(said).To(ContainSubstring("Result: 2 of 16 checks failed"))
	})

	It("changes nothing on the results branch (R33)", func() {
		c.check()
		Expect(c.remote.git("for-each-ref", "--format=%(refname:short)", "refs/heads")).To(Equal("main"))
	})

	It("gives start as many blocks side by side as Docker has room for (R33)", func() {
		c.host.Docker = func(context.Context) (reviewhost.Docker, error) {
			return reviewhost.Docker{Version: "29.0", Processors: 6, MemoryMiB: 10000}, nil
		}
		ready, ok := c.host.Check(context.Background())
		Expect(ok).To(BeTrue())
		Expect(ready.Capacity).To(Equal(3))
	})
})

var _ = Describe("The start command", func() {
	It("starts nothing when a check fails (R24)", func() {
		c := newComputer()
		c.checkout.git("rm", "--quiet", permissionFile)
		c.checkout.git("commit", "--quiet", "--message", "x")
		c.host.Begin = func(context.Context, reviewhost.Ready) error {
			Fail("it started")
			return nil
		}
		Expect(c.host.Start(context.Background(), false)).To(Equal(2))
	})

	It("starts with what the check found (R33)", func() {
		c := newComputer()
		var got reviewhost.Ready
		c.host.Begin = func(_ context.Context, ready reviewhost.Ready) error { got = ready; return nil }
		Expect(c.host.Start(context.Background(), false)).To(Equal(0))
		Expect(got.Permission.Caps.Trials).To(Equal(280))
		Expect(got.Commit).To(Equal(c.checkout.git("rev-parse", "HEAD")))
		Expect(got.Draft.ParallelRuns).To(Equal(2))
		Expect(got.Token.Reveal()).To(Equal("sk-ant-oat01-invented"))
	})

	It("ends with 1 when the run stops before its last block (R33)", func() {
		c := newComputer()
		c.host.Begin = func(context.Context, reviewhost.Ready) error { return errors.New("the trials are used up") }
		Expect(c.host.Start(context.Background(), false)).To(Equal(1))
	})

	It("with --fresh leaves a run that is going on alone (R29)", func() {
		c := newComputer()
		release, err := reviewhost.Home(c.home).Lock()
		Expect(err).NotTo(HaveOccurred())
		defer release()
		c.writeState()
		c.host.Begin = func(context.Context, reviewhost.Ready) error {
			Fail("it started")
			return nil
		}
		Expect(c.host.Start(context.Background(), true)).To(Equal(2))
		Expect(filepath.Join(c.home, "state", "state.json")).To(BeAnExistingFile())
		Expect(c.dryRuns).To(BeZero(), "the full task would take the processor from it")
	})

	It("with --fresh needs the open pull request again, although the earlier run was released (R29)", func() {
		c := newComputer()
		c.pulls = `[]`
		Expect(os.MkdirAll(filepath.Join(c.home, "state"), 0o700)).To(Succeed())
		c.writeHome(filepath.Join("state", "state.json"), `{"frozen": {"sha256": "x", "commit": "y"}}`, 0o600)
		begun := 0
		c.host.Begin = func(context.Context, reviewhost.Ready) error { begun++; return nil }
		Expect(c.host.Start(context.Background(), true)).To(Equal(2))
		Expect(begun).To(BeZero())
		Expect(c.host.Start(context.Background(), false)).To(Equal(0), "a run that is released does not need it")
	})

	It("lets a run that is there end its labelling after the last start, and no fresh one begin (R57)", func() {
		c := newComputer()
		c.writeState()
		c.host.Now = func() time.Time { return noon.Add(6*time.Hour + time.Minute) }
		c.host.Begin = func(context.Context, reviewhost.Ready) error { return nil }
		Expect(c.host.Start(context.Background(), false)).To(Equal(0))
		Expect(c.host.Start(context.Background(), true)).To(Equal(2))
		Expect(c.said).To(gbytes.Say("FAIL  Protocol draft .*clock.last_start"))
	})

	It("with --fresh is refused when the earlier run left too few trials, and a plain start goes on (R24)", func() {
		c := newComputer()
		Expect(os.MkdirAll(filepath.Join(c.home, "state"), 0o700)).To(Succeed())
		permission, err := reviewhost.LoadPermission(context.Background(), c.checkout.dir, noon)
		Expect(err).NotTo(HaveOccurred())
		state, err := json.Marshal(map[string]any{"permission": permission, "blocks": map[string]any{
			"pilot": map[string]any{"go-p1": []any{map[string]any{"outcome": "finished", "trials": 270}}},
		}})
		Expect(err).NotTo(HaveOccurred())
		c.writeHome(filepath.Join("state", "state.json"), string(state), 0o600)
		c.host.Begin = func(context.Context, reviewhost.Ready) error { return nil }
		Expect(c.host.Start(context.Background(), true)).To(Equal(2))
		Expect(c.said).To(gbytes.Say("FAIL  Protocol draft .*10 trials"))
		Expect(c.host.Start(context.Background(), false)).To(Equal(0))
	})

	It("with --fresh puts the earlier run aside and deletes nothing of it (R29)", func() {
		c := newComputer()
		Expect(os.MkdirAll(filepath.Join(c.home, "records", "pilot"), 0o700)).To(Succeed())
		c.writeHome(filepath.Join("records", "pilot", "a.json"), "{}", 0o600)
		c.host.Begin = func(context.Context, reviewhost.Ready) error {
			Expect(filepath.Join(c.home, "records")).NotTo(BeADirectory())
			return nil
		}
		Expect(c.host.Start(context.Background(), true)).To(Equal(0))
		kept, err := filepath.Glob(filepath.Join(c.home, "earlier", "*", "records", "pilot", "a.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(kept).To(HaveLen(1))
		Expect(filepath.Join(c.home, "token")).To(BeAnExistingFile())
	})
})
