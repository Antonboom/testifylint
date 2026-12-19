package checkers

import (
	"go/constant"
	"net/http"

	"golang.org/x/tools/go/analysis"
)

// HTTPMethod detects situations like
//
//	assert.HTTPStatusCode(t, handler, "GET", "/index", nil, http.StatusOK)
//	assert.HTTPBodyContains(t, handler, "GET", "/index", nil, "counter")
//
// and requires
//
//	assert.HTTPStatusCode(t, handler, http.MethodGet, "/index", nil, http.StatusOK)
//	assert.HTTPBodyContains(t, handler, http.MethodGet, "/index", nil, "counter")
type HTTPMethod struct{}

// NewHTTPMethod constructs HTTPMethod checker.
func NewHTTPMethod() HTTPMethod { return HTTPMethod{} }
func (HTTPMethod) Name() string { return "http-method" }

func (checker HTTPMethod) Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic {
	switch call.Fn.NameFTrimmed {
	case "HTTPBody", "HTTPBodyContains", "HTTPBodyNotContains", "HTTPError", "HTTPRedirect", "HTTPSuccess", "HTTPStatusCode":
	default:
		return nil
	}
	if len(call.Args) < 2 {
		return nil
	}

	arg := call.Args[1]
	if !isStringLit(arg) {
		return nil
	}
	method := constant.StringVal(pass.TypesInfo.Types[arg].Value)
	name, ok := httpMethods[method]
	if !ok {
		return nil
	}
	return newHTTPConstantDiagnostic(checker.Name(), call, arg, name)
}

var httpMethods = map[string]string{
	http.MethodGet:     "MethodGet",
	http.MethodHead:    "MethodHead",
	http.MethodPost:    "MethodPost",
	http.MethodPut:     "MethodPut",
	http.MethodPatch:   "MethodPatch",
	http.MethodDelete:  "MethodDelete",
	http.MethodConnect: "MethodConnect",
	http.MethodOptions: "MethodOptions",
	http.MethodTrace:   "MethodTrace",
}
