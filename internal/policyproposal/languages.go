package policyproposal

// SourceCounts is how many source files of each language are the project's own.
type SourceCounts struct {
	Go         int
	TypeScript int
}

// OtherLanguage is a language the repository holds that a proposal does not read.
type OtherLanguage struct {
	Language string
	Files    int
}

// primary is the language with more source files, Go on a tie.
func (c SourceCounts) primary() string {
	if c.TypeScript > c.Go {
		return languageTypeScript
	}
	return languageGo
}

func (c SourceCounts) besides(language string) []OtherLanguage {
	other := OtherLanguage{Language: languageTypeScript, Files: c.TypeScript}
	if language == languageTypeScript {
		other = OtherLanguage{Language: languageGo, Files: c.Go}
	}
	if other.Files == 0 {
		return nil
	}
	return []OtherLanguage{other}
}
