package noshow_test

import (
	"math/rand/v2"
	"strings"
)

// randomInstructions returns up to three lines that name one of paths, or a file that is not there, in one of the ways that
// a rule looks for.
func randomInstructions(random *rand.Rand, folder string, paths []string) string {
	text := ""
	switch random.IntN(5) {
	case 0:
		text = pickOne(random, []string{"---\npaths: [\"src/**\"]\n---\n", "---\npaths: 3\n---\n", "---\napplyTo: \"**/*.go\"\n---\n", "---\napplyTo: \"\"\n---\n", "---\napplyTo: \"a\", \"b\"\n---\n", "---\npaths: [\"./src/**\"]\n---\n", "---\napplyTo:\n  - \"a\"\n---\n", "---\n: [\n---\n"})
	case 1:
		return pickOne(random, []string{"\xff\xfe", "fine\n"})
	}
	for range random.IntN(4) {
		fromRoot := pickOne(random, append(paths, "gone.md", "docs/gone.md", "p", "/abs.md", "m/x.md"))
		target := relativeTo(folder, fromRoot)
		text += pickOne(random, []string{"@%\n", "@%\n", "@./%\n", "see @% now\n", "[a](%)\n", "`@%`\n", "@/%\n", "@~/%\n", "@../%\n", "@/&\n", "(@%)\n", "\"@%\"\n", "@%。\n", "@&\n",
			"\n<rules>\n@%\n</rules>\n\n", "@%:12\n", "see @&:12\n", "@%'s\n", "see @&'s\n", "@%,@docs/x.md\n", "@x.md,@%\n", "@y.md,@gone.md,@%\n"})
		text = strings.NewReplacer("%", target, "&", strings.TrimPrefix(fromRoot, "/")).Replace(text)
	}
	return text
}

// relativeTo returns target, a path from the root, as a file in folder names it.
func relativeTo(folder, target string) string {
	if strings.HasPrefix(target, "/") {
		return target
	}
	if folder == "." {
		return target
	}
	if below, isBelow := strings.CutPrefix(target, folder+"/"); isBelow {
		return below
	}
	return strings.Repeat("../", strings.Count(folder, "/")+1) + target
}
