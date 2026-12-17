package comparesissue135

import (
	"math"
	"testing"
	tm "time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression tests for https://github.com/Antonboom/testifylint/issues/135:
// When an untyped constant appears in a binary expression, Go contextually types
// it to match the other operand. However, when passed as interface{} to a testify
// function the constant reverts to its default type (e.g. int), causing a runtime
// "Elements should be the same type" failure if the other operand has a different
// type (e.g. int32). The fix must cast the constant to the contextual type.
func TestComparesIssue135(t *testing.T) {
	var val int32

	// Untyped constants: math.MaxInt16 is untyped int (default int), but in the
	// binary expression it is contextually typed to int32. The fix must emit an
	// explicit int32(math.MaxInt16) cast so both arguments have the same runtime type.
	assert.True(t, val <= math.MaxInt16)  // want "compares: use assert\\.LessOrEqual"
	assert.True(t, val < math.MaxInt16)   // want "compares: use assert\\.Less"
	assert.True(t, val >= math.MinInt16)  // want "compares: use assert\\.GreaterOrEqual"
	assert.True(t, val > math.MinInt16)   // want "compares: use assert\\.Greater"
	assert.True(t, val == math.MaxInt16)  // want "compares: use assert\\.Equal"
	assert.True(t, val != math.MaxInt16)  // want "compares: use assert\\.NotEqual"
	assert.False(t, val <= math.MaxInt16) // want "compares: use assert\\.Greater"
	assert.False(t, val < math.MaxInt16)  // want "compares: use assert\\.GreaterOrEqual"
	assert.False(t, val >= math.MinInt16) // want "compares: use assert\\.Less"
	assert.False(t, val > math.MinInt16)  // want "compares: use assert\\.LessOrEqual"
	assert.False(t, val == math.MaxInt16) // want "compares: use assert\\.NotEqual"
	assert.False(t, val != math.MaxInt16) // want "compares: use assert\\.Equal"

	// Same-type comparisons: both operands are int32, no cast required.
	var other int32
	assert.True(t, val <= other)  // want "compares: use assert\\.LessOrEqual"
	assert.True(t, val < other)   // want "compares: use assert\\.Less"
	assert.True(t, val >= other)  // want "compares: use assert\\.GreaterOrEqual"
	assert.True(t, val > other)   // want "compares: use assert\\.Greater"
	assert.True(t, val == other)  // want "compares: use assert\\.Equal"
	assert.True(t, val != other)  // want "compares: use assert\\.NotEqual"
	assert.False(t, val <= other) // want "compares: use assert\\.Greater"
	assert.False(t, val < other)  // want "compares: use assert\\.GreaterOrEqual"
	assert.False(t, val >= other) // want "compares: use assert\\.Less"
	assert.False(t, val > other)  // want "compares: use assert\\.LessOrEqual"
	assert.False(t, val == other) // want "compares: use assert\\.NotEqual"
	assert.False(t, val != other) // want "compares: use assert\\.Equal"
}

func TestComparesIssue272(t *testing.T) {
	elapsed := tm.Minute
	assert.True(t, elapsed.Seconds() >= 1) // want "compares: use assert\\.GreaterOrEqual"
}

func TestComparesPreserveOperandTypes(t *testing.T) {
	value := int32(42)
	duration := tm.Second
	shift := uint(2)
	require.True(t, value <= math.MaxInt16)   // want "compares: use require\\.LessOrEqual"
	require.True(t, value <= (1<<10))         // want "compares: use require\\.LessOrEqual"
	assert.False(t, 3*7 > value)              // want "compares: use assert\\.LessOrEqual"
	assert.True(t, value >= 1<<shift)         // want "compares: use assert\\.GreaterOrEqual"
	assert.True(t, duration == 1_000_000_000) // want "compares: use assert\\.Equal"
}

func checkShadowedType(t *testing.T, value int32) {
	int32 := 1
	_ = int32
	assert.True(t, value <= 1<<10)
}

func checkConstantsThatCannotBeBoxed(t *testing.T) {
	assert.True(t, 1<<100 > 1)
	assert.True(t, 1.0000000000000001 > 1.0)
}

func TestComparesGeneric(t *testing.T) {
	checkGenericComparison(t, int32(42))
}

func checkGenericComparison[T ~int32](t *testing.T, value T) {
	assert.True(t, value < math.MaxInt16) // want "compares: use assert\\.Less"
}
