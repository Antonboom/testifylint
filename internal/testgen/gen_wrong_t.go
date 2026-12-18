package main

import (
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type WrongTTestsGenerator struct{}

func (WrongTTestsGenerator) Checker() checkers.Checker {
	return checkers.NewWrongT()
}

func (g WrongTTestsGenerator) TemplateData() any {
	var (
		checker     = g.Checker().Name()
		nilReport   = QuoteReport(checker + ": do not pass nil as testing.T")
		freshReport = QuoteReport(checker + ": do not pass freshly created testing.T")
	)

	return struct {
		CheckerName CheckerName
		NilReport   string
		FreshReport string
		Checker     string
	}{
		CheckerName: CheckerName(checker),
		NilReport:   nilReport,
		FreshReport: freshReport,
		Checker:     checker,
	}
}

func (WrongTTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("WrongTTestsGenerator.ErroredTemplate").
		Funcs(fm).
		Parse(wrongTTestTmpl))
}

func (WrongTTestsGenerator) GoldenTemplate() Executor {
	// No autofix available for these issues.
	return nil
}

const wrongTTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Case 1: nil testing.T passed to package-level assertions.
func {{ .CheckerName.AsTestName }}_NilT(t *testing.T) {
	var err error
	var result int

	assert.Equal(nil, 0, result)         // want {{ $.NilReport }}
	assert.NoError(nil, err)             // want {{ $.NilReport }}
	assert.New(nil)                      // want {{ $.NilReport }}
	var typedNil *testing.T
	require.NoError(typedNil, err)       // want {{ $.NilReport }}
	assert.Equal((*testing.T)(nil), 0, result) // want {{ $.NilReport }}
	assert.Equal(assert.TestingT(nil), 0, result) // want {{ $.NilReport }}
	require.Equal(nil, 0, result)        // want {{ $.NilReport }}
	require.NoError(nil, err)            // want {{ $.NilReport }}

	// Valid: nil can be shadowed by a real T.
	{
		nil := t
		assert.Equal(nil, 0, result)
	}

	// Valid – using the test's t.
	assert.Equal(t, 0, result)
	assert.NoError(t, err)
	require.Equal(t, 0, result)
	require.NoError(t, err)

	t.Run("sub", func(t *testing.T) {
		assert.Equal(t, 0, result)
		require.NoError(t, err)
	})
}

// Case 2: freshly created testing.T passed to package-level assertions.
func {{ .CheckerName.AsTestName }}_FreshT(t *testing.T) {
	var err error
	var result int

	assert.Equal(&testing.T{}, 0, result)    // want {{ $.FreshReport }}
	assert.NoError(new(testing.T), err)       // want {{ $.FreshReport }}
	require.Equal(&testing.T{}, 0, result)   // want {{ $.FreshReport }}
	require.NoError(new(testing.T), err)      // want {{ $.FreshReport }}

	u := &testing.T{}
	assert.Equal(u, 0, result) // want {{ $.FreshReport }}
	require.Equal(u, 0, result) // want {{ $.FreshReport }}

	var aliasT = &testing.T{}
	alias := aliasT
	assert.Equal(alias, 0, result) // want {{ $.FreshReport }}
	type T = testing.T
	assert.Equal(&T{}, 0, result) // want {{ $.FreshReport }}
	require.NoError(new(T), err) // want {{ $.FreshReport }}

	v := new(testing.T)
	assert.NoError(v, err) // want {{ $.FreshReport }}
	require.NoError(v, err) // want {{ $.FreshReport }}

	// Valid – fresh variable reassigned to a real t before use.
	w := &testing.T{}
	w = t
	assert.Equal(w, 0, result)
	require.NoError(w, err)

	// The variable might hold a real T after a conditional assignment.
	x := new(testing.T)
	if result > 0 { x = t }
	assert.Equal(x, 0, result)

	y := &testing.T{}
	y, another := t, result
	assert.Equal(y, 0, another)

	z := new(testing.T)
	setT(&z, t)
	assert.Equal(z, 0, result)
}

func setT(dst **testing.T, src *testing.T) { *dst = src }

// Case 3: assertion object created with outer t used inside t.Run subtest.
func {{ .CheckerName.AsTestName }}_Scope(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)

	var err error
	var result int

	// Valid – used in same scope.
	a.Equal(0, result)
	r.NoError(err)

	cases := []struct{ Name string }{}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			a.Equal(0, result)  // want {{ QuoteReport (printf "%s: assertion object a was created with outer scope's testing.T" $.Checker) }}
			r.NoError(err)      // want {{ QuoteReport (printf "%s: assertion object r was created with outer scope's testing.T" $.Checker) }}

			// Valid – created inside this subtest.
			subA := assert.New(t)
			subA.Equal(0, result)
		})
	}

	t.Run("single", func(t *testing.T) {
		a.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object a was created with outer scope's testing.T" $.Checker) }}

		// Nested subtest – a is still from outer scope.
		t.Run("nested", func(t *testing.T) {
			a.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object a was created with outer scope's testing.T" $.Checker) }}

			// Valid – b is created inside this nested subtest.
			b := assert.New(t)
			b.Equal(0, result)
		})
	})

	// Rebound to outer t (not the callback's t): still an error because the
	// rebinding does not use the subtest's own t.
	outerT := t
	t.Run("rebind-wrong-t", func(t *testing.T) {
		a = assert.New(outerT)
		a.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object a was created with outer scope's testing.T" $.Checker) }}
	})
}

// Valid uses: object-style calls (no t argument needed), or t from same scope.
func {{ .CheckerName.AsTestName }}_Valid(t *testing.T) {
	var err error
	var result int

	a := assert.New(t)
	r := require.New(t)

	a.Equal(0, result)
	r.NoError(err)

	t.Run("sub", func(t *testing.T) {
		assert.Equal(t, 0, result)
		require.NoError(t, err)

		inner := assert.New(t)
		inner.Equal(0, result)
	})

	// Valid: a custom TestingT or a fake Run method does not establish a subtest binding.
	fake := &fakeTestingT{}
	custom := assert.New(fake)
	t.Run("custom", func(child *testing.T) { custom.Equal(0, result) })
	parent := assert.New(t)
	fake.Run("not-a-subtest", func(child *testing.T) { parent.Equal(0, result) })

	// Valid – outer-scope assertion object rebound to subtest's t before use.
	t.Run("rebound", func(t *testing.T) {
		a = assert.New(t)
		r = require.New(t)
		a.Equal(0, result)
		r.NoError(err)
	})
}

func {{ .CheckerName.AsTestName }}_AliasesAndBindings(t *testing.T) {
	var result int
	a := assert.New(t)
	var alias = a
	parent := t
	t.Run("child", func(child *testing.T) {
		alias.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object alias was created with outer scope's testing.T" $.Checker) }}
		bad := assert.New(parent)
		bad.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object bad was created with outer scope's testing.T" $.Checker) }}
		good := assert.New(child)
		good.Equal(0, result)
		child.Run("nested", func(grandchild *testing.T) {
			good.Equal(0, result) // want {{ QuoteReport (printf "%s: assertion object good was created with outer scope's testing.T" $.Checker) }}
		})
	})
}

func {{ .CheckerName.AsTestName }}_UnknownRebinding(t *testing.T) {
	var result int
	a := assert.New(t)
	t.Run("conditional", func(child *testing.T) {
		if result == 0 { a = assert.New(child) }
		a.Equal(0, result)
	})

	b := assert.New(t)
	t.Run("escape", func(child *testing.T) {
		setAssertion(&b, child)
		b.Equal(0, result)
	})
}

func setAssertion(dst **assert.Assertions, t *testing.T) { *dst = assert.New(t) }

type fakeTestingT struct { testing.TB }

func (*fakeTestingT) Run(string, func(*testing.T)) {}
`
