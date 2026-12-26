package doctor

import "strings"

func (w *walker) referenceFinding(file walkedFile, ref reference) Finding {
	finding := newFinding(w.references.rule, file.path)
	finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
	at := ref.at
	finding.Range = &at
	finding.Subject, finding.Evidence = cutRepositoryText([]byte(ref.target)), cutRepositoryText([]byte(ref.evidence))
	text := linkText
	if ref.inFrontmatter {
		text = frontmatterValueText
	}
	finding.Problem, finding.Remediation = text.problem, text.remediation
	if strings.IndexByte(ref.address(w.chargeRead), '\\') >= 0 {
		finding.Remediation += backslashRemediation
	}
	if file.path != file.real {
		finding.Remediation += linkedFileRemediation
	}
	others, leftOut := otherPaths(w.references.paths[file.real], file.path, w.limits.MaxRelatedLocations)
	for _, other := range others {
		related := at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: other, Range: &related})
	}
	finding.RelatedLocationsLeftOut = leftOut
	return finding
}
