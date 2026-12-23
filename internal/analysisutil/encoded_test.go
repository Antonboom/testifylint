package analysisutil_test

import (
	"testing"

	"github.com/Antonboom/testifylint/internal/analysisutil"
)

func TestIsJSONObjectOrArray(t *testing.T) {
	cases := []struct {
		in       string
		expected bool
	}{
		{
			in:       `[{"name": "values-files", "array": ["values-dev.yaml"]}, {"name": "helm-parameters", "map": {"image.tag": "v1.2.3"}}]`,
			expected: true,
		},
		{
			in:       `{"labels":{"aaa":"111"},"annotations":{"ccc":"333"}}`,
			expected: true,
		},
		{
			in:       "{\"message\":\"No user was found in the LDAP server(s) with that username\"}",
			expected: true,
		},
		{
			in:       `"{\n  \"first\": \"Tobi\",\n  \"last\": \"Ferret\"\n}"`,
			expected: true,
		},
		{
			in:       `"{\"message\":\"No user was found in the LDAP server(s) with that username\"}"`,
			expected: true,
		},
		{
			in:       `{"uuid": "b65b1a22-db6d-4f5a-9b3d-7302368a82e6"}`,
			expected: true,
		},
		{
			in:       `[{}]`,
			expected: true,
		},
		{
			in:       `apiVersion: 3`,
			expected: false,
		},
		{
			in:       `{{ .TemplateVar }}`,
			expected: false,
		},
		{
			in:       `{{-.TemplateVar}}`,
			expected: false,
		},
		{
			in:       `application/json`,
			expected: false,
		},
		{
			in:       `42`,
			expected: false,
		},
		{
			in:       `true`,
			expected: false,
		},
		{
			in:       `null`,
			expected: false,
		},
	}

	for _, tt := range cases {
		t.Run("", func(t *testing.T) {
			isJSON := analysisutil.IsJSONObjectOrArray(tt.in)
			if isJSON != tt.expected {
				t.FailNow()
			}
		})
	}
}

func TestIsMultiDocumentYAML(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		expected bool
	}{
		{"empty", "\n# comment\n", false},
		{"bare document", "a: 1\n", false},
		{"explicit document", "---\na: 1\n", false},
		{"explicit empty document", "---\n# comment\n", false},
		{"leading comment", "# comment\n---\na: 1\n", false},
		{"leading comments and directives", "# comment\n%YAML 1.1\n---\na: 1\n", false},
		{"document end", "a: 1\n...\n# comment\n", false},
		{"literal block scalar", "a: |\n  line 1\n  ---\n  line 3\n", false},
		{"folded block scalar", "a: >\n  line 1\n  ---\n  line 3\n", false},
		{"plain scalar", "---hello\n---world\n", false},
		{"quoted marker", "a: '---'\n", false},
		{"bare and explicit documents", "a: 1\n---\na: 2\n", true},
		{"two explicit documents", "---\na: 1\n---\na: 2\n", true},
		{"inline content and comments", "--- # comment\na: 1\n--- b\n", true},
		{"empty second document", "a: 1\n---", true},
		{"two empty documents", "---\n---\n", true},
		{"document end and directives", "a: 1\n...\n%YAML 1.1\n---\na: 2\n", true},
		{"CRLF", "a: 1\r\n---\r\na: 2", true},
		{"CR", "a: 1\r---\ra: 2", true},
		{"BOM and one document", "\uFEFF---\na: 1\n", false},
		{"BOM and two documents", "\uFEFF---\na: 1\n---\na: 2\n", true},
		{"BOM before second document", "a: 1\n...\n\uFEFF---\na: 2\n", true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := analysisutil.IsMultiDocumentYAML(tt.in); got != tt.expected {
				t.Fatalf("IsMultiDocumentYAML(%q) = %t, want %t", tt.in, got, tt.expected)
			}
		})
	}
}
