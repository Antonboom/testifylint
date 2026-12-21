package encodedcompareissue265

import (
	"strings"
	"testing"

	a "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type yamlString = string

const (
	singleYAML            = "---\nname: Spielberg\n"
	multiYAML  yamlString = "name: Spielberg\n---\nname: Jaws\n"
)

func TestMultiDocumentYAML(t *testing.T) {
	a.YAMLEq(t, multiYAML, singleYAML)                                  // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
	require.YAMLEq(t, singleYAML, multiYAML)                            // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
	a.YAMLEqf(t, "---\na: 1\n---\na: 2", singleYAML, "unexpected YAML") // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
	require.New(t).YAMLEq(singleYAML, "a: 1\n"+"---\na: 2")             // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"

	// Regression for the original report with string constants.
	const expectedYaml = `name: Spielberg
---
name: Jaws`
	const actualYaml = `name: Spielberg
---
name: E.T.`
	a.YAMLEq(t, expectedYaml, actualYaml) // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
}

func TestSingleDocumentYAML(t *testing.T) {
	a.YAMLEq(t, singleYAML, "name: Spielberg")
	a.YAMLEq(t, "# comment\n---\nname: Spielberg\n...\n# comment", singleYAML)
	a.YAMLEq(t, "text: |\n  ---\n  second line", "text: |\n  ---\n  second line")
	a.YAMLEq(t, "---hello", "---hello")

	// Variable values are unknown to the checker.
	yaml := multiYAML
	a.YAMLEq(t, yaml, singleYAML)
}

func TestEqualOnMultiDocumentYAML(t *testing.T) {
	a.Equal(t, multiYAML, singleYAML)
	require.EqualValues(t, singleYAML, multiYAML)
	a.Exactly(t, multiYAML, singleYAML)
	a.Equal(t, []byte(multiYAML), []byte(singleYAML))
	a.Equal(t, strings.TrimSpace(multiYAML), singleYAML)

	// The YAML-named constant would otherwise trigger a suggestion to use YAMLEq.
	const expectedYaml = multiYAML
	a.Equal(t, expectedYaml, singleYAML)
}

func compareGeneric[T ~string](t *testing.T, actual T) {
	a.YAMLEq(t, multiYAML, string(actual)) // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
	a.YAMLEq(t, singleYAML, string(actual))
}
