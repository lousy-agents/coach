package reviewrecords

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Hit is one place that holds private data. It never carries the value.
type Hit struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

// privatePatterns err towards a hit: a record held back by mistake can be released, a published one cannot be recalled.
var privatePatterns = []struct {
	kind    string
	pattern *regexp.Regexp
}{
	{"token", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"token", regexp.MustCompile(`\b(?:gh[a-z]_|github_pat_|npm_|glpat-|AIza)[A-Za-z0-9_-]{20,}`)},
	{"token", regexp.MustCompile(`\b(?:AKIA|ASIA)[A-Z0-9]{16}\b`)},
	{"token", regexp.MustCompile(`\bxox[a-z]-[A-Za-z0-9-]{10,}`)},
	{"token", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}`)},
	{"token", regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._~+/-]{20,}`)},
	{"token", regexp.MustCompile(`(?i)(?:api_?-?key|secret|password|token)["']?\s*[:=]+\s*["'` + "`" + `][A-Za-z0-9._~+/=-]{20,}`)},
	{"token", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`)},
	{"account_identifier", regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)},
	{"account_identifier", regexp.MustCompile(`\b(?:user|org|acct)_[A-Za-z0-9]{16,}`)},
	{"home_path", regexp.MustCompile(`(?:^|[^\w.-])(?:/mnt)?(?:/[a-z])?[\\/]+(?:home|Users)[\\/]+[\w.-]`)},
	{"home_path", regexp.MustCompile(`(?:^|[^\w.-])/root/`)},
	{"home_path", regexp.MustCompile(`(?i)\b[a-z]:[\\/]+Users[\\/]+[\w.-]`)},
	{"home_path", regexp.MustCompile(`\bprojects[\\/]+-(?:home|Users)-`)},
}

var (
	emailAddress = regexp.MustCompile(`[A-Za-z0-9._+-]+(?:@|%40)(?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)
	// reservedDomain is RFC 2606: these names belong to nobody.
	reservedDomain = regexp.MustCompile(`(?i)(?:[@.]|%40)(?:example\.(?:com|net|org)|example|test|invalid|localhost)$`)
)

type scanner struct {
	known []string
	hits  []Hit
}

// scan finds private data in every string and key of a JSON document. known holds values that belong to this host,
// such as its account and user name, which no pattern could recognise.
func scan(data []byte, known []string) ([]Hit, error) {
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("scan for private data: %w", err)
	}
	s := scanner{known: known}
	s.walk(document, "")
	return s.hits, nil
}

func (s *scanner) walk(value any, path string) {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			before := len(s.hits)
			s.text(key, path)
			if len(s.hits) > before {
				key = "?"
			}
			s.walk(child, path+"/"+key)
		}
	case []any:
		for i, child := range value {
			s.walk(child, fmt.Sprintf("%s/%d", path, i))
		}
	case string:
		s.text(value, path)
		s.nested(value, path)
	}
}

// nested looks inside a string that is itself JSON, where an escape such as \u0040 hides a value from the patterns.
// Everything in it is reported at the string's own path.
func (s *scanner) nested(text, path string) {
	var document any
	if json.Unmarshal([]byte(text), &document) != nil {
		return
	}
	inner := scanner{known: s.known}
	inner.walk(document, "")
	for _, hit := range inner.hits {
		s.add(hit.Kind, path)
	}
}

func (s *scanner) text(text, path string) {
	for _, private := range privatePatterns {
		if private.pattern.MatchString(text) {
			s.add(private.kind, path)
		}
	}
	for _, address := range emailAddress.FindAllString(text, -1) {
		if !reservedDomain.MatchString(address) {
			s.add("address", path)
		}
	}
	lower := strings.ToLower(text)
	for _, value := range s.known {
		if strings.Contains(lower, strings.ToLower(value)) {
			s.add("known_value", path)
		}
	}
}

func (s *scanner) add(kind, path string) {
	if hit := (Hit{Kind: kind, Path: path}); !slices.Contains(s.hits, hit) {
		s.hits = append(s.hits, hit)
	}
}
