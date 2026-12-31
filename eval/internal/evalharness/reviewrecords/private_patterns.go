package reviewrecords

import (
	"regexp"
	"strings"
)

// privatePatterns err towards a hit: a record held back by mistake can still be published later, and a published one
// cannot be recalled.
var privatePatterns = []struct {
	kind    string
	pattern *regexp.Regexp
}{
	{"token", regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{20,}|\bsk-[A-Za-z0-9_-]{20,}`)},
	{"token", regexp.MustCompile(`(?:gh[pousr]_|npm_|hf_)[A-Za-z0-9]{30,}`)},
	{"token", regexp.MustCompile(`github_pat_[A-Za-z0-9_]{30,}`)},
	{"token", regexp.MustCompile(`(?:glpat-|AIza)[A-Za-z0-9_-]{20,}`)},
	{"token", regexp.MustCompile(`[rs]k_live_[A-Za-z0-9]{20,}`)},
	{"token", regexp.MustCompile(`(?:AKIA|ASIA)[A-Z0-9]{16}`)},
	{"token", regexp.MustCompile(`xox[a-z]-[A-Za-z0-9-]{10,}`)},
	{"token", regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}`)},
	{"token", regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._~+/-]{20,}`)},
	{"token", regexp.MustCompile(`(?i)authorization["']?\s*[:=]\s*["']?basic\s+\S{8,}`)},
	{"token", regexp.MustCompile(`://[^/\s:@]*:[^/\s@]{3,}@`)},
	{"token", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`)},
	{"account_identifier", regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)},
	{"account_identifier", regexp.MustCompile(`\b(?:user|org|acct)[_-][A-Za-z0-9]{16,}`)},
	{"account_identifier", regexp.MustCompile(`\barn:aws[a-z-]*:[^:\s]*:[^:\s]*:[0-9]{12}:`)},
	{"home_path", regexp.MustCompile(`(?:^|[^\w.-])(?:[ab]|(?:/mnt)?/[a-z]|/var|/usr|/export|/data)?[\\/]+(?:home|Users)[\\/]+[\w.-]`)},
	{"home_path", regexp.MustCompile(`(?:^|[^\w-])-(?:home|Users)-\w`)},
	{"home_path", regexp.MustCompile(`(?:^|[^\w.-])/root(?:$|[^\w.-])`)},
}

var (
	secretAssignment = regexp.MustCompile(`(?i)(?:api[_-]?key|secret|passwo?r?d|token)[\w-]*["'` + "`" + `]?\s*[:=]+\s*(["'` + "`" + `]?)([A-Za-z0-9._~+/=-]{16,})`)
	emailAddress     = regexp.MustCompile(`[\p{L}\p{N}._+-]+@(?:[\p{L}\p{N}-]+\.)+\p{L}{2,}`)
	// reservedDomain is RFC 2606: these names belong to nobody.
	reservedDomain = regexp.MustCompile(`(?i)[@.](?:example\.(?:com|net|org)|example|test|invalid|localhost)$`)
)

// privateKinds lists the kinds of private data that the patterns find in text.
func privateKinds(text string) []string {
	var kinds []string
	for _, private := range privatePatterns {
		if private.pattern.MatchString(text) {
			kinds = append(kinds, private.kind)
		}
	}
	if assignsSecret(text) {
		kinds = append(kinds, "token")
	}
	for _, address := range emailAddress.FindAllString(text, -1) {
		if !reservedDomain.MatchString(address) && !strings.HasPrefix(address, "git@") {
			kinds = append(kinds, "address")
		}
	}
	return kinds
}

// assignsSecret tells a literal from code: an unquoted value counts only with a digit in it, because
// "token := issueSessionToken(ctx)" is not a secret.
func assignsSecret(text string) bool {
	for _, match := range secretAssignment.FindAllStringSubmatch(text, -1) {
		if match[1] != "" || strings.ContainsAny(match[2], "0123456789") {
			return true
		}
	}
	return false
}
