package policyproposal

import "slices"

// UnfollowedPackage is a package of the repository that a scan does not see when code imports it by name.
type UnfollowedPackage struct {
	Name string
	Dir  string
	// Imported is whether some file already imports it by name.
	Imported bool
}

// withholding drops the rules that forbid importing an unfollowed package, because a scan would not report a break
// of one by name. It returns the names of the packages that a person has to know about.
func (p Proposal) withholding(packages []UnfollowedPackage) (Proposal, []string) {
	prefixes := map[string]string{}
	for _, layer := range p.Layers {
		prefixes[layer.Name] = layer.Prefixes[0]
	}
	var names []string
	for _, pkg := range packages {
		breakable := func(rule Rule) bool {
			return within(prefixes[rule.To], pkg.Dir) && !within(prefixes[rule.From], pkg.Dir)
		}
		if pkg.Imported || slices.ContainsFunc(p.Rules, breakable) {
			names = append(names, pkg.Name)
		}
		p.notFollowed(prefixes, breakable)
		p.Rules = slices.DeleteFunc(slices.Clone(p.Rules), breakable)
	}
	p.Layers = layersNamedBy(p.Layers, p.Rules)
	slices.Sort(names)
	return p, slices.Compact(names)
}

func layersNamedBy(layers []Layer, rules []Rule) []Layer {
	return slices.DeleteFunc(slices.Clone(layers), func(layer Layer) bool {
		return !slices.ContainsFunc(rules, func(rule Rule) bool { return rule.From == layer.Name || rule.To == layer.Name })
	})
}

// notFollowed counts the pair of each rule that is withheld.
func (p *Proposal) notFollowed(prefixes map[string]string, withheld func(LayerRule) bool) {
	for _, rule := range p.Rules {
		if !withheld(rule) {
			continue
		}
		from, to := prefixes[rule.From], prefixes[rule.To]
		p.NotFollowed.add(min(from, to), max(from, to))
	}
}

// untracedSpecifiers is the specifiers that nothing accounts for, each once.
func untracedSpecifiers(files []File) []string {
	var specifiers []string
	for _, file := range files {
		specifiers = append(specifiers, file.Untraced...)
	}
	slices.Sort(specifiers)
	return slices.Compact(specifiers)
}
