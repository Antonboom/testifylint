package main

import (
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type GracefulTeardownTestsGenerator struct{}

func (GracefulTeardownTestsGenerator) Checker() checkers.Checker {
	return checkers.NewGracefulTeardown()
}

func (g GracefulTeardownTestsGenerator) TemplateData() any {
	name := g.Checker().Name()
	return struct {
		CheckerName CheckerName
		Report      string
	}{
		CheckerName: CheckerName(name),
		Report:      QuoteReport(name + ": do not use fatal assertions in cleanup code"),
	}
}

func (GracefulTeardownTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("GracefulTeardownTestsGenerator.ErroredTemplate").
		Parse(gracefulTeardownTestTmpl))
}

func (GracefulTeardownTestsGenerator) GoldenTemplate() Executor {
	return nil
}

const gracefulTeardownTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"testing"

	"github.com/stretchr/testify/assert"
	req "github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type (
	testingTAlias = testing.T
	requireAssertionsAlias = req.Assertions
)

func {{ .CheckerName.AsTestName }}(t *testing.T) {
	var err error

	req.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, err)
		assert.NoErrorf(t, err, "unexpected error")
		if err != nil {
			assert.Fail(t, "unexpected error")
			assert.FailNow(t, "unexpected error") // want {{ $.Report }}
			assert.FailNowf(t, "unexpected error", "error: %v", err) // want {{ $.Report }}
		}
		t.Log("cleanup")
	})

	t.Cleanup(func() {
		req.NoError(t, err) // want {{ $.Report }}
		req.NoErrorf(t, err, "unexpected error") // want {{ $.Report }}
		var r *requireAssertionsAlias = req.New(t)
		r.Nil(err) // want {{ $.Report }}
		req.NoError(t, err)
	})
}

func checkAliasCleanup(t *testingTAlias) {
	var err error
	t.Cleanup(func() {
		req.NoError(t, err) // want {{ $.Report }}
		t.Log("cleanup")
	})
}

func checkGenericCleanup[T testing.TB](t T) {
	var err error
	t.Cleanup(func() {
		req.NoError(t, err) // want {{ $.Report }}
		t.Log("cleanup")
	})
}

func checkIndirectCleanup(t *testing.T) {
	cleanup := func() {
		req.NoError(t, nil)
		t.Log("cleanup")
	}
	t.Cleanup(cleanup)
}

type immediateCleanup struct { *testing.T }

func (t immediateCleanup) Cleanup(f func()) { f() }

func checkCustomCleanup(t *testing.T) {
	custom := immediateCleanup{t}
	custom.Cleanup(func() {
		req.NoError(t, nil)
		t.Log("cleanup")
	})
}

{{ $suiteName := .CheckerName.AsSuiteName }}

type {{ $suiteName }} struct {
	suite.Suite
}

func Test{{ $suiteName }}(t *testing.T) {
	suite.Run(t, new({{ $suiteName }}))
}

func (s *{{ $suiteName }}) SetupSuite() {
	s.Require().NoError(nil)
}

func (s *{{ $suiteName }}) SetupTest() {
	s.Require().NoError(nil)
}

func (s *{{ $suiteName }}) TestSomething() {
	s.Require().NoError(nil)
}

func (s *{{ $suiteName }}) BeforeTest(_, _ string) {
	s.Require().NoError(nil)
}

func (s *{{ $suiteName }}) SetupSubTest() {
	s.Require().NoError(nil)
}

func (s *{{ $suiteName }}) TearDownTest() {
	s.Assert().NoError(nil)
	s.NoError(nil)
	s.Require().NoError(nil) // want {{ $.Report }}
	s.Require().NoErrorf(nil, "unexpected error") // want {{ $.Report }}
}

func (s *{{ $suiteName }}) TearDownSuite() {
	s.Require().NoError(nil) // want {{ $.Report }}
}

func (s *{{ $suiteName }}) AfterTest(_, _ string) {
	s.Require().NoError(nil) // want {{ $.Report }}
}

func (s *{{ $suiteName }}) TearDownSubTest() {
	s.Require().NoError(nil) // want {{ $.Report }}
}

func (s *{{ $suiteName }}) HandleStats(_ string, _ *suite.SuiteInformation) {
	s.Require().NoError(nil) // want {{ $.Report }}
}

type ordinaryTester struct{}

func (ordinaryTester) TearDownTest(t *testing.T) {
	req.NoError(t, nil)
}

type wrongSignatureSuite struct { suite.Suite }

func (s *wrongSignatureSuite) TearDownTest(err error) {
	s.Require().NoError(err)
}

type genericSuite[T any] struct { suite.Suite }

func (s *genericSuite[T]) TearDownTest() {
	s.Require().NoError(nil) // want {{ $.Report }}
}
`
