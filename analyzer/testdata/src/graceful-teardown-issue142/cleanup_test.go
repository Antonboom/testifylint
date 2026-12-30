package gracefulteardownissue142

import (
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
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
			s.FailNow("cleanup failed")
		})
		s.registerCleanup()
	})
	wg.Wait()
}

func (s *cleanupSuite) registerCleanup() {
	s.T().Cleanup(func() {
		var err error
		s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
		s.T().Log("cleanup")
	})
}

func (s *cleanupSuite) TestLastStatement() {
	var err error
	s.T().Cleanup(func() {
		s.Require().NoError(err)
	})
	s.T().Cleanup(func() {
		if err != nil {
			s.Require().Error(err)
			return
		}
		s.Require().NoError(err)
	})
	done := make(chan bool, 1)
	s.T().Cleanup(func() {
		if err != nil {
			s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
		}
		done <- true
	})
}

func TestCleanupGuard(t *testing.T) {
	t.Cleanup(func() {
		conn, err := acquireConnection()
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, conn.Close())
	})
}

func acquireConnection() (io.Closer, error) { return nil, io.EOF }

func (s *cleanupSuite) TestCleanupLoop() {
	var resources []io.Closer
	s.T().Cleanup(func() {
		for _, resource := range resources {
			s.Require().NoError(resource.Close()) // want "graceful-teardown: do not use fatal assertions in cleanup code"
		}
	})
}

func (s *cleanupSuite) TestCleanupBranches() {
	errs := make(chan error, 1)
	s.T().Cleanup(func() {
		select {
		case err := <-errs:
			s.Require().NoError(err)
		default:
			s.T().Log("no result")
		}
	})
	s.T().Cleanup(func() {
		select {
		case err := <-errs:
			s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
			s.T().Log("cleanup")
		default:
		}
	})
}

func (s *cleanupSuite) TestNestedCleanup() {
	s.Require().NotPanics(func() {
		s.T().Cleanup(func() {
			var err error
			s.Require().NoError(err) // want "graceful-teardown: do not use fatal assertions in cleanup code"
			s.T().Log("cleanup")
		})
	})
}
