package main

import (
	"path"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	flagWord         = regexp.MustCompile(`^-[A-Za-z0-9]+$`)
	gnuAlternation   = regexp.MustCompile(`(^|[^\\])(\\\\)*\\[|+?]`)
	gnuEscapedLetter = regexp.MustCompile(`(^|[^\\])(\\\\)*\\[ntswbdSWBx<>]`)
	statement        = regexp.MustCompile(`\b(sed|grep)\b`)
)

// The options POSIX 2008 defines for each command. grep -o is not one of them and is allowed: BSD grep and busybox have it.
var posixOptions = map[string]string{"sed": "nef", "grep": "EFceflinqsvxo"}

// posixProblems is every form of the script's sed and grep commands that POSIX does not define and GNU does, which a Mac's
// BSD sed or busybox refuses (GitHub issue #973): a quoted expression left open at the end of a line, an option POSIX does
// not have, and in an expression a GNU escape (\n, \t, \s, \w, \b, \d, \S, \W, \B, \x, \<, \>) or GNU's \|, \+ and
// \?. It reads every sed and grep word of a simple command, whatever shell word precedes it. Known gaps, forms it does not
// name: the I flag of s///, one-line a\text and i\text, and the 0,/re/ address.
func posixProblems(script string) []string {
	var problems []string
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") || !statement.MatchString(line) {
			continue
		}
		commands, open := shellCommands(line)
		if open {
			problems = append(problems, "an expression across lines: "+line)
			continue
		}
		for _, command := range commands {
			problems = append(problems, commandProblems(command, line)...)
		}
	}
	return problems
}

// commandProblems reads the arguments of every sed and grep among a simple command's words, wherever the shell puts them:
// after if, then, while, !, {, an assignment, command, xargs or env.
func commandProblems(words []string, line string) []string {
	var problems []string
	for position, word := range words {
		command := commandName(word)
		if options, known := posixOptions[command]; known {
			problems = append(problems, argumentProblems(command, options, words[position+1:], line)...)
		}
	}
	return problems
}

// commandName is a word with the directory of an absolute or relative path to a command taken off.
func commandName(word string) string {
	if strings.HasPrefix(word, "/") || strings.HasPrefix(word, "./") {
		return path.Base(word)
	}
	return word
}

func argumentProblems(command, options string, arguments []string, line string) []string {
	var problems []string
	for _, word := range arguments {
		switch {
		case strings.HasPrefix(word, "--"):
			problems = append(problems, command+" "+word+" is not a POSIX option: "+line)
		case flagWord.MatchString(word):
			problems = append(problems, unknownOptions(command, word, options, line)...)
		case gnuAlternation.MatchString(word), gnuEscapedLetter.MatchString(word):
			problems = append(problems, "a GNU-only form in a "+command+" expression: "+line)
		}
	}
	return problems
}

func unknownOptions(command, word, options, line string) []string {
	var problems []string
	for _, letter := range word[1:] {
		if !strings.ContainsRune(options, letter) {
			problems = append(problems, command+" -"+string(letter)+" is not a POSIX option: "+line)
		}
	}
	return problems
}

// The hook is copied onto macOS, whose sed is BSD's, and onto busybox: a sed or grep form that only GNU defines (GitHub
// issue #973) works in CI and fails there. A row inserts one such form into the documented script and expects it to be
// named, so that the guard bans the class and not the forms it was first written against.
var _ = Describe("the documented self-review hook uses only the sed and grep forms POSIX defines (GitHub issue #999)", func() {
	It("holds no such form as it is", func() {
		Expect(posixProblems(docsHookScript())).To(BeEmpty())
	})

	DescribeTable("names a GNU-only form inserted into the script",
		func(inserted string) {
			script := docsHookScript() + "\n" + inserted + "\n"

			Expect(posixProblems(script)).NotTo(BeEmpty(), "%s is not named", inserted)
		},
		Entry("an expression across lines (a backslash-newline in a pattern)", "x=$(printf a | sed 's/a/\\\nb/')"),
		Entry(`\| in a sed pattern`, `x=$(printf a | sed 's/a\|b/c/')`),
		Entry(`\+ in a sed pattern`, `x=$(printf a | sed 's/a\+/c/')`),
		Entry(`\? in a sed pattern`, `x=$(printf a | sed 's/a\?/c/')`),
		Entry(`\| in a grep -e pattern`, `x=$(printf a | grep -e 'a\|b')`),
		Entry(`\| in a grep -E pattern`, `x=$(printf a | grep -E 'a\|b')`),
		Entry(`\n in a bracket expression`, `x=$(printf a | sed 's/[\n]/ /g')`),
		Entry(`\t in a bracket expression`, `x=$(printf a | sed 's/[\t]/ /g')`),
		Entry(`\n in a sed replacement`, `x=$(printf a | sed 's/a/\n/')`),
		Entry(`\n in a sed pattern`, `x=$(printf a | sed 's/a\n/b/')`),
		Entry(`\t in a sed replacement`, `x=$(printf a | sed 's/a/\t/')`),
		Entry(`\t in a sed pattern`, `x=$(printf a | sed 's/a\t/b/')`),
		Entry(`\n in a grep pattern`, `x=$(printf a | grep 'a\nb')`),
		Entry("sed -r", `x=$(printf a | sed -r 's/(a)/\1/')`),
		Entry("sed -E", `x=$(printf a | sed -E 's/(a)/\1/')`),
		Entry("sed -i", `sed -i 's/a/b/' /dev/null`),
		Entry("sed --in-place", `sed --in-place 's/a/b/' /dev/null`),
		Entry("sed -s", `x=$(printf a | sed -s 's/a/b/')`),
		Entry(`\s in a sed pattern`, `x=$(printf a | sed 's/\s/ /g')`),
		Entry(`\w in a sed pattern`, `x=$(printf a | sed 's/\w/x/g')`),
		Entry(`\b in a sed pattern`, `x=$(printf a | sed 's/\ba/x/g')`),
		Entry(`\d in a sed pattern`, `x=$(printf a | sed 's/\d/x/g')`),
		Entry(`\s in a grep pattern`, `x=$(printf a | grep 'a\s')`),
		Entry("grep -P", `x=$(printf a | grep -P 'a')`),
		Entry("grep -r", `grep -r a /dev/null`),
		Entry("grep -z", `x=$(printf a | grep -z a)`),
		Entry(`\| after an escaped backslash`, `x=$(printf a | sed 's/a\\\|b/c/')`),
		Entry(`\n after an escaped backslash`, `x=$(printf a | sed 's/a\\\n/b/')`),
		Entry("a relative path to the command", `./sed -r 's/a/b/' /dev/null`),
		Entry(`\< in a grep pattern`, `x=$(printf a | grep 'a\<b')`),
		Entry(`\> in a sed pattern`, `x=$(printf a | sed 's/a\>/b/')`),
		Entry(`\S in a sed pattern`, `x=$(printf a | sed 's/\S/x/g')`),
		Entry(`\W in a sed pattern`, `x=$(printf a | sed 's/\W/x/g')`),
		Entry(`\B in a sed pattern`, `x=$(printf a | sed 's/\Ba/x/g')`),
		Entry(`\xHH in a sed replacement`, `x=$(printf a | sed 's/a/\x41/')`),
		Entry("grep -NUM, a context count", `x=$(printf a | grep -2 a)`),
		Entry("a tab after the command word", "x=$(printf a | sed\t-r 's/a/b/')"),
		Entry("a double-quoted expression", `x=$(printf a | sed -r "s/(a)/\1/")`),
		Entry("a double-quoted expression left open at the end of a line", "x=$(printf a | sed \"s/a/\nb/\")"),
		Entry("a form after a semicolon", `true; sed -r 's/a/b/' /dev/null`),
		Entry("a form after an ampersand", `true & sed -r 's/a/b/' /dev/null`),
		Entry("a form after a double ampersand", `true && sed -r 's/a/b/' /dev/null`),
		Entry("a form after a case pattern's closing parenthesis", `case x in a) sed -r s/a/b/ f;; esac`),
		Entry("a form after an opening parenthesis", `(sed -r 's/a/b/' /dev/null)`),
	)

	DescribeTable("names a GNU-only form that follows a shell word before the command",
		func(prefix string) {
			script := docsHookScript() + "\n" + prefix + " sed -r 's/a/b/' /dev/null\n"

			Expect(posixProblems(script)).NotTo(BeEmpty(), "%s hides the command", prefix)
		},
		Entry("if", "if"),
		Entry("then", "then"),
		Entry("else", "else"),
		Entry("elif", "elif"),
		Entry("while", "while"),
		Entry("until", "until"),
		Entry("do", "do"),
		Entry("a negation", "!"),
		Entry("a group's brace", "{"),
		Entry("an assignment before the command", "x=1"),
		Entry("command", "command"),
		Entry("xargs", "printf a | xargs"),
		Entry("env", "env LC_ALL=C"),
		Entry("time", "time"),
	)

	DescribeTable("names a GNU-only grep option after a shell word before the command",
		func(statement string) {
			Expect(posixProblems(docsHookScript()+"\n"+statement+"\n")).NotTo(BeEmpty(), "%s", statement)
		},
		Entry("if", "if grep -P a /dev/null; then :; fi"),
		Entry("while", "while grep -P a /dev/null; do :; done"),
		Entry("a negation", "! grep -P a /dev/null"),
		Entry("a group", "{ grep -P a /dev/null; }"),
		Entry("an absolute path to the command", "/usr/bin/grep -P a /dev/null"),
	)

	DescribeTable("names a GNU-only form inside a double-quoted command substitution",
		func(inserted string) {
			Expect(posixProblems(docsHookScript()+"\n"+inserted+"\n")).NotTo(BeEmpty(), "%s is not named", inserted)
		},
		Entry("one in a printf argument", `echo "$(sed -r s/a/b/ f)"`),
		Entry("grep -P assigned from one", `x="$(printf a | grep -P a)"`),
		Entry("after a pipe, with quotes of its own inside", `echo "$(printf '%s' "$x" | sed -r 's/a/b/')"`),
		Entry("with text on both sides", `echo "left $(sed -r s/a/b/ f) right"`),
		Entry("in a substitution inside a substitution", `echo "$(echo "$(sed -r s/a/b/ f)")"`),
		Entry("a GNU escape in an expression", `echo "$(printf a | sed 's/a\s/b/')"`),
		Entry("after a group that closes inside it", `echo "$( (true); sed -r s/a/b/ f )"`),
		Entry("one left open at the end of the line, which is an expression across lines", `x="$(sed -n s/a/b/ f`),
	)

	It("names the GNU option put into the shipped script's own json-mode sed", func() {
		shipped := `| sed 's/\\/\\\\/g; s/"/\\"/g')"`
		script := docsHookScript()
		Expect(script).To(ContainSubstring(shipped), "the shipped json-mode line moved: update this row")

		Expect(posixProblems(strings.Replace(script, shipped, strings.Replace(shipped, "sed '", "sed -r '", 1), 1))).NotTo(BeEmpty())
	})

	DescribeTable("does not name a form POSIX defines",
		func(statement string) {
			script := docsHookScript() + "\n" + statement + "\n"

			Expect(posixProblems(script)).To(BeEmpty(), "%s is named", statement)
		},
		Entry("an escaped backslash before an n", `x=$(printf a | sed 's/\\n/ /g')`),
		Entry("an escape of a bracket expression's end", `x=$(printf a | sed 's/\\[nrt]/ /g')`),
		Entry("tr with \\n, which is not a sed expression", `x=$(printf a | tr '\n' ' ' | sed 's/a/b/')`),
		Entry("grep -o, the one form of the script not in POSIX 2008 that BSD grep and busybox have", `x=$(printf a | grep -o 'a')`),
		Entry("grep -c, -e, -v and -n", `x=$(printf a | grep -c -e a -v -n)`),
		Entry("sed -n and -e", `x=$(printf a | sed -n -e 's/a/b/p')`),
		Entry("a bounded repetition and a group", `x=$(printf a | sed 's/\(a\)\{1,\}/b/')`),
		Entry(`an escaped backslash before a pipe in a sed pattern`, `x=$(printf a | sed 's/a\\|b/c/')`),
		Entry("a flag after a pipe, which is the next command's", `x=$(printf a | grep a | tr -d x)`),
		Entry("a flag after a semicolon", `grep a /dev/null; echo -r`),
		Entry("a flag after an ampersand", `grep a /dev/null & echo -r`),
		Entry("a flag after a parenthesis that closes the command", `x=$(grep a /dev/null) -r`),
		Entry("a flag after a parenthesis that opens the next", `grep a /dev/null (echo -r)`),
		Entry("a form in a comment", "# sed -r is GNU, and so is grep -P"),
		Entry("a form in a quoted word that is not a command", `echo "sed -r and grep -P are GNU"`),
		Entry("the commands named and not run", `command -v sed grep >/dev/null`),
		Entry("a sed expression that ends in a word like the command", `x=$(printf a | sed 's/a/sed/')`),
		Entry("a POSIX form inside a double-quoted command substitution", `echo "$(sed -n -e 's/a/b/p' f)"`),
		Entry("text after a command substitution, which is text and not a command", `echo "$(true) sed -r and grep -P are text"`),
		Entry("sed -f, which POSIX defines", `x=$(printf a | sed -f /dev/null)`),
		Entry("a double-quoted expression with a POSIX form", `x=$(printf a | sed -e "s/a/b/")`),
	)
})
