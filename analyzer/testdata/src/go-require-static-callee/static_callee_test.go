package staticcallee

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type helper[T any] struct{}

func (helper[T]) check(t *testing.T) {
	require.NoError(t, nil)
}

func check[T, U any](t *testing.T, _ T, _ U) {
	require.NoError(t, nil)
}

func TestStaticCalls(t *testing.T) {
	h := helper[int]{}

	go h.check(t) // want "go-require: .* contains assertions that must only be used in the goroutine running the test function"
	go (h.check)(t) // want "go-require: .* contains assertions"
	go helper[int].check(h, t) // want "go-require: .* contains assertions"
	go check[int, string](t, 1, "") // want "go-require: .* contains assertions"
	go (check[int, string])(t, 1, "") // want "go-require: .* contains assertions"
	go check(t, 1, "") // want "go-require: .* contains assertions"

	// A dynamically dispatched call has no statically known declaration.
	var dynamic interface{ check(*testing.T) } = h
	go dynamic.check(t)
	callback := h.check
	go callback(t)

	h.check(t)
	(check[int, string])(t, 1, "")
}

func cycleA(t *testing.T, n int) {
	if n > 0 {
		cycleB(t, n-1)
	}
	require.NoError(t, nil)
}

func cycleB(t *testing.T, n int) {
	if n > 0 {
		cycleA(t, n-1)
	}
}

func safeCycleA(t *testing.T, n int) {
	if n > 0 {
		safeCycleB(t, n-1)
	}
}

func safeCycleB(t *testing.T, n int) {
	if n > 0 {
		safeCycleA(t, n-1)
	}
}

func TestCycles(t *testing.T) {
	go cycleA(t, 2) // want "go-require: cycleA contains assertions"
	go cycleB(t, 2) // want "go-require: cycleB contains assertions"
	go safeCycleA(t, 2)
	go safeCycleB(t, 2)
}

func TestWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	(wg.Go)(func() {
		require.NoError(t, nil) // want "go-require: require must only be used in the goroutine running the test function"
	})
	((*sync.WaitGroup).Go)(&wg, func() {
		require.NoError(t, nil) // want "go-require: require must only be used in the goroutine running the test function"
	})

	(wg.Go)(func() {
		assert.NoError(t, nil)
		t.Log("continue")
	})
}

type subtestSuite struct{ suite.Suite }

func (s *subtestSuite) TestParenthesizedSubtest() {
	go func() {
		(s.Run)("subtest", func() {
			s.Require().NoError(nil)
		})
	}()
}
