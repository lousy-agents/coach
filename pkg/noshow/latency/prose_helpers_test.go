package latency_test

import (
	"fmt"
	"strings"
)

// prose is an instruction file as people write them: headings, lists, code, a web address and a name after an @.
func prose(title string, lines int) string {
	text := new(strings.Builder)
	fmt.Fprintf(text, "# %s\n\n", title)
	for line := range lines {
		switch line % 10 {
		case 0:
			fmt.Fprintf(text, "\n## Part %d\n\n", line/10+1)
		case 3:
			text.WriteString("- See [the guide](https://example.com/guide) before you change how orders are paid.\n")
		case 5:
			text.WriteString("- Run `npm test -- --run` after *every* change, and ask @maria when it fails twice.\n")
		case 8:
			text.WriteString("\n```sh\nnpm run build && npm test\n```\n\n")
		default:
			text.WriteString("- Keep functions small, name them for what they do, and write the test first.\n")
		}
	}
	return text.String()
}
