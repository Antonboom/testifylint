package uselessassert_test

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	req "github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type (
	label      string
	labelAlias = label
	buffer     []byte
	bufAlias   = buffer
	failure    struct{}
)

func (failure) Error() string { return "failed" }

func TestNonNillable(t *testing.T) {
	assert.Nil(t, false)                            // want "useless-assert: meaningless assertion"
	assert.Nilf(t, labelAlias("ok"), "%s", "label") // want "useless-assert: meaningless assertion"
	req.NotNil(t, [1]int{})                         // want "useless-assert: meaningless assertion"
	req.NotNilf(t, failure{}, "%s", "failure")      // want "useless-assert: meaningless assertion"
	req.NotNil(t, uintptr(0))                       // want "useless-assert: meaningless assertion"
}

func checkNillable(t *testing.T, value any, err error, ptr *int, raw unsafe.Pointer,
	items bufAlias, lookup map[string]int, ready chan bool, fn func(),
) {
	assert.Nil(t, value)
	req.NotNil(t, err)
	assert.Nil(t, ptr)
	req.NotNil(t, raw)
	assert.Nil(t, items)
	req.NotNil(t, lookup)
	assert.Nil(t, ready)
	req.NotNil(t, fn)
}

func checkTypeParameter[T ~int | ~[]byte](t *testing.T, value T) {
	assert.Nil(t, value)
	req.NotNil(t, value)
}

func checkMultiResult(args func() (assert.TestingT, *int)) {
	assert.Nil(args())
}

type nilAssertionSuite struct{ suite.Suite }

func (s *nilAssertionSuite) TestNonNillable() {
	s.Nil(42)                // want "useless-assert: meaningless assertion"
	s.Require().NotNil("ok") // want "useless-assert: meaningless assertion"
}
