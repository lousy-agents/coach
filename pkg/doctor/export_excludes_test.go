package doctor

import "context"

// ExcludeAnswers returns the different answers that patterns give about paths, over every folder the repository may lie
// in, and whether those are all.
func ExcludeAnswers(patterns, paths []string) (answers [][]bool, known bool) {
	readings, known := excludesOf(patterns).inEachFolder(paths, neverStop)
	for _, reading := range readings {
		answer := make([]bool, len(paths))
		for i, path := range paths {
			answer[i] = reading.exclude(path, neverStop)
		}
		answers = append(answers, answer)
	}
	return answers, known
}

// ExcludedIn reports whether patterns take in each of paths in a repository at folder, such as /home/me/app.
func ExcludedIn(patterns []string, folder string, paths []string) []bool {
	excludes := excludesOf(patterns)
	for i, pattern := range excludes.patterns {
		excludes.above[i] = pattern.steps.after(folder, neverStop)
	}
	answer := make([]bool, len(paths))
	for i, path := range paths {
		answer[i] = excludes.exclude(path, neverStop)
	}
	return answer
}

func neverStop() bool { return true }

func excludesOf(patterns []string) claudeExcludes {
	excludes := claudeExcludes{}
	for _, text := range patterns {
		pattern, known := newExcludePattern(text, neverStop)
		if !known {
			panic("the library does not read " + text)
		}
		excludes.add(pattern, unknownFolder, neverStop)
	}
	return excludes
}

// ReadsExclude reports whether the library reads the pattern.
func ReadsExclude(text string) bool {
	_, known := newExcludePattern(text, neverStop)
	return known
}

// RunAt runs in with the repository at folder, such as /home/me/app, for what claudeMdExcludes matches.
func RunAt(in Input, folder string) Report {
	var a analyzer
	report, _, err := a.runListening(context.Background(), in, hearing{folder: folder})
	if err != nil {
		panic(err)
	}
	return report
}
