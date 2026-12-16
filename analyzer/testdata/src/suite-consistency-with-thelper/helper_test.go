package withthelper

import "github.com/stretchr/testify/suite"

type HelperSuite struct{ suite.Suite }

func (suite *HelperSuite) checkMissingHelper() { // want "suite-consistency: suite receiver name suite does not match configured name s" "suite-thelper: suite helper method must start with suite\\.T\\(\\)\\.Helper\\(\\)"
	suite.True(true)
}

func (suite *HelperSuite) checkExistingHelper() { // want "suite-consistency: suite receiver name suite does not match configured name s"
	suite.T().Helper()
	suite.True(true)
}

func (s *HelperSuite) checkNamedReceiver() { // want "suite-thelper: suite helper method must start with s\\.T\\(\\)\\.Helper\\(\\)"
	s.True(true)
}
