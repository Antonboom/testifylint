//go:build go1.27

package staticcallee

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type genericHelper struct{}

func (genericHelper) check[T, U any](t *testing.T, _ T, _ U) {
	require.NoError(t, nil)
}

func (h genericHelper) indirect[T any](t *testing.T, v T) {
	h.check[T, int](t, v, 0)
}

func (h genericHelper) cycleA[T any](t *testing.T, n int, v T) {
	if n > 0 {
		h.cycleB[T](t, n-1, v)
	}
	require.NoError(t, nil)
}

func (h genericHelper) cycleB[T any](t *testing.T, n int, v T) {
	if n > 0 {
		h.cycleA[T](t, n-1, v)
	}
}

func TestGenericMethods(t *testing.T) {
	h := genericHelper{}

	go h.check[int, string](t, 1, "") // want "go-require: .* contains assertions"
	go h.check(t, 1, "") // want "go-require: .* contains assertions"
	go (h.check[int, string])(t, 1, "") // want "go-require: .* contains assertions"
	go genericHelper.check[int, string](h, t, 1, "") // want "go-require: genericHelper\\.check\\[int, string\\] contains assertions that must only be used in the goroutine running the test function"
	go h.indirect[int](t, 1) // want "go-require: .* contains assertions"
	go h.cycleA[int](t, 2, 1) // want "go-require: .* contains assertions"
	go h.cycleB[int](t, 2, 1) // want "go-require: .* contains assertions"

	h.check[int, string](t, 1, "")
	h.indirect[int](t, 1)
}
