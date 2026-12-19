package analyzer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/Antonboom/testifylint/analyzer"
	"github.com/Antonboom/testifylint/internal/checkers"
)

func TestTestifyLint(t *testing.T) {
	t.Parallel()

	for _, checker := range checkers.All() {
		t.Run(checker, func(t *testing.T) {
			t.Parallel()

			anlzr := analyzer.New()
			if err := anlzr.Flags.Set("disable-all", "true"); err != nil {
				t.Fatal(err)
			}
			if err := anlzr.Flags.Set("enable", checker); err != nil {
				t.Fatal(err)
			}

			pkg := filepath.Join("checkers-default", checker)
			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), anlzr, pkg)
		})
	}
}

func TestTestifyLint_NotDefaultCases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		dir   string
		flags map[string]string
	}{
		{
			dir:   "base-test",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewBoolCompare().Name()},
		},
		{
			dir:   "bool-compare-custom-types",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewBoolCompare().Name()},
		},
		{
			dir: "bool-compare-ignore-custom-types",
			flags: map[string]string{
				"disable-all":                      "true",
				"enable":                           checkers.NewBoolCompare().Name(),
				"bool-compare.ignore-custom-types": "true",
			},
		},
		{
			dir:   "checkers-priority",
			flags: map[string]string{"enable-all": "true"},
		},
		{
			dir:   "compares-issue135",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewCompares().Name()},
		},
		{
			dir:   "encoded-compare-issue196",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewEncodedCompare().Name()},
		},
		{
			dir:   "encoded-compare-issue198",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewEncodedCompare().Name()},
		},
		{
			dir:   "encoded-compare-issue274",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewEncodedCompare().Name()},
		},
		{
			dir:   "encoded-compare-issue276",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewEncodedCompare().Name()},
		},
		{
			dir:   "equal-values-different-pkg",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewEqualValues().Name()},
		},
		{
			dir:   "error-as-target",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewErrorIsAs().Name()},
		},
		{
			dir:   "error-is-as-issue231",
			flags: map[string]string{"enable-all": "true"},
		},
		{
			dir:   "error-is-as-issue277",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewErrorIsAs().Name()},
		},
		{
			dir:   "error-nil-issue95",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewErrorNil().Name()},
		},
		{
			dir:   "expected-actual-issue174",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewExpectedActual().Name()},
		},
		{
			dir: "expected-var-custom-pattern",
			flags: map[string]string{
				"disable-all":             "true",
				"enable":                  checkers.NewExpectedActual().Name(),
				"expected-actual.pattern": "goldenValue",
			},
		},
		{
			dir: "formatter-issue170",
			flags: map[string]string{
				"disable-all": "true",
				"enable":      checkers.NewFormatter().Name(),
			},
		},
		{
			dir: "formatter-issue170-suite",
			flags: map[string]string{
				"disable-all": "true",
				"enable":      checkers.NewFormatter().Name(),
			},
		},
		{
			dir: "formatter-not-defaults",
			flags: map[string]string{
				"disable-all":                   "true",
				"enable":                        checkers.NewFormatter().Name(),
				"formatter.check-format-string": "false",
				"formatter.require-f-funcs":     "true",
				"formatter.require-string-msg":  "false",
			},
		},
		{
			dir: "formatter-require-f-for-non-string-arg",
			flags: map[string]string{
				"disable-all":               "true",
				"enable":                    checkers.NewFormatter().Name(),
				"formatter.require-f-funcs": "true",
			},
		},
		{
			dir: "ginkgo",
		},
		{
			dir:   "ginkgo-mock-expect",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewMockExpect().Name()},
		},
		{
			dir: "go-require-http-handlers",
			flags: map[string]string{
				"enable": checkers.NewGoRequire().Name() + "," + // https://github.com/Antonboom/testifylint/issues/66
					checkers.NewRequireError().Name(), // https://github.com/Antonboom/testifylint/issues/73
			},
		},
		{
			dir: "go-require-ignore-http-handlers",
			flags: map[string]string{
				"disable-all":                     "true",
				"enable":                          checkers.NewGoRequire().Name(),
				"go-require.ignore-http-handlers": "true",
			},
		},
		{
			dir:   "go-require-issue67",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewGoRequire().Name()},
		},
		{
			dir:   "not-std-funcs",
			flags: map[string]string{"enable-all": "true"},
		},
		{dir: "not-test-file"},    // By default, linter checks regular files too.
		{dir: "not-true-testify"}, // Linter ignores stretchr/testify's forks.
		{dir: "pkg-alias"},
		{
			dir: "require-error-fn-pattern",
			flags: map[string]string{
				"disable-all":              "true",
				"enable":                   checkers.NewRequireError().Name(),
				"require-error.fn-pattern": "^(NoErrorf?|NotErrorIsf?)$",
			},
		},
		{
			dir:   "require-error-skip-logic",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewRequireError().Name()},
		},
		{
			dir: "require-error-issue287",
			flags: map[string]string{
				"disable-all": "true",
				"enable":      checkers.NewRequireError().Name() + "," + checkers.NewFormatter().Name(),
			},
		},
		{
			dir:   "suite-extra-assert-call-issue176",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewSuiteExtraAssertCall().Name()},
		},
		{
			dir: "suite-consistency-custom",
			flags: map[string]string{
				"disable-all":                         "true",
				"enable":                              checkers.NewSuiteConsistency().Name(),
				"suite-consistency.receiver-names":    "suite",
				"suite-consistency.test-name-pattern": `^Test_[A-Z][a-zA-Z0-9]*$`,
			},
		},
		{
			dir:   "suite-consistency-embedded",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewSuiteConsistency().Name()},
		},
		{
			dir:   "suite-consistency-internal-runner",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewSuiteConsistency().Name()},
		},
		{
			dir: "suite-consistency-receiver-names",
			flags: map[string]string{
				"disable-all":                      "true",
				"enable":                           checkers.NewSuiteConsistency().Name(),
				"suite-consistency.receiver-names": "s,cs,ds",
			},
		},
		{
			dir: "suite-consistency-with-dont-use-pkg",
			flags: map[string]string{
				"enable": checkers.NewSuiteConsistency().Name(),
			},
		},
		{
			dir: "suite-consistency-with-thelper",
			flags: map[string]string{
				"disable-all": "true",
				"enable":      "suite-consistency,suite-thelper",
			},
		},
		{
			dir: "suite-require-extra-assert-call",
			flags: map[string]string{
				"disable-all":                  "true",
				"enable":                       checkers.NewSuiteExtraAssertCall().Name(),
				"suite-extra-assert-call.mode": "require",
			},
		},
		{
			dir:   "useless-assert-issue326",
			flags: map[string]string{"disable-all": "true", "enable": checkers.NewUselessAssert().Name()},
		},
	}

	for _, tt := range cases {
		t.Run(tt.dir, func(t *testing.T) {
			t.Parallel()

			anlzr := analyzer.New()
			for k, v := range tt.flags {
				if err := anlzr.Flags.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), anlzr, filepath.Join(tt.dir, "..."))
		})
	}
}
