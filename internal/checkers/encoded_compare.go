package checkers

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

// EncodedCompare detects situations like
//
//	assert.Equal(t, `{"foo": "bar"}`, body)
//	assert.EqualValues(t, `{"foo": "bar"}`, body)
//	assert.Exactly(t, `{"foo": "bar"}`, body)
//	assert.Equal(t, expectedJSON, resultJSON)
//	assert.Equal(t, expBodyConst, w.Body.String())
//	assert.Equal(t, fmt.Sprintf(`{"value":"%s"}`, hexString), result)
//	assert.Equal(t, "{}", json.RawMessage(resp))
//	assert.Equal(t, expJSON, strings.Trim(string(resultJSONBytes), "\n")) // + Replace, ReplaceAll, TrimSpace
//
//	assert.Equal(t, expectedYML, conf)
//
// and requires
//
//	assert.JSONEq(t, `{"foo": "bar"}`, body)
//	assert.YAMLEq(t, expectedYML, conf)
//
// It also warns about multi-document YAML passed to YAMLEq.
type EncodedCompare struct{}

// NewEncodedCompare constructs EncodedCompare checker.
func NewEncodedCompare() EncodedCompare { return EncodedCompare{} }
func (EncodedCompare) Name() string     { return "encoded-compare" }

func (checker EncodedCompare) Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic {
	if len(call.Args) < 2 {
		return nil
	}
	lhs, rhs := call.Args[0], call.Args[1]

	switch call.Fn.NameFTrimmed {
	case "YAMLEq":
		if isMultiDocumentYAMLConstant(pass, lhs) || isMultiDocumentYAMLConstant(pass, rhs) {
			const msg = "YAMLEq compares only the first document in a multi-document YAML stream"
			return newDiagnostic(checker.Name(), call, msg)
		}
		return nil
	case "Equal", "EqualValues", "Exactly":
	default:
		return nil
	}

	a, aIsExplicitJSON := checker.unwrap(pass, lhs)
	b, bIsExplicitJSON := checker.unwrap(pass, rhs)

	// NOTE(a.telyshev): Ignore bullshit arguments.
	if !hasBytesType(pass, a) && !hasStringType(pass, a) {
		return nil
	}
	if !hasBytesType(pass, b) && !hasStringType(pass, b) {
		return nil
	}

	var proposed string
	switch {
	case aIsExplicitJSON, bIsExplicitJSON, isJSONStyleExpr(pass, a), isJSONStyleExpr(pass, b):
		proposed = "JSONEq"
	case isYAMLStyleExpr(pass, a), isYAMLStyleExpr(pass, b):
		if isMultiDocumentYAMLConstant(pass, a) || isMultiDocumentYAMLConstant(pass, b) {
			return nil
		}
		proposed = "YAMLEq"
	}

	if proposed != "" {
		return newUseFunctionDiagnostic(checker.Name(), call, proposed,
			analysis.TextEdit{
				Pos:     lhs.Pos(),
				End:     lhs.End(),
				NewText: formatAsString(pass, a),
			},
			analysis.TextEdit{
				Pos:     rhs.Pos(),
				End:     rhs.End(),
				NewText: formatAsString(pass, b),
			},
		)
	}
	return nil
}

// unwrap unwraps an expression from string, []byte, strings.Replace(All), strings.Trim(Space) and json.RawMessage conversions.
// Returns true as the second result if json.RawMessage was in the chain.
func (checker EncodedCompare) unwrap(pass *analysis.Pass, e ast.Expr) (ast.Expr, bool) {
	ce, ok := e.(*ast.CallExpr)
	if !ok {
		return e, false
	}
	if len(ce.Args) == 0 {
		return e, false
	}

	if isJSONRawMessageCast(pass, ce) {
		if isNil(ce.Args[0]) { // NOTE(a.telyshev): Ignore the json.RawMessage(nil) case.
			return checker.unwrap(pass, ce.Args[0])
		}

		v, _ := checker.unwrap(pass, ce.Args[0])
		return v, true
	}

	if isIdentWithName("string", ce.Fun) ||
		isByteArray(ce.Fun) ||
		isStringsReplaceCall(pass, ce) ||
		isStringsReplaceAllCall(pass, ce) ||
		isStringsTrimCall(pass, ce) ||
		isStringsTrimSpaceCall(pass, ce) {
		return checker.unwrap(pass, ce.Args[0])
	}
	return e, false
}
