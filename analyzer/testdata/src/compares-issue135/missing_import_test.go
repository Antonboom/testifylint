package comparesissue135

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkDurationWithoutImport(t *testing.T) {
	deadline, _ := t.Deadline()
	elapsed := deadline.Sub(deadline)
	assert.True(t, elapsed >= 1)
}
