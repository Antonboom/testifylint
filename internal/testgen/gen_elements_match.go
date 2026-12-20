package main

import (
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type ElementsMatchTestsGenerator struct{}

func (ElementsMatchTestsGenerator) Checker() checkers.Checker {
	return checkers.NewElementsMatch()
}

func (g ElementsMatchTestsGenerator) TemplateData() any {
	name := g.Checker().Name()

	return struct {
		CheckerName CheckerName
		Report      string
	}{
		CheckerName: CheckerName(name),
		Report:      name + ": consider %s for order-independent comparison",
	}
}

func (ElementsMatchTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("ElementsMatchTestsGenerator.ErroredTemplate").
		Funcs(fm).Parse(elementsMatchTestTmpl))
}

func (ElementsMatchTestsGenerator) GoldenTemplate() Executor { return nil }

const elementsMatchTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"cmp"
	"slices"
	sl "slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func {{ .CheckerName.AsTestName }}(t *testing.T) {
	var a, b, c []int

	// Invalid.
	{
		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, slices.Equal(a, b)) // want {{ QuoteReport (printf .Report "assert.ElementsMatch") }}

		slices.Sort(b)
		slices.Sort(a)
		require.True(t, slices.Equal(a, b)) // want {{ QuoteReport (printf .Report "require.ElementsMatch") }}

		slices.Sort(a)
		slices.Sort(b)
		assert.Truef(t, slices.Equal(b, a), "elements should match %d and %d", len(a), len(b)) // want {{ QuoteReport (printf .Report "assert.ElementsMatchf") }}

		sl.Sort(a)
		sl.Sort(b)
		assert.True(t, sl.Equal(a, b), "elements should match") // want {{ QuoteReport (printf .Report "assert.ElementsMatch") }}

		r := require.New(t)
		slices.Sort[[]int](a)
		slices.Sort[[]int, int](b)
		r.True(slices.Equal[[]int, int](a, b)) // want {{ QuoteReport (printf .Report "r.ElementsMatch") }}
	}

	// Valid.
	{
		assert.ElementsMatch(t, a, b)
		assert.True(t, slices.Equal(a, b))

		slices.Sort(a)
		assert.True(t, slices.Equal(a, b))

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, slices.Equal(a, c))

		slices.Sort(a)
		slices.Sort(a)
		assert.True(t, slices.Equal(a, a))

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, slices.Equal(a, a))

		slices.Sort(a)
		slices.Sort(b)
		assert.Equal(t, a, b)

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, a[0] == b[0])

		slices.SortFunc(a, cmp.Compare[int])
		slices.Sort(b)
		assert.True(t, slices.Equal(a, b))

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, slices.EqualFunc(a, b, func(a, b int) bool { return a == b }))

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, len(a) > 0)
		assert.True(t, slices.Equal(a, b))

		// The calls can return different slices each time.
		get := func() []int { return a }
		slices.Sort(get())
		slices.Sort(b)
		assert.True(t, slices.Equal(get(), b))

		// Same spelling, different functions.
		sl := fakeSlices{}
		sl.Sort(a)
		sl.Sort(b)
		assert.True(t, slices.Equal(a, b))

		slices.Sort(a)
		slices.Sort(b)
		assert.True(t, sl.Equal(a, b))

		// An element-wise comparison may have its own semantics.
		require.Equal(t, len(a), len(b))
		sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
		sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
		for i := range b {
			assert.Equal(t, a[i], b[i])
		}
	}
}

type fakeSlices struct{}
func (fakeSlices) Sort([]int) {}
func (fakeSlices) Equal([]int, []int) bool { return false }

type (
	intSlice []int
	intSliceAlias = []int
)

func checkNamedSlices(t *testing.T, a, b intSlice) {
	slices.Sort(a)
	slices.Sort(b)
	assert.True(t, slices.Equal(a, b)) // want {{ QuoteReport (printf .Report "assert.ElementsMatch") }}
}

func checkAliasedSlices(t *testing.T, a, b intSliceAlias) {
	slices.Sort(a)
	slices.Sort(b)
	assert.True(t, slices.Equal(a, b)) // want {{ QuoteReport (printf .Report "assert.ElementsMatch") }}
}

func checkGenericSlices[S ~[]E, E cmp.Ordered](t *testing.T, a, b S) {
	slices.Sort(a)
	slices.Sort(b)
	assert.True(t, slices.Equal(a, b)) // want {{ QuoteReport (printf .Report "assert.ElementsMatch") }}
}
`
