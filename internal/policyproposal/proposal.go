// Package policyproposal derives a proposed layer policy from the imports a repository's source files have. It is pure:
// its caller reads the repository, and it decides which import directions are worth proposing as rules.
package policyproposal

// File is one source file the caller counts as the project's own: committed, not vendored and not a test file.
type File struct {
	// Path is repository-relative and slash-separated.
	Path string
	// Imports holds one entry per import statement that names the project's own code: the repository-relative directory
	// of the package or file it imports.
	Imports []string
	// Unseen holds the package directories that the file imports by name where a scan does not follow the import. No
	// rule may contradict one, and none may rest on one.
	Unseen []string
	// Untraced holds the specifiers the file imports that reach no file and that nothing accounts for, so that they
	// may name any package.
	Untraced []string
	// Package is the repository-relative directory of the npm package below the repository root that holds the file,
	// "" where none does. A workspace root is not one: it holds packages.
	Package string
	// Main is whether the file's package clause says main, which no Go code can import.
	Main bool
	// Conditional is whether some build configuration leaves the file out.
	Conditional bool
}

// Proposal is the rules the imports support. Layers are sorted by name, and rules by the layers they name.
type Proposal struct {
	Layers []Layer
	Rules  []Rule
	// Cycles are the unit pairs that depend on each other, and Unrelated those where neither reaches the other through
	// units, though one may still depend on the other through code in no unit. Neither gets a rule.
	Cycles    Pairs
	Unrelated Pairs
	// NotFollowed are the pairs of different packages with an import between them that a scan does not follow, or
	// may be one, so that no rule is proposed and neither is said to be free of the other.
	NotFollowed Pairs
}

// Layer is a unit that at least one rule names.
type Layer struct {
	Name     string   `json:"name"`
	Prefixes []string `json:"prefixes"`
}

// Rule says that the layer From must not import the layer To.
type Rule struct {
	From string
	To   string
	// Chain is the shortest import chain from the unit of To to the unit of From, the reason for the rule.
	Chain []string
	// Weak is true when some step of the chain rests on a single import statement.
	Weak bool
	// CompilerEnforced is true when Go already rejects every import the rule forbids.
	CompilerEnforced bool
}

// Pairs counts unit pairs and holds the first few in order.
type Pairs struct {
	Count  int
	Sample [][2]string
}

const sampledPairs = 5

func (p *Pairs) add(a, b string) {
	p.Count++
	if len(p.Sample) < sampledPairs {
		p.Sample = append(p.Sample, [2]string{a, b})
	}
}
