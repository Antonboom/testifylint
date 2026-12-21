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
		if !seenDocument {
			// The first document begins with content or an explicit start marker.
			content := strings.TrimSpace(line)
			seenDocument = content != "" && !strings.HasPrefix(content, "#") &&
				!strings.HasPrefix(line, "%") && !isYAMLDocumentMarker(line, "...")
		} else if isYAMLDocumentMarker(line, "---") {
			return true
		}
	}
	return false
}

func isYAMLDocumentMarker(line, marker string) bool {
	rest, ok := strings.CutPrefix(line, marker)
	return ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t')
}
