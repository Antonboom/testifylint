package suite_consistency_custom_test

import (
	"testing"

	testifysuite "github.com/stretchr/testify/suite"
)

func TestCustomRunner(t *testing.T) { // want "suite-consistency: suite test function name TestCustomRunner does not match suite name \\(expected TestCustomSuite or TestCustomSuite_<Variant>\\)"
	(testifysuite.Run)(t, new(CustomSuite))
}

func (s *CustomSuite) TestCustomName() { // want "suite-consistency: suite receiver name s does not match configured name suite" "suite-consistency: suite test method name TestCustomName does not match pattern \\^Test_\\[A-Z\\]\\[a-zA-Z0-9\\]\\*\\$"
	s.Equal(1, 1)
}

func (suite *CustomSuite) Test_CustomName() {}
