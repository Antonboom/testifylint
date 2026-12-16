package main

import (
	"strings"
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type RegexpTestsGenerator struct{}

func (RegexpTestsGenerator) Checker() checkers.Checker {
	return checkers.NewRegexp()
}

func (g RegexpTestsGenerator) TemplateData() any {
	var (
		checker           = g.Checker().Name()
		reportMustCompile = checker + ": remove unnecessary regexp.MustCompile"
		reportInvalidArg  = checker + ": use string or *regexp.Regexp as the first argument"
	)

	return struct {
		CheckerName           CheckerName
		InvalidMustCompile    []Assertion
		InvalidTypeAssertions []Assertion
		ValidAssertions       []Assertion
	}{
		CheckerName: CheckerName(checker),
		InvalidMustCompile: []Assertion{
			{
				Fn: "Regexp", Argsf: "regexp.MustCompile(`\\[.*\\] DEBUG \\(.*TestNew.*\\): message`), out",
				ReportMsgf: reportMustCompile, ProposedArgsf: "`\\[.*\\] DEBUG \\(.*TestNew.*\\): message`, out",
			},
			{
				Fn: "NotRegexp", Argsf: "regexp.MustCompile(`\\[.*\\] TRACE message`), out",
				ReportMsgf: reportMustCompile, ProposedArgsf: "`\\[.*\\] TRACE message`, out",
			},
		},
		InvalidTypeAssertions: []Assertion{
			{Fn: "Regexp", Argsf: "[]byte(`\\w+`), out", ReportMsgf: reportInvalidArg},
			{Fn: "Regexp", Argsf: "myDefinedString(out), `\\w+`", ReportMsgf: reportInvalidArg},
			{Fn: "Regexp", Argsf: "myRegexpAlias{}, out", ReportMsgf: reportInvalidArg},
			{Fn: "Regexp", Argsf: "myDefinedRegexpPointer(compiledRegexp), out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "false, out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "42, out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "int8(42), out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "uint8(42), out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "42.0, out", ReportMsgf: reportInvalidArg},
			{Fn: "NotRegexp", Argsf: "testStringer{}, out", ReportMsgf: reportInvalidArg},
		},
		ValidAssertions: []Assertion{
			{Fn: "Regexp", Argsf: "`\\[.*\\] DEBUG \\(.*TestNew.*\\): message`, out"},
			{Fn: "NotRegexp", Argsf: "`\\[.*\\] TRACE message`, out"},
			{Fn: "Regexp", Argsf: "myStrAlias(`\\w+`), out"},
			{Fn: "Regexp", Argsf: "compiledRegexp, []byte(out)"},
			{Fn: "Regexp", Argsf: "rxAlias, out"},
			{Fn: "NotRegexp", Argsf: "rxPointerToAlias, out"},
		},
	}
}

func (RegexpTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("RegexpTestsGenerator.ErroredTemplate").
		Funcs(fm).
		Parse(regexpTestTmpl))
}

func (RegexpTestsGenerator) GoldenTemplate() Executor {
	return template.Must(template.New("RegexpTestsGenerator.GoldenTemplate").
		Funcs(fm).
		Parse(strings.ReplaceAll(regexpTestTmpl, "NewAssertionExpander", "NewAssertionExpander.AsGolden")))
}

const regexpTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	req "github.com/stretchr/testify/require"
)

type (
	myDefinedString        string
	myStrAlias             = string
	myRegexpAlias          = regexp.Regexp
	myDefinedRegexpPointer *regexp.Regexp
	testStringer           struct{}
	myRxAlias              = *regexp.Regexp
)

func (testStringer) String() string { return "42" }

func assertRegexpGeneric[T string | *regexp.Regexp](t *testing.T, rx T, str string) {
	assert.Regexp(t, rx, str)
	assert.NotRegexp(t, rx, str)
	req.Regexp(t, rx, str)
}

func assertRegexpGenericWithInt[T ~int | *regexp.Regexp](t *testing.T, rx T, str string) {
	req.Regexp(t, rx, str) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
}

func assertRegexpGenericWithDefinedString[T ~string](t *testing.T, rx T, str string) {
	assert.Regexp(t, rx, str) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
}

func assertRegexpGenericInvalid[T ~int | ~[]byte](t *testing.T, rx T, str string) {
	assert.Regexp(t, rx, str) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
	assert.NotRegexp(t, rx, str) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
	req.Regexp(t, rx, str) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
}

func {{ .CheckerName.AsTestName }}(t *testing.T) {
	var out string
	compiledRegexp := regexp.MustCompile(` + "`" + `\w+` + "`" + `)
	var rxPointerToAlias *myRegexpAlias = compiledRegexp
	var rxAlias myRxAlias = compiledRegexp

	// Invalid: regexp.MustCompile usage.
	{
		{{- range $ai, $assrn := $.InvalidMustCompile }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
	}

	// Invalid: non-string, non-*regexp.Regexp first argument.
	{
		{{- range $ai, $assrn := $.InvalidTypeAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
	}

	// Valid.
	{
		{{- range $ai, $assrn := $.ValidAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
	}

	req.Regexp(t, 42, out) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
	req.New(t).NotRegexp(false, out) // want "regexp: use string or \\*regexp\\.Regexp as the first argument"
}
`
