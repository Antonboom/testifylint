package requireerrorskiplogic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func updateResult(t *testing.T, result *int, err error) {
	assert.NoError(t, err) // want "require-error: for error assertions use require"
	*result = 42
}

func sendResult(t *testing.T, ch chan<- int, result int, err error) {
	if result != 0 {
		assert.NoError(t, err) // want "require-error: for error assertions use require"
	}
	ch <- result
}

func checkResult(t *testing.T, err, expectedErr error) {
	if err != nil {
		assert.ErrorIs(t, err, expectedErr)
		return
	}
	assert.NoError(t, err)
}

func checkGuard(t *testing.T, result *int, err error) {
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 42, *result)
}

func checkSwitch(t *testing.T, err error) {
	switch {
	case assert.NoError(t, err):
	default:
		t.Log(err)
	}
}

func checkBranch(t *testing.T, err, expectedErr error) {
	switch {
	case expectedErr == nil:
		assert.NoError(t, err)
	default:
		assert.ErrorIs(t, err, expectedErr) // want "require-error: for error assertions use require"
		t.Log(err)
	}
}

func readResult(t *testing.T, result *int, err error) int {
	assert.NoError(t, err) // want "require-error: for error assertions use require"
	return *result
}
