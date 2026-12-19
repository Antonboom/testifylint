package main

import (
	"strings"
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type HTTPStatusCodeTestsGenerator struct{}

func (HTTPStatusCodeTestsGenerator) Checker() checkers.Checker {
	return checkers.NewHTTPStatusCode()
}

func (g HTTPStatusCodeTestsGenerator) TemplateData() any {
	checker := g.Checker().Name()
	report := checker + ": use http."

	return struct {
		CheckerName       CheckerName
		InvalidAssertions []Assertion
		ValidAssertions   []Assertion
	}{
		CheckerName: CheckerName(checker),
		InvalidAssertions: []Assertion{
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusOK), http.MethodGet, "/index", nil, 200`,
				ReportMsgf:    report + "StatusOK",
				ProposedArgsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusContinue), http.MethodGet, "/index", nil, 100`,
				ReportMsgf:    report + "StatusContinue",
				ProposedArgsf: `respond(http.StatusContinue), http.MethodGet, "/index", nil, http.StatusContinue`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusMovedPermanently), http.MethodGet, "/index", nil, 301`,
				ReportMsgf:    report + "StatusMovedPermanently",
				ProposedArgsf: `respond(http.StatusMovedPermanently), http.MethodGet, "/index", nil, http.StatusMovedPermanently`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusNotFound), http.MethodGet, "/index", nil, 404`,
				ReportMsgf:    report + "StatusNotFound",
				ProposedArgsf: `respond(http.StatusNotFound), http.MethodGet, "/index", nil, http.StatusNotFound`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(511), http.MethodGet, "/index", nil, 511`,
				ReportMsgf:    report + "StatusNetworkAuthenticationRequired",
				ProposedArgsf: `respond(511), http.MethodGet, "/index", nil, http.StatusNetworkAuthenticationRequired`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusOK), http.MethodGet, "/index", nil, 0xC8`,
				ReportMsgf:    report + "StatusOK",
				ProposedArgsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusOK), http.MethodGet, "/index", nil, 0o310`,
				ReportMsgf:    report + "StatusOK",
				ProposedArgsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusOK), http.MethodGet, "/index", nil, 0b11001000`,
				ReportMsgf:    report + "StatusOK",
				ProposedArgsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `respond(http.StatusOK), http.MethodGet, "/index", nil, 2_00`,
				ReportMsgf:    report + "StatusOK",
				ProposedArgsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`,
			},
		},
		ValidAssertions: []Assertion{
			{Fn: "HTTPStatusCode", Argsf: `respond(http.StatusOK), http.MethodGet, "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `respond(306), http.MethodGet, "/index", nil, 306`},
			{Fn: "HTTPStatusCode", Argsf: `respond(customCode), http.MethodGet, "/index", nil, 999`},
			{Fn: "HTTPStatusCode", Argsf: `respond(customCode), http.MethodGet, "/index", nil, customCode`},
			{Fn: "HTTPStatusCode", Argsf: `respond(status), http.MethodGet, "/index", nil, status`},
			{Fn: "Equal", Argsf: `200, status`},
		},
	}
}

func (HTTPStatusCodeTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("HTTPStatusCodeTestsGenerator.ErroredTemplate").
		Funcs(fm).
		Parse(httpStatusCodeTestTmpl))
}

func (HTTPStatusCodeTestsGenerator) GoldenTemplate() Executor {
	return template.Must(template.New("HTTPStatusCodeTestsGenerator.GoldenTemplate").
		Funcs(fm).
		Parse(strings.ReplaceAll(httpStatusCodeTestTmpl, "NewAssertionExpander", "NewAssertionExpander.AsGolden")))
}

const httpStatusCodeTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	req "github.com/stretchr/testify/require"
)

func respond(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}
}

func {{ .CheckerName.AsTestName }}(t *testing.T) {
	type (
		statusAlias = int
		assertionsAlias = assert.Assertions
	)
	var status statusAlias = 200
	const customCode = 999
	var a *assertionsAlias = assert.New(t)

	// Invalid.
	{
		{{- range $assrn := $.InvalidAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
		{{ NewAssertionExpander.Expand (index $.InvalidAssertions 0) "req" "t" nil }}
		{{ NewAssertionExpander.Expand (index $.InvalidAssertions 0) "a" "" nil }}
	}

	// Valid.
	{
		{{- range $assrn := $.ValidAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
	}
}

func checkGenericStatus[T ~int](t *testing.T, status T) {
	assert.HTTPStatusCode(t, respond(int(status)), http.MethodGet, "/", nil, int(status))
}
`
