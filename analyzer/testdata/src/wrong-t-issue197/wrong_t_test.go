package wrongtissue197

import (
	std "testing"

	check "github.com/stretchr/testify/assert"
	. "github.com/stretchr/testify/require"
)

func TestWrongT(t *std.T) {
	type T = std.T
	var expected, actual int
	check.Equal(new(T), expected, actual) // want "wrong-t: do not pass freshly created testing\\.T"
	Equal(nil, expected, actual)          // want "wrong-t: do not pass nil as testing\\.T"

	a := check.New(t)
	r := New(t)
	t.Run("sub", func(child *std.T) {
		a.Equal(expected, actual) // want "wrong-t: assertion object a was created with outer scope's testing\\.T"
		r.Equal(expected, actual) // want "wrong-t: assertion object r was created with outer scope's testing\\.T"
	})

	// Non-assertion package functions do not have a TestingT argument.
	check.ObjectsAreEqual(nil, actual)
}
