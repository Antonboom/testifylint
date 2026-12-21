package analysisutil

import (
	"encoding/json"
	"strconv"
	"strings"
)

// IsJSONObjectOrArray returns true if the string contains a valid JSON object or array.
func IsJSONObjectOrArray(s string) bool {
	if unquoted, err := strconv.Unquote(s); nil == err {
		s = unquoted
	}
	s = strings.TrimSpace(s)
	if s == "" || (s[0] != '{' && s[0] != '[') {
		return false
	}
	return json.Valid([]byte(s))
}

// IsMultiDocumentYAML reports whether a YAML stream contains a second explicitly marked document.
// See https://yaml.org/spec/1.2.2/#912-document-markers.
func IsMultiDocumentYAML(s string) bool {
	seenDocument := false
	for line := range strings.SplitSeq(strings.ReplaceAll(s, "\r", "\n"), "\n") {
		line = strings.TrimPrefix(line, "\uFEFF")
		if isYAMLDocumentMarker(line, "---") {
			if seenDocument {
				return true
			}
			seenDocument = true
			continue
		}

		// A bare document begins with content, not comments or directives.
		if !seenDocument {
			content := strings.TrimSpace(line)
			if content != "" && !strings.HasPrefix(content, "#") &&
				!strings.HasPrefix(line, "%") && !isYAMLDocumentMarker(line, "...") {
				seenDocument = true
			}
		}
	}
	return false
}

func isYAMLDocumentMarker(line, marker string) bool {
	return strings.HasPrefix(line, marker) &&
		(len(line) == len(marker) || line[len(marker)] == ' ' || line[len(marker)] == '\t')
}
