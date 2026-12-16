package suiteconsistency

import "suite-consistency-embedded/base"

type EmbeddedSuite struct{ base.Suite }

func (suite *EmbeddedSuite) Test_Embedded() { // want "suite-consistency: suite receiver name suite does not match configured name s" "suite-consistency: suite test method name Test_Embedded does not match pattern"
	suite.True(true)
}
