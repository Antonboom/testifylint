package gracefulteardownissue142

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/suite"
)

type cleanupSuite struct{ suite.Suite }

func TestCleanupSuite(t *testing.T) {
	suite.Run(t, new(cleanupSuite))
}

func (s *cleanupSuite) TestCleanup() {
	var wg sync.WaitGroup
	wg.Go(func() {
		s.T().Cleanup(func() {
			var err error
			s.NoError(err)
			s.T().Log("cleanup")
			s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
			s.FailNow("cleanup failed") // want "graceful-teardown: do not use fatal assertions in cleanup code"
		})
		s.registerCleanup()
	})
	wg.Wait()
}

func (s *cleanupSuite) registerCleanup() {
	s.T().Cleanup(func() {
		var err error
		s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
	})
}
