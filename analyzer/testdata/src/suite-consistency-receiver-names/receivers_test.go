package receivernames

import "github.com/stretchr/testify/suite"

type ContextSuite struct{ suite.Suite }

func (cs *ContextSuite) SetupSuite() {}

func (ctx *ContextSuite) TearDownSuite() { // want "suite-consistency: suite receiver name ctx does not match configured name cs"
	ctx.T().Log("done")
}

type DBSuite struct{ ContextSuite }

func (ds *DBSuite) SetupSuite() {}

func (ds *DBSuite) TearDownSuite() {}

type MixedSuite[T any] struct{ suite.Suite }

func (ds *MixedSuite[T]) SetupSuite() { // want "suite-consistency: suite receiver name ds does not match configured name cs"
	ds.T().Log("start")
}

type UnmatchedSuite struct{ suite.Suite }

func (other *UnmatchedSuite) TestFirst() { // want "suite-consistency: suite receiver name other does not match configured name s"
	other.True(true)
}

func (other *UnmatchedSuite) TestSecond() { // want "suite-consistency: suite receiver name other does not match configured name s"
}
