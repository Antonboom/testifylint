package foo_test

import (
	foo "suite-consistency-internal-runner"
	"testing"
)

func TestExternal(t *testing.T) {
	foo.TestOld(t)
}
