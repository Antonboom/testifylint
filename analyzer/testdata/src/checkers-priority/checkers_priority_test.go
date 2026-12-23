package checkerspriority

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckersPriority(t *testing.T) {
	var f float64
	var b bool

	// `empty` > `expected-actual` > `len`
	assert.Equal(t, len([]int{}), 0) // want "empty: use assert\\.Empty"
	assert.Equal(t, len([]int{}), 3) // want "expected-actual: need to reverse actual and expected values"

	// `float-compare` > `bool-compare` > `compares` > `expected-actual`
	require.True(t, 42.42 == f) // want "float-compare: use require\\.InEpsilon \\(or InDelta\\)"
	require.Equal(t, b, true)   // want "bool-compare: use require\\.True"
	require.True(t, b == true)  // want "bool-compare: need to simplify the assertion"
	require.False(t, b == b)    // want "compares: use require\\.NotEqual"

	// `encoded-compare` > `expected-actual` > `useless-assert`
	var actualYAML string
	const expectedYAML = "a: 1\n---\na: 2"
	assert.YAMLEq(t, actualYAML, expectedYAML)   // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"
	assert.YAMLEq(t, expectedYAML, expectedYAML) // want "encoded-compare: YAMLEq compares only the first document in a multi-document YAML stream"

	// `regexp` > `useless-assert`
	pattern := []byte("message")
	assert.Regexp(t, pattern, pattern) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
}
