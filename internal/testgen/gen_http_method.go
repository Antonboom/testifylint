package main

import (
	"strings"
	"text/template"

	"github.com/Antonboom/testifylint/internal/checkers"
)

type HTTPMethodTestsGenerator struct{}

func (HTTPMethodTestsGenerator) Checker() checkers.Checker {
	return checkers.NewHTTPMethod()
}

func (g HTTPMethodTestsGenerator) TemplateData() any {
	checker := g.Checker().Name()
	report := checker + ": use http."

	return struct {
		CheckerName       CheckerName
		InvalidAssertions []Assertion
		InvalidHTTPBody   Assertion
		ValidAssertions   []Assertion
	}{
		CheckerName: CheckerName(checker),
		InvalidAssertions: []Assertion{
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `httpOK, "GET", "/index", nil, http.StatusOK`,
				ReportMsgf:    report + "MethodGet",
				ProposedArgsf: `httpOK, http.MethodGet, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `httpOK, "HEAD", "/index", nil, http.StatusOK`,
				ReportMsgf:    report + "MethodHead",
				ProposedArgsf: `httpOK, http.MethodHead, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `httpOK, "CONNECT", "/index", nil, http.StatusOK`,
				ReportMsgf:    report + "MethodConnect",
				ProposedArgsf: `httpOK, http.MethodConnect, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `httpOK, "OPTIONS", "/index", nil, http.StatusOK`,
				ReportMsgf:    report + "MethodOptions",
				ProposedArgsf: `httpOK, http.MethodOptions, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPStatusCode",
				Argsf:         `httpOK, "TRACE", "/index", nil, http.StatusOK`,
				ReportMsgf:    report + "MethodTrace",
				ProposedArgsf: `httpOK, http.MethodTrace, "/index", nil, http.StatusOK`,
			},
			{
				Fn:            "HTTPBodyContains",
				Argsf:         `httpHello, "\x47ET", "/", nil, "Hello"`,
				ReportMsgf:    report + "MethodGet",
				ProposedArgsf: `httpHello, http.MethodGet, "/", nil, "Hello"`,
			},
			{
				Fn:            "HTTPBodyNotContains",
				Argsf:         `httpHello, "POST", "/", nil, "Goodbye"`,
				ReportMsgf:    report + "MethodPost",
				ProposedArgsf: `httpHello, http.MethodPost, "/", nil, "Goodbye"`,
			},
			{
				Fn:            "HTTPError",
				Argsf:         `httpError, "DELETE", "/resource", nil`,
				ReportMsgf:    report + "MethodDelete",
				ProposedArgsf: `httpError, http.MethodDelete, "/resource", nil`,
			},
			{
				Fn:            "HTTPRedirect",
				Argsf:         `httpRedirect, "PUT", "/old", nil`,
				ReportMsgf:    report + "MethodPut",
				ProposedArgsf: `httpRedirect, http.MethodPut, "/old", nil`,
			},
			{
				Fn:            "HTTPSuccess",
				Argsf:         "httpOK, `PATCH`, \"/update\", nil",
				ReportMsgf:    report + "MethodPatch",
				ProposedArgsf: `httpOK, http.MethodPatch, "/update", nil`,
			},
		},
		InvalidHTTPBody: Assertion{
			Fn:            "HTTPBody",
			Argsf:         `httpHello, "GET", "/", nil`,
			ReportMsgf:    report + "MethodGet",
			ProposedArgsf: `httpHello, http.MethodGet, "/", nil`,
		},
		ValidAssertions: []Assertion{
			{Fn: "HTTPStatusCode", Argsf: `httpOK, http.MethodGet, "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, "get", "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, "Get", "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, "", "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, "PROPFIND", "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, method, "/index", nil, http.StatusOK`},
			{Fn: "HTTPStatusCode", Argsf: `httpOK, customMethod, "/index", nil, http.StatusOK`},
		},
	}
}

func (HTTPMethodTestsGenerator) ErroredTemplate() Executor {
	return template.Must(template.New("HTTPMethodTestsGenerator.ErroredTemplate").
		Funcs(fm).
		Parse(httpMethodTestTmpl))
}

func (HTTPMethodTestsGenerator) GoldenTemplate() Executor {
	return template.Must(template.New("HTTPMethodTestsGenerator.GoldenTemplate").
		Funcs(fm).
		Parse(strings.ReplaceAll(httpMethodTestTmpl, "NewAssertionExpander", "NewAssertionExpander.AsGolden")))
}

const httpMethodTestTmpl = header + `

package {{ .CheckerName.AsPkgName }}

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	req "github.com/stretchr/testify/require"
)

func httpOK(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func httpHello(w http.ResponseWriter, r *http.Request) {
	_, _ = fmt.Fprint(w, "Hello")
}

func httpError(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "error", http.StatusInternalServerError)
}

func httpRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/new", http.StatusMovedPermanently)
}

func {{ .CheckerName.AsTestName }}(t *testing.T) {
	type (
		methodAlias = string
		assertionsAlias = assert.Assertions
	)
	var method methodAlias = "GET"
	const customMethod = "GET"
	var a *assertionsAlias = assert.New(t)

	// Invalid.
	{
		{{- range $assrn := $.InvalidAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
		{{ NewAssertionExpander.NotFmtSingleMode.Expand $.InvalidHTTPBody "assert" "" nil }}
		{{ NewAssertionExpander.Expand (index $.InvalidAssertions 0) "req" "t" nil }}
		{{ NewAssertionExpander.Expand (index $.InvalidAssertions 0) "a" "" nil }}
	}

	// Valid.
	{
		{{- range $assrn := $.ValidAssertions }}
			{{ NewAssertionExpander.Expand $assrn "assert" "t" nil }}
		{{- end }}
		assert.HTTPBody(httpHello, http.MethodGet, "/", nil)
	}
}

func checkGenericMethod[T ~string](t *testing.T, method T) {
	assert.HTTPSuccess(t, httpOK, string(method), "/", nil)
}
`
