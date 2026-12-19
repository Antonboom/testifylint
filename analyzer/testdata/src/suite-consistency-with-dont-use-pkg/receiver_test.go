package suiteconsistency

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type AssertionSuite struct{ suite.Suite }

func (x *AssertionSuite) TestPackageAssertion() { // want "suite-consistency: suite receiver name x does not match configured name s"
	assert.Equal(x.T(), 42, result()) // want "suite-dont-use-pkg: use x.Equal"
}

func (x *AssertionSuite) TestSuiteAssertion() { // want "suite-consistency: suite receiver name x does not match configured name s"
	x.Equal(42, result())
}

func TestStandalone(t *testing.T) {
	assert.Equal(t, 42, result())
}

func result() int { return 42 }
