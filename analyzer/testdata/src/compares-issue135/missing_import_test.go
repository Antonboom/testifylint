package comparesissue135

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDurationWithoutImport(t *testing.T) {
	deadline, _ := t.Deadline()
	elapsed := deadline.Sub(deadline.Add(-1))
	assert.True(t, elapsed >= 1) // want "compares: use assert\\.GreaterOrEqual"
	assert.True(t, elapsed == 1) // want "compares: use assert\\.Equal"
}
