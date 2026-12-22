package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// identify gives each finding its id, which places it, and its fingerprint, which does not: a hash of its rule, path,
// subject and evidence, and of how many findings before it in the file share all four, so it survives a move to
// another line and a change of wording, and two imports of one missing file keep different fingerprints (AC-2.4). That
// count is by position: deleting the first of two equal imports gives the one left the fingerprint the deleted one had
// (review round 1, L12).
func identify(found []Finding) {
	seen := map[string]int{}
	for i := range found {
		finding := &found[i]
		finding.ID = finding.RuleID + ":" + finding.Path
		if finding.Range != nil {
			finding.ID += ":" + strconv.Itoa(finding.Range.StartLine) + ":" + strconv.Itoa(finding.Range.StartColumn)
		}
		key := fingerprintKey(*finding)
		seen[string(key)]++
		sum := sha256.Sum256(appendLength(key, seen[string(key)]))
		finding.Fingerprint = hex.EncodeToString(sum[:16])
	}
}

// fingerprintKey writes each field the fingerprint covers with its length before it, so no two lists of fields write
// the same bytes. A finding about a whole file, which a presence rule gives, leaves out its evidence, the first file
// of the harness in path order, so adding another file of the harness keeps its fingerprint (review round 1, M7).
func fingerprintKey(finding Finding) []byte {
	evidence := finding.Evidence
	if finding.Range == nil {
		evidence = RepositoryText{}
	}
	var key []byte
	for _, field := range []string{
		finding.RuleID, finding.Path, finding.Subject.Text, strconv.FormatBool(finding.Subject.Truncated),
		evidence.Text, strconv.FormatBool(evidence.Truncated),
	} {
		key = append(appendLength(key, len(field)), field...)
	}
	return key
}

// appendLength appends n in decimal and a separator that no decimal digit is.
func appendLength(key []byte, n int) []byte {
	return append(strconv.AppendInt(key, int64(n), 10), ':')
}
