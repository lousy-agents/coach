package doctor_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	hookLost   = "What the hook was to stop is then not stopped."
	hookAdvice = "Make the link lead to what it was meant for, or put that in the link's place. If it is gone for good, remove the link and the hook that uses it. Do not create an empty file only to clear this finding."
)

// hookSettings returns settings whose PreToolUse hook runs command.
func hookSettings(command string, args ...string) *fstest.MapFile {
	hook := map[string]any{"type": "command", "command": command}
	if len(args) > 0 {
		hook["args"] = args
	}
	settings, err := json.Marshal(map[string]any{"hooks": map[string]any{"PreToolUse": []any{map[string]any{"matcher": "Bash", "hooks": []any{hook}}}}})
	Expect(err).NotTo(HaveOccurred())
	return file(string(settings))
}

var _ = Describe("A script in .claude/hooks that is a link to nothing (consensus panel round 31, Q1; #1496)", func() {
	DescribeTable("blocks when a hook in .claude/settings.json runs it, since Claude Code goes on without it", func(at string, settings func() *fstest.MapFile) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{at: link("gone"), sharedSettings: settings()}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(at))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
		Expect(found[0].Problem).To(Equal(linkLoses("Claude Code", "hook script") + " " + hookLost))
		Expect(found[0].Remediation).To(Equal(hookAdvice))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("by its path from the root", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings(".claude/hooks/guard.sh") }),
		Entry("from the root on", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("bash ./.claude/hooks/guard.sh --strict") }),
		Entry("with the variable in quotes", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings(`"$CLAUDE_PROJECT_DIR"/.claude/hooks/guard.sh`) }),
		Entry("with the whole path in quotes", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`node "${CLAUDE_PROJECT_DIR}/.claude/hooks/guard.sh"; true`)
		}),
		Entry("with a space in its name", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`"$CLAUDE_PROJECT_DIR/.claude/hooks/my guard.sh"`) }),
		Entry("in a command that another shell runs", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`sh -c 'cd /tmp && "$CLAUDE_PROJECT_DIR"/.claude/hooks/guard.sh'`)
		}),
		Entry("from what git says is the root", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`"$(git rev-parse --show-toplevel)/.claude/hooks/guard.sh"`)
		}),
		Entry("from the variable or, by hand, from here", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`"${CLAUDE_PROJECT_DIR:-$(pwd)}/.claude/hooks/guard.sh"`)
		}),
		Entry("the same with no quotes", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`bash ${CLAUDE_PROJECT_DIR:-$(pwd)}/.claude/hooks/guard.sh`)
		}),
		Entry("from the variable or what git says is the root", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`"${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"/.claude/hooks/guard.sh`)
		}),
		Entry("from the variable or a path with a slash", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`"${CLAUDE_PROJECT_DIR:-/work/repo}/.claude/hooks/guard.sh"`)
		}),
		Entry("from a variable in the default of another", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings(`"${ROOT:-${CLAUDE_PROJECT_DIR}}/.claude/hooks/guard.sh"`)
		}),
		Entry("from a variable with one inside that is the person's own folder", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("${CLAUDE_PROJECT_DIR:-${HOME}}/.claude/hooks/guard.sh") }),
		Entry("from a variable with more slashes than it needs", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("$CLAUDE_PROJECT_DIR//.claude/hooks/guard.sh") }),
		Entry("from a variable in braces and here", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("\"${CLAUDE_PROJECT_DIR}\"/./.claude/hooks/guard.sh") }),
		Entry("from here, with more slashes than it needs", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings(".//.claude/hooks/guard.sh") }),
		Entry("from what a command says", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("$(pwd)/.claude/hooks/guard.sh") }),
		Entry("from what a command says between backticks", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("`pwd`/.claude/hooks/guard.sh") }),
		Entry("from a variable of the hook's own", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings("D=$(git rev-parse --show-toplevel); $D/.claude/hooks/guard.sh")
		}),
		Entry("from a variable that is the value of an option", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings("node --require=${CLAUDE_PROJECT_DIR}/.claude/hooks/guard.sh x.js")
		}),
		Entry("from a variable after a long text in a command that another shell runs", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return hookSettings("sh -c 'echo " + strings.Repeat("a", 300) + "; ${CLAUDE_PROJECT_DIR}/.claude/hooks/guard.sh'")
		}),
		Entry("with a character that a backslash keeps", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`.claude/hooks/my\ guard.sh`) }),
		Entry("with a way that goes up and down again", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings(`.claude/hooks/lib/../guard.sh x`) }),
		Entry("the same in quotes", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`".claude/hooks/lib/../my guard.sh"`) }),
		Entry("the same in a command that another shell runs", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings(`sh -c 'exec .claude/hooks/lib/../guard.sh'`) }),
		Entry("as the value of an option", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("node --require=.claude/hooks/guard.sh x.js") }),
		Entry("in braces that group commands", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`{ ".claude/hooks/my guard.sh"; }`) }),
		Entry("on a line of its own", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("true\n.claude/hooks/guard.sh\nfalse") }),
		Entry("between backticks", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("echo `.claude/hooks/guard.sh`") }),
		Entry("after a quote of one kind in quotes of the other", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`echo "it's"; ".claude/hooks/my guard.sh"`) }),
		Entry("after a backslash in single quotes, which stands for itself", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(`echo '\'; ".claude/hooks/my guard.sh"`) }),
		Entry("as the command that args go to", ".claude/hooks/my guard.sh", func() *fstest.MapFile { return hookSettings(".claude/hooks/my guard.sh", "--strict") }),
		Entry("in settings that start with a byte order mark", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return file("\ufeff" + string(hookSettings(".claude/hooks/guard.sh").Data))
		}),
		Entry("in args", ".claude/hooks/guard.sh", func() *fstest.MapFile { return hookSettings("node", "${CLAUDE_PROJECT_DIR}/.claude/hooks/guard.sh") }),
		Entry("as a folder that holds it", ".claude/hooks/lib", func() *fstest.MapFile { return hookSettings(".claude/hooks/lib/guard.sh") }),
		Entry("beside other hooks", ".claude/hooks/guard.sh", func() *fstest.MapFile {
			return file(`{"env": {}, "hooks": {"Stop": [], "PreToolUse": [{"hooks": [{"type": "prompt", "prompt": "x"}, {"type": "command", "command": "a"}]}, {"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]}]}}`)
		}),
	)

	DescribeTable("only warns when no hook runs it", func(settings string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: file(settings)}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(verdictOf(found[0])).To(Equal(warnsNeeded))
		Expect(found[0].Problem).To(Equal(neededBy("Claude Code", "a hook")))
		Expect(report.Complete).To(BeTrue())
	},
		Entry("with no hooks", `{}`),
		Entry("with a hook that runs another script", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh.bak .claude/hooks/guard"}]}]}}`),
		Entry("with one of the person's own scripts", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "~/.claude/hooks/guard.sh"}, {"type": "command", "command": "\"$HOME\"/.claude/hooks/guard.sh; ${HOME}/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with one of them in a command that another shell runs", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "sh -c '\"$HOME\"/.claude/hooks/guard.sh'"}]}]}}`),
		Entry("with a script of another folder", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "tools/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a script below a folder that a variable names", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "/home/$USER/.claude/hooks/guard.sh; packages/$P/.claude/hooks/guard.sh; packages/${P}/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a script in the person's own folder, with more slashes than it needs", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "~//.claude/hooks/guard.sh; $HOME//.claude/hooks/guard.sh; ${HOME}//.claude/hooks/guard.sh; ~/./.claude/hooks/guard.sh; \"$HOME\"/./.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a script in the person's own folder, as Windows names it", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "$USERPROFILE/.claude/hooks/guard.sh; ${USERPROFILE}/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a script in the folder of a plugin", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "${CLAUDE_PLUGIN_DATA}/.claude/hooks/guard.sh; ${CLAUDE_PLUGIN_ROOT}/.claude/hooks/guard.sh; \"$CLAUDE_PLUGIN_ROOT\"/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a script below a folder that a command names", "{\"hooks\": {\"Stop\": [{\"hooks\": [{\"type\": \"command\", \"command\": \"$(pwd)/tools/.claude/hooks/guard.sh; `pwd`/tools/.claude/hooks/guard.sh\"}]}]}}"),
		Entry("after two spaces and braces that are no variable", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "sh -c 'ls  {hooks}/.claude/hooks/guard.sh'"}]}]}}`),
		Entry("with every hook turned off", `{"disableAllHooks": true, "hooks": {"Stop": [{"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]}]}}`),
		Entry("with the name elsewhere in the settings", `{"env": {"GUARD": ".claude/hooks/guard.sh"}}`),
		Entry("with a key in other letters, which Claude Code does not know", `{"Hooks": {"Stop": [{"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]}]}}`),
		Entry("with hooks that are no hooks, for which Claude Code drops the file", `{"hooks": ["x", ".claude/hooks/guard.sh"]}`),
		Entry("with a default that starts at the person's own folder", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "\"${HOME:-/root}/.claude/hooks/guard.sh\""}]}]}}`),
		Entry("with braces that are no variable", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "ls {a,b}/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a brace that opens nothing", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "x}/.claude/hooks/guard.sh"}]}]}}`),
		Entry("with a command that ends in a backslash", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "true \\"}]}]}}`),
		Entry("with a hook of a type that runs no command", `{"hooks": {"Stop": [{"hooks": [{"type": "prompt", "prompt": "x", "command": ".claude/hooks/guard.sh"}]}]}}`),
		Entry("with settings that are not JSON", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]}]}`),
	)

	DescribeTable("blocks when other entries are not in a form that Claude Code knows, since it leaves out only those (Claude Code 2.1.358)", func(before string) {
		settings := `{"hooks": {` + before + `"PreToolUse": [%s{"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]}]}}`
		inside := ""
		if strings.HasPrefix(before, "[") {
			inside, settings = strings.TrimPrefix(before, "["), strings.Replace(settings, before, "", 1)
		}
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: file(strings.Replace(settings, "%s", inside, 1))}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Blocking).To(BeTrue())
	},
		Entry("a comment", `"$comment": "x", `),
		Entry("an event that is a text", `"Stop": "x", `),
		Entry("an event that is an object", `"Stop": {}, `),
		Entry("an event that is null", `"Stop": null, `),
		Entry("a hook in place of a group", `"Stop": [{"type": "command", "command": "true"}], `),
		Entry("a group whose hooks are a text", `"Stop": [{"hooks": "x"}], `),
		Entry("a text among the hooks", `"Stop": [{"hooks": ["x"]}], `),
		Entry("a hook with no command", `"Stop": [{"hooks": [{"type": "command"}]}], `),
		Entry("a command that is a number", `"Stop": [{"hooks": [{"type": "command", "command": 5}]}], `),
		Entry("a text among the groups of the same event", `["x", `),
		Entry("a null there", `[null, `),
		Entry("a group with a matcher that is a number there", `[{"matcher": 5, "hooks": [{"type": "command", "command": "true"}]}, `),
	)

	DescribeTable("only warns when a field keeps Claude Code from running the hook (Claude Code 2.1.358)", func(field string) {
		settings := `{"hooks": {"PreToolUse": [{"hooks": [{` + field + `, "type": "command", "command": ".claude/hooks/guard.sh"}]}]}}`
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: file(settings)}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Blocking).To(BeFalse())
	},
		Entry("a timeout that is a text", `"timeout": "30"`),
		Entry("a timeout of nothing", `"timeout": 0`),
		Entry("a timeout below nothing", `"timeout": -1`),
		Entry("a timeout that is null", `"timeout": null`),
		Entry("async that is a text", `"async": "true"`),
		Entry("asyncRewake that is a text", `"asyncRewake": "true"`),
		Entry("once that is a text", `"once": "true"`),
		Entry("args that are a text", `"args": "x"`),
		Entry("args that are numbers", `"args": [1]`),
		Entry("args that are null", `"args": null`),
		Entry("if that is a number", `"if": 5`),
		Entry("a status message that is a number", `"statusMessage": 5`),
		Entry("a shell that it does not know", `"shell": "zsh"`),
	)

	It("blocks when PowerShell is to run it (Claude Code 2.1.358)", func() {
		settings := `{"hooks": {"PreToolUse": [{"hooks": [{"type": "command", "command": ".claude/hooks/guard.ps1", "shell": "powershell"}]}]}}`
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.ps1": link("gone"), sharedSettings: file(settings)}})

		Expect(verdictOf(linkFindings(report)[0])).To(Equal(blocksLink))
	})

	DescribeTable("blocks when the command only names it, since a link to nothing can keep the rest of the command from running", func(command string) {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/state": link("gone/state"), sharedSettings: hookSettings(command)}})

		Expect(verdictOf(linkFindings(report)[0])).To(Equal(blocksLink))
	},
		Entry("as a file to write to, without which a shell runs nothing", "guard > .claude/state"),
		Entry("as a file to make first", "touch .claude/state && guard"),
		Entry("as a folder to make first", "mkdir -p .claude/state && guard"),
		Entry("as a file to look for first", "[ -e .claude/state ] && guard"),
	)

	DescribeTable("only warns when the group or the settings keep Claude Code from running the hook (Claude Code 2.1.358)", func(settings string) {
		settings = strings.Replace(settings, "HOOKS", `"hooks": [{"type": "command", "command": ".claude/hooks/guard.sh"}]`, 1)
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: file(settings)}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Blocking).To(BeFalse())
	},
		Entry("a matcher that is a number", `{"hooks": {"PreToolUse": [{"matcher": 5, HOOKS}]}}`),
		Entry("a matcher that is null", `{"hooks": {"PreToolUse": [{"matcher": null, HOOKS}]}}`),
		Entry("disableAllHooks that is a text", `{"disableAllHooks": "false", "hooks": {"PreToolUse": [{HOOKS}]}}`),
		Entry("disableAllHooks that is null", `{"disableAllHooks": null, "hooks": {"PreToolUse": [{HOOKS}]}}`),
	)

	It("blocks when the fields of the hook are in the form that Claude Code knows", func() {
		settings := `{"disableAllHooks": false, "hooks": {"PreToolUse": [{"matcher": "", "note": 1, "hooks": [{"type": "command", "command": ".claude/hooks/guard.sh", "timeout": 1.5, "async": false, "once": true, "if": "Bash(*)", "statusMessage": "x", "shell": "bash", "note": 1}]}]}}`
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: file(settings)}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Blocking).To(BeTrue())
	})

	It("only warns when there are no settings", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/hooks/guard.sh": link("gone")}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(verdictOf(found[0])).To(Equal(warnsNeeded))
	})

	It("blocks at the path that a link gives the folder of scripts", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{"scripts/guard.sh": link("gone"), ".claude/hooks": link("../scripts"), sharedSettings: hookSettings(".claude/hooks/guard.sh")}})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(".claude/hooks/guard.sh"))
		Expect(found[0].Blocking).To(BeTrue())
	})

	DescribeTable("blocks elsewhere in .claude when a hook uses it, and warns when none does", func(at string) {
		tree := fstest.MapFS{at: link("gone"), sharedSettings: hookSettings(`"$CLAUDE_PROJECT_DIR"/` + at)}
		report := runOnce(doctor.Input{FS: tree})

		found := linkFindings(report)
		Expect(found).To(HaveLen(1))
		Expect(verdictOf(found[0])).To(Equal(blocksLink))
		Expect(found[0].Problem).To(Equal(linkLoses("Claude Code", "file that a hook uses") + " " + hookLost))
		Expect(found[0].Remediation).To(Equal(hookAdvice))
		Expect(report.Complete).To(BeTrue())

		tree[sharedSettings] = file("{}")

		found = linkFindings(runOnce(doctor.Input{FS: tree}))
		Expect(found).To(HaveLen(1))
		Expect(found[0].Blocking).To(BeFalse())
	},
		Entry("in a folder of scripts", ".claude/scripts/guard.sh"),
		Entry("right in .claude", ".claude/guard.sh"),
		Entry("in a skill", ".claude/skills/pdf/guard.sh"),
		Entry("among the commands", ".claude/commands/guard.sh"),
		Entry("among the rules", ".claude/rules/guard.sh"),
	)

	It("blocks at a folder of scripts that a hook goes through", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/scripts": link("gone"), sharedSettings: hookSettings(".claude/scripts/guard.sh")}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Blocking).To(BeTrue())
	})

	It("keeps what a rule or a command is, when a hook reads it too", func() {
		report := runOnce(doctor.Input{FS: fstest.MapFS{".claude/commands/x.md": link("gone"), sharedSettings: hookSettings("cat .claude/commands/x.md")}})

		Expect(linkFindings(report)).To(HaveLen(1))
		Expect(linkFindings(report)[0].Problem).To(HavePrefix(linkLoses("Claude Code", "command")))
	})

	DescribeTable("blocks behind links back up that a hook goes through", func(command, at string, more fstest.MapFS) {
		tree := fstest.MapFS{sharedSettings: hookSettings(command), "src/guard.sh": link("gone")}
		maps.Copy(tree, more)

		found := linkFindings(runOnce(doctor.Input{FS: tree}))

		Expect(found).To(HaveLen(1))
		Expect(found[0].Path).To(Equal(at))
		Expect(found[0].Blocking).To(BeTrue())
	},
		Entry("the second of two", ".claude/hooks/b/src/guard.sh", ".claude/hooks/b/src/guard.sh", fstest.MapFS{".claude/hooks/a": link("../.."), ".claude/hooks/b": link("../..")}),
		Entry("in another folder of .claude", ".claude/scripts/b/src/guard.sh", ".claude/scripts/b/src/guard.sh", fstest.MapFS{".claude/scripts/a": link("../.."), ".claude/scripts/b": link("../..")}),
		Entry("and through a link behind it", ".claude/hooks/a/lib/guard.sh", ".claude/hooks/a/lib/guard.sh", fstest.MapFS{".claude/hooks/a": link("../.."), "lib": link("src")}),
	)

	It("reads the settings once, however many links make it ask", func() {
		steps := func(links int) int {
			tree := fstest.MapFS{sharedSettings: hookSettings(strings.Repeat("true;", 20_000))}
			for i := range links {
				tree[fmt.Sprintf(".claude/hooks/l%d.sh", i)] = link("gone")
			}
			_, work, _ := runCost(tree)
			return work
		}

		Expect(steps(21)).To(BeNumerically("<", steps(1)+4000))
	})

	DescribeTable("counts its work on hostile hooks by their length, so that a deadline lands inside them and no shape costs more", func(before, part, after string) {
		steps := func(times int) (int, int) {
			settings := before + strings.TrimSuffix(strings.Repeat(part, times), ",") + after
			tree := fstest.MapFS{"README.md": file(""), sharedSettings: file(settings)}
			_, without, _ := runCost(tree)
			tree[".claude/hooks/guard.sh"] = link("gone")
			_, with, _ := runCost(tree)
			return with - without, len(settings)
		}
		small, smallLength := steps(2000)
		large, _ := steps(8000)

		Expect(small).To(BeNumerically(">", smallLength/300))
		Expect(large).To(BeNumerically("<", 5*small))
	},
		Entry("empty groups", `{"hooks": {"Stop": [`, `{"hooks": []},`, `]}}`),
		Entry("empty hooks", `{"hooks": {"Stop": [{"hooks": [`, `{},`, `]}]}}`),
		Entry("spaces in a command", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "`, "          ", `"}]}]}}`),
		Entry("variables in a command", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "`, "${A:-${B}}/.claude/;", `"}]}]}}`),
		Entry("backslashes in a command", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "x`, `\\\\\\\\`, `"}]}]}}`),
		Entry("braces that never close", `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "`, "${A/.claude/", `"}]}]}}`),
	)

	DescribeTable("reads a hostile command in memory that grows with its length, not with its square", func(word string) {
		allocatedFor := func(times int) uint64 {
			tree := fstest.MapFS{".claude/hooks/guard.sh": link("gone"), sharedSettings: hookSettings(strings.Repeat(word, times))}
			return allocatedBy(func() { runOnce(doctor.Input{FS: tree}) })
		}

		Expect(allocatedFor(4000)).To(BeNumerically("<", 5*allocatedFor(1000)))
	},
		Entry("of one path that starts at the root again and again", "./.claude/hooks/"),
		Entry("of one path that a variable starts again and again", "$A/.claude/hooks/"),
		Entry("of paths beside each other", ".claude/hooks/a.sh;"),
		Entry("of paths in one word", "'.claude/hooks/a.sh;'"),
	)
})
