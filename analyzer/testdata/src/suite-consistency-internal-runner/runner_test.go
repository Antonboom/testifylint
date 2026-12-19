package foo

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type FooSuite struct{ suite.Suite }

func TestOld(t *testing.T) { // want "suite-consistency: suite test function name TestOld does not match suite name"
	suite.Run(t, new(FooSuite))
}
