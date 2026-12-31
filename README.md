# testifylint

![Latest release](https://img.shields.io/github/v/release/Antonboom/testifylint)
[![CI](https://github.com/Antonboom/testifylint/actions/workflows/ci.yml/badge.svg)](https://github.com/Antonboom/testifylint/actions/workflows/ci.yml)
[![Coverage Status](https://coveralls.io/repos/github/Antonboom/testifylint/badge.svg?branch=master)](https://coveralls.io/github/Antonboom/testifylint?branch=master&dummy=unused)
[![MIT License](http://img.shields.io/badge/license-MIT-blue.svg?style=flat)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/Antonboom/testifylint/blob/master/CONTRIBUTING.md#Open-for-contribution)

Checks usage of [github.com/stretchr/testify](https://github.com/stretchr/testify).

## Table of Contents

* [Problem statement](#problem-statement)
* [Installation & usage](#installation--usage)
* [Configuring](#configuring)
* [Checkers](#checkers)
* [Chain of warnings](#chain-of-warnings)
* [testify v2](#testify-v2)

## Problem statement

Tests are also program code and the requirements for them should not differ much from the requirements
for the code under tests 🙂

We should try to maintain the consistency of tests, increase their readability, reduce the chance of bugs
and speed up the search for a problem.

[testify](https://github.com/stretchr/testify) is the most popular Golang testing framework* in recent years.
But it has a terrible ambiguous API in places, and **the purpose of this linter is to protect you from annoying
mistakes**.

_* JetBrains "The State of Go Ecosystem" reports
[2021](https://www.jetbrains.com/lp/devecosystem-2021/go/#Go_which-testing-frameworks-do-you-use-regularly-if-any)
and [2022](https://www.jetbrains.com/lp/devecosystem-2022/go/#which-testing-frameworks-do-you-use-regularly-if-any-)._

## Installation & usage

```
$ go install github.com/Antonboom/testifylint@latest
$ testifylint -h
$ testifylint ./...
```

### Fixing

```
$ testifylint --fix ./...
```

Fixing with `golangci-lint` is currently **unavailable** due to
[golangci/golangci-lint#1779](https://github.com/golangci/golangci-lint/issues/1779).

Be aware that there may be missing or unused imports after the fix. Run
[`goimports`](https://golangci-lint.run/docs/formatters/configuration/#goimports).

## Configuring

### CLI

```bash
# Enable all checkers.
$ testifylint --enable-all ./...

# Enable specific checkers only.
$ testifylint --disable-all --enable=empty,error-is-as ./...

# Disable specific checkers only.
$ testifylint --enable-all --disable=empty,error-is-as ./...

# Checkers configuration.
$ testifylint --bool-compare.ignore-custom-types ./...
$ testifylint --expected-actual.pattern="^wanted$" ./...
$ testifylint --formatter.check-format-string --formatter.require-f-funcs --formatter.require-string-msg ./...
$ testifylint --go-require.ignore-http-handlers ./...
$ testifylint --require-error.fn-pattern="^(Errorf?|NoErrorf?)$" ./...
$ testifylint --suite-extra-assert-call.mode=require ./...
$ testifylint --time-compare.suppress-calls-pattern="UTC|Round" ./...
```

### golangci-lint

https://golangci-lint.run/docs/linters/configuration/#testifylint

## Checkers

- ✅ – yes
- ❌ – no
- 🤏 – partially

| Name                                                | Enabled By Default | Autofix |
|-----------------------------------------------------|--------------------|---------|
| [blank-import](#blank-import)                       | ✅                  | ❌       |
| [bool-compare](#bool-compare)                       | ✅                  | ✅       |
| [compares](#compares)                               | ✅                  | ✅       |
| [contains](#contains)                               | ✅                  | 🤏      |
| [empty](#empty)                                     | ✅                  | ✅       |
| [encoded-compare](#encoded-compare)                 | ✅                  | 🤏      |
| [equal-values](#equal-values)                       | ✅                  | ✅       |
| [error-is-as](#error-is-as)                         | ✅                  | 🤏      |
| [error-nil](#error-nil)                             | ✅                  | ✅       |
| [expected-actual](#expected-actual)                 | ✅                  | ✅       |
| [float-compare](#float-compare)                     | ❌                  | ❌       |
| [formatter](#formatter)                             | ✅                  | 🤏      |
| [go-require](#go-require)                           | ✅                  | ❌       |
| [len](#len)                                         | ✅                  | ✅       |
| [manual-assert](#manual-assert)                     | ❌                  | ✅       |
| [mock-expect](#mock-expect)                         | ✅                  | 🤏      |
| [negative-positive](#negative-positive)             | ✅                  | ✅       |
| [nil-compare](#nil-compare)                         | ✅                  | ✅       |
| [regexp](#regexp)                                   | ✅                  | 🤏      |
| [require-error](#require-error)                     | ✅                  | ❌       |
| [suite-broken-parallel](#suite-broken-parallel)     | ✅                  | ✅       |
| [suite-dont-use-pkg](#suite-dont-use-pkg)           | ✅                  | ✅       |
| [suite-extra-assert-call](#suite-extra-assert-call) | ✅                  | ✅       |
| [suite-method-signature](#suite-method-signature)   | ✅                  | ❌       |
| [suite-subtest-run](#suite-subtest-run)             | ✅                  | ❌       |
| [suite-thelper](#suite-thelper)                     | ❌                  | ✅       |
| [useless-assert](#useless-assert)                   | ✅                  | ❌       |
| [zero](#zero)                                       | ✅                  | ✅       |

> ⚠️ Also look at open for contribution [checkers](CONTRIBUTING.md#open-for-contribution)

---

### blank-import

```go
❌
import (
    "testing"

    _ "github.com/stretchr/testify"
    _ "github.com/stretchr/testify/assert"
    _ "github.com/stretchr/testify/http"
    _ "github.com/stretchr/testify/mock"
    _ "github.com/stretchr/testify/require"
    _ "github.com/stretchr/testify/suite"
)

✅
import (
    "testing"
)
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: `testify` doesn't do any `init()` magic, so these imports as `_` do nothing and considered useless.

---

### bool-compare

```go
❌
assert.Equal(t, false, result)
assert.EqualValues(t, false, result)
assert.Exactly(t, false, result)
assert.NotEqual(t, true, result)
assert.NotEqualValues(t, true, result)
assert.False(t, !result)
assert.True(t, result == true)
// And other variations...

✅
assert.True(t, result)
assert.False(t, result)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: Code simplification.

Also `bool-compare` supports user defined types like

```go
type Bool bool
```

And fixes assertions via casting variable to builtin `bool`:

```go
var predicate Bool
❌ assert.Equal(t, false, predicate)
✅ assert.False(t, bool(predicate))
```

To turn off this behavior use the `--bool-compare.ignore-custom-types` flag.

---

### compares

```go
❌
assert.True(t, a == b)
assert.True(t, a != b)
assert.True(t, a > b)
assert.True(t, a >= b)
assert.True(t, a < b)
assert.True(t, a <= b)
assert.False(t, a == b)
// And so on...

✅
assert.Equal(t, a, b)
assert.NotEqual(t, a, b)
assert.Greater(t, a, b)
assert.GreaterOrEqual(t, a, b)
assert.Less(t, a, b)
assert.LessOrEqual(t, a, b)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: More appropriate `testify` API with clearer failure message.

If `a` and `b` are pointers then `assert.Same`/`NotSame` is required instead,
due to the inappropriate recursive nature of `assert.Equal` (based on
[reflect.DeepEqual](https://pkg.go.dev/reflect#DeepEqual)).

Compares also detects and simplifies equivalent `time.Time` comparisons, like

```go
❌
assert.True(t, t1.After(t2))
assert.Greater(t, t1.Compare(t2), 0)

✅
assert.Greater(t, t1, t2)
```

For `assert.Equal(t, 0, t1.Compare(t2))` case `compares` suggests `WithinDuration` as the assertion with the most readable
message.

---

### contains

```go
❌
assert.True(t, strings.Contains(a, "abc123"))
assert.False(t, !strings.Contains(a, "abc123"))
assert.False(t, strings.Contains(a, "abc123"))
assert.True(t, !strings.Contains(a, "abc123"))
assert.Contains(t, arr, 1, 2)
assert.NotContains(t, arr, 1, 2)

✅
assert.Contains(t, a, "abc123")
assert.NotContains(t, a, "abc123")
assert.Subset(t, arr, 1, 2)
assert.NotSubset(t, arr, 1, 2)
```

**Autofix**: partially. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from bugs, code simplification and more appropriate `testify` API with clearer failure message.

#### An example of bug in Kubernetes tests

<details>

<summary>Click to expand...</summary>

```go
❌
assert.Contains(t, cadvisorInfoToUserDefinedMetrics(&cInfo), 
    statsapi.UserDefinedMetric{
        UserDefinedMetricDescriptor: statsapi.UserDefinedMetricDescriptor{
            Name:  "qos",
            Type:  statsapi.MetricGauge,
            Units: "per second",
        },
        Time:  metav1.NewTime(timestamp2),
        Value: 100,
    },
    statsapi.UserDefinedMetric{
        UserDefinedMetricDescriptor: statsapi.UserDefinedMetricDescriptor{
            Name:  "cpuLoad",
            Type:  statsapi.MetricCumulative,
            Units: "count",
        },
        Time:  metav1.NewTime(timestamp2),
        Value: 2.1,
    })

✅
assert.Subset(t, cadvisorInfoToUserDefinedMetrics(&cInfo), []statsapi.UserDefinedMetric{
    {
        UserDefinedMetricDescriptor: statsapi.UserDefinedMetricDescriptor{
            Name:  "qos",
            Type:  statsapi.MetricGauge,
            Units: "per second",
        },
        Time:  metav1.NewTime(timestamp2),
        Value: 100,
    },
    {
        UserDefinedMetricDescriptor: statsapi.UserDefinedMetricDescriptor{
            Name:  "cpuLoad",
            Type:  statsapi.MetricCumulative,
            Units: "count",
        },
        Time:  metav1.NewTime(timestamp2),
        Value: 2.1,
    }})
```

</details>

#### An example of bug in Prometheus tests

<details>

<summary>Click to expand...</summary>

```go
❌
logLines := getLogLines(t, ql1File)
/*
   {
       "time": "2025-09-14T07:49:51.652292+03:00",
       "params": { "query": "test statement" },
       "error": "failure",
       "spanID": "0000000000000000",
       "foo": "bar"
   }
 */
require.Contains(t, logLines[0], "error",  errors.New("failure"))
require.Contains(t, logLines[0], "params", map[string]interface{}{"query": "test statement"})

✅
logLines := getLogLines(t, ql1File)
require.Contains(t, logLines[0], `"error":"failure"`)
require.Contains(t, logLines[0], `"params":{"query":"test statement"}`)
```

</details>

---

### empty

```go
❌
assert.Len(t, arr, 0)
assert.Zero(t, str)
assert.Zero(t, len(arr))
assert.Equal(t, 0, len(arr))
assert.EqualValues(t, 0, len(arr))
assert.Exactly(t, 0, len(arr))
assert.LessOrEqual(t, len(arr), 0)
assert.GreaterOrEqual(t, 0, len(arr))
assert.Less(t, len(arr), 1)
assert.Greater(t, 1, len(arr))
assert.Equal(t, "", str)
assert.EqualValues(t, "", str)
assert.Exactly(t, "", str)
assert.Equal(t, ``, str)
assert.EqualValues(t, ``, str)
assert.Exactly(t, ``, str)

assert.Positive(t, len(arr))
assert.NotZero(t, str)
assert.NotZero(t, len(arr))
assert.NotEqual(t, 0, len(arr))
assert.NotEqualValues(t, 0, len(arr))
assert.Greater(t, len(arr), 0)
assert.Less(t, 0, len(arr))
assert.NotEqual(t, "", str)
assert.NotEqualValues(t, "", str)
assert.NotEqual(t, ``, str)
assert.NotEqualValues(t, ``, str)

✅
assert.Empty(t, arr)
assert.NotEmpty(t, arr)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: More appropriate `testify` API with clearer failure message.

Also `empty` removes extra `len` call in `*Emtpy` assertions:

```go
❌
assert.Empty(t, len(arr))
assert.NotEmpty(t, len(arr))

✅
assert.Empty(t, arr)
assert.NotEmpty(t, arr)
```

P.S. `empty` does not remove the string conversion and keeps as is:

- `string(bytes)` – to keep assert failure message readability;
- `string(str)` – in favor of [unconvert](https://golangci-lint.run/usage/linters/#unconvert).

---

### encoded-compare

```go
❌
assert.Equal(t, `{"foo": "bar"}`, body)
assert.EqualValues(t, `{"foo": "bar"}`, body)
assert.Exactly(t, `{"foo": "bar"}`, body)
assert.Equal(t, expectedJSON, resultJSON)
assert.Equal(t, expBodyConst, w.Body.String())
assert.Equal(t, fmt.Sprintf(`{"value":"%s"}`, hexString), result)
assert.Equal(t, "{}", json.RawMessage(resp))
assert.Equal(t, expJSON, strings.Trim(string(resultJSONBytes), "\n")) // + Replace, ReplaceAll, TrimSpace

assert.Equal(t, expectedYML, conf)

✅
assert.JSONEq(t, `{"foo": "bar"}`, body)
assert.YAMLEq(t, expectedYML, conf)
```

**Autofix**: partially. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from bugs and more appropriate `testify` API with clearer failure message.

`encoded-compare` detects valid JSON string constants (usable in `fmt.Sprintf` also) and JSON-style/YAML-style named
variables. If variable is converted to `json.RawMessage`, then it is considered JSON unconditionally.

When fixing, `encoded-compare` removes unnecessary conversions to `[]byte`, `string`, `json.RawMessage` and calls of
`strings.Replace`, `strings.ReplaceAll`, `strings.Trim`, `strings.TrimSpace`, and adds a conversion to `string` when
needed.

`YAMLEq` [compares only the first document of each YAML string](https://github.com/stretchr/testify/pull/1791).
The checker warns about statically known multi-document YAML in `YAMLEq`, e.g.
`assert.YAMLEq(t, "a: 1\n---\nb: 2", actual)`, and skips the suggestion to use `YAMLEq` for such inputs.
It looks for explicit YAML document markers in string literals and constant expressions.

---

### equal-values

```go
❌
assert.EqualValues(t, 42, result.IntField)
assert.NotEqualValues(t, 42, result.IntField)
// And other variations with similar types (strings, numerics, structs, etc.)...

✅
assert.Equal(t, 42, result.IntField)
assert.NotEqual(t, 42, result.IntField)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: Using more appropriate and more error-proof `testify` API.

In additional:

1. Overflow-underflow issues are [covered by testify itself](https://github.com/stretchr/testify/pull/1531).
2. Nil comparisons are covered by [nil-compare](#nil-compare).

---

### error-is-as

```go
❌
assert.Error(t, err, errSentinel) // Typo, errSentinel hits `msgAndArgs`.
assert.NoError(t, err, errSentinel)
assert.IsType(t, err, errSentinel)
assert.IsType(t, (*http.MaxBytesError)(nil), err)
assert.IsNotType(t, err, errSentinel)
assert.IsNotType(t, store.NotFoundError{}, err)
assert.True(t, errors.Is(err, errSentinel))
assert.False(t, errors.Is(err, errSentinel))
assert.True(t, errors.As(err, &target))
assert.False(t, errors.As(err, &target))

✅
assert.ErrorIs(t, err, errSentinel)
assert.NotErrorIs(t, err, errSentinel)
assert.ErrorAs(t, err, &target)
assert.NotErrorAs(t, err, &target)
```

**Autofix**: partially. <br>
**Enabled by default**: true. <br>
**Reason**: In the first two cases, a common mistake that leads to hiding the incorrect wrapping of sentinel errors.
In the rest cases – more appropriate `testify` API with clearer failure message.

Also `error-is-as` repeats `go vet`'s
[errorsas check](https://cs.opensource.google/go/x/tools/+/master:go/analysis/passes/errorsas/errorsas.go)
logic, but without autofix.

`assert.ErrorAs` cheatsheet:
```go
assert.ErrorAs(t, err, new(*http.MaxBytesError))
assert.ErrorAs(t, err, store.NotFoundError{})

mbErr := new(http.MaxBytesError)
require.ErrorAs(t, err, &mbErr)
assert.Equal(t, 100, mbErr.Limit)

if mbErr := new(http.MaxBytesError); assert.ErrorAs(t, err, &mbErr) {
    assert.Equal(t, 100, mbErr.Limit)
}
```

---

### error-nil

```go
❌
assert.Nil(t, err)
assert.Empty(t, err)
assert.Zero(t, err)
assert.Equal(t, nil, err)
assert.EqualValues(t, nil, err)
assert.Exactly(t, nil, err)
assert.ErrorIs(t, err, nil)
assert.IsType(t, err, nil)

assert.NotNil(t, err)
assert.NotEmpty(t, err)
assert.NotZero(t, err)
assert.NotEqual(t, nil, err)
assert.NotEqualValues(t, nil, err)
assert.NotErrorIs(t, err, nil)
assert.IsNotType(t, err, nil)

✅
assert.NoError(t, err)
assert.Error(t, err)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: More appropriate `testify` API with clearer failure message.

---

### expected-actual

```go
❌
assert.Equal(t, result, expected)
assert.Equal(t, result, len(expected))
assert.Equal(t, len(resultFields), len(expectedFields))
assert.EqualExportedValues(t, resultObj, User{Name: "Rob"})
assert.EqualValues(t, result, 42)
assert.Exactly(t, result, int64(42))
assert.JSONEq(t, result, `{"version": 3}`)
assert.InDelta(t, result, 42.42, 1.0)
assert.InDeltaMapValues(t, result, map[string]float64{"score": 0.99}, 1.0)
assert.InDeltaSlice(t, result, []float64{0.98, 0.99}, 1.0)
assert.InEpsilon(t, result, 42.42, 0.0001)
assert.InEpsilonSlice(t, result, []float64{0.9801, 0.9902}, 0.0001)
assert.IsType(t, result, (*User)(nil))
assert.NotEqual(t, result, "expected")
assert.NotEqualValues(t, result, "expected")
assert.NotSame(t, resultPtr, &value)
assert.Same(t, resultPtr, &value)
assert.WithinDuration(t, resultTime, time.Date(2023, 01, 12, 11, 46, 33, 0, nil), time.Second)
assert.YAMLEq(t, result, "version: '3'")

✅
assert.Equal(t, expected, result)
assert.Equal(t, len(expected), result)
assert.Equal(t, len(expectedFields), len(resultFields))
assert.EqualExportedValues(t, User{Name: "Rob"}, resultObj)
assert.EqualValues(t, 42, result)
// And so on...
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: A common mistake that makes it harder to understand the reason of failed test.

The checker considers the expected value to be a basic literal, constant, or variable whose name matches the pattern
(`--expected-actual.pattern` flag).

It is
planned [to change the order of assertion arguments](https://github.com/stretchr/testify/issues/1089#Argument_order) to
more natural (actual, expected) in `v2` of `testify`.

---

### float-compare

```go
❌
assert.Equal(t, 42.42, result)
assert.EqualValues(t, 42.42, result)
assert.Exactly(t, 42.42, result)
assert.True(t, result == 42.42)
assert.False(t, result != 42.42)

✅
assert.InEpsilon(t, 42.42, result, 0.0001) // Or assert.InDelta
```

**Autofix**: false. <br>
**Enabled by default**: false. <br>
**Reason**: Protection from [floating-point rounding issues](https://floating-point-gui.de/errors/comparison/).

#### Historical reference of float-compare (why checker is not enabled by default)

<details>

<summary>Click to expand...</summary>

<br>
Floating-point arithmetic is subject to rounding errors, and equivalent mathematical expressions may produce different results.

```go
x, y := 0.1, 0.2

assert.Equal(t, 0.3, x+y)          // FAIL
assert.InDelta(t, 0.3, x+y, 1e-12) // PASS
```

The order of operations and compiler optimizations can also affect the result. For example, Go permits fused
floating-point operations that may produce different results from separately rounded operations.
See the [Go specification](https://go.dev/ref/spec#Floating_point_operators).

This motivated the introduction of `float-compare`. Experience with the checker on real projects revealed several limitations.

**1) Exact floating-point comparisons can be intentional.**

Floating-point types are sometimes used to represent counters, configuration values, or values expected to survive
serialization without changes.

Consider the following change from [Argo CD](https://github.com/argoproj/argo-cd/pull/18721):

```diff
-assert.Equal(t, float64(1), retryCount)
+assert.InEpsilon(t, float64(1), retryCount, 0.0001)
```

The original assertion checks that exactly one retry occurred. Introducing a tolerance makes the assertion accept values
such as `1.00005`, potentially weakening the test.

A similar situation arose in [Prometheus](https://github.com/prometheus/prometheus/pull/14334).

The ambiguity of exact comparisons, especially with zero, was discussed in
[#24](https://github.com/Antonboom/testifylint/issues/24) and [#151](https://github.com/Antonboom/testifylint/discussions/151).

For a `float64` variable, the following assertions express the same exact comparison:

```go
assert.Equal(t, 0.0, value)
assert.Zero(t, value)
assert.InDelta(t, 0.0, value, 0)
```

Exact comparisons can therefore be expressed through several valid `testify` APIs.

Also, as noted in [#211](https://github.com/Antonboom/testifylint/issues/211#issuecomment-2571689172), `Equal` can also make
an exact comparison easier to read and provide a clearer failure message than `InDelta` or `InEpsilon` with zero tolerance.

**2) Approximate comparison assertions have their own semantics and limitations.**

`Equal` uses `reflect.DeepEqual`, while `InDelta` and `InEpsilon` convert their arguments to `float64` and compare
absolute or relative errors, respectively.

The following table illustrates how differently these assertions behave in `testify` v1.11.1.

| Arguments | `Equal` | `InDelta` with 0 | `InEpsilon` with 0 |
|-----------|---------|------------------|--------------------|
| `1.5`, `1.5` | ✅ | ✅ | ✅ |
| `0.0`, `0.0` | ✅ | ✅ | ❌ |
| `NaN`, `NaN` | ❌ | ✅ | ✅ |
| `+Inf`, `+Inf` | ✅ | ✅ | ❌ |
| `float32(1.5)`, `float64(1.5)` | ❌ | ✅ | ✅ |
| Equal values of a defined type with underlying type `float64` | ✅ | ❌ | ❌ |
| `int64(9007199254740992)`, `int64(9007199254740993)` | ❌ | ✅ | ✅ |

In the last example, conversion to `float64` loses the distinction between two different integers.

The limitations of named numeric types were discussed in [testifylint#150](https://github.com/Antonboom/testifylint/issues/150)
and [testify#1492](https://github.com/stretchr/testify/issues/1492).

Further discussions about floating-point comparisons can be found in
[testify#1576](https://github.com/stretchr/testify/issues/1576) (different floating-point types),
[testify#257](https://github.com/stretchr/testify/issues/257) (relative error and zero), and
[testify#1662](https://github.com/stretchr/testify/issues/1662) (infinity).

These differences also explain why zero tolerance in `InDelta` or `InEpsilon`, discussed in
[#211](https://github.com/Antonboom/testifylint/issues/211), can be an intentional choice.

**3) Experience with similar linters.**

The problem of distinguishing fragile comparisons from intentional exact comparisons has also been encountered by other Go linters.

An attempt to add [floatcompare](https://github.com/golangci/golangci-lint/pull/2608) to golangci-lint raised concerns
about false positives.

The authors of `go-critic` encountered numerous questionable diagnostics while analyzing the Go standard library
([go-critic#511](https://github.com/go-critic/go-critic/issues/511)). The rule was subsequently narrowed to comparisons
involving arithmetic expressions ([go-critic#561](https://github.com/go-critic/go-critic/pull/561)) and moved to
[checkers-contrib](https://github.com/go-critic/checkers-contrib/blob/master/floatCompare_checker.go), where it is classified
as experimental.

Other tools also recognize approximate comparison as a matter of application-specific requirements. For example, Rust's
[Clippy](https://rust-lang.github.io/rust-clippy/master/index.html#float_cmp) classifies its floating-point comparison rule
as pedantic, while [go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp/cmpopts#EquateApprox) provides approximate equality
as an explicit comparison option.

**Conclusion.**

The `float-compare` checker helps detect potentially fragile tests involving floating-point computations. Its usefulness
depends on the numerical requirements of the project, so it is disabled by default.

Both the appropriate comparison method and the acceptable tolerance depend on the intent of the test. Automatically
introducing a tolerance can weaken existing assertions, and replacing zero-tolerance assertions with `Equal` can change
their semantics.

For these reasons, the checker has no autofix.

</details>

---

### formatter

```go
❌
assert.ElementsMatch(t, certConfig.Org, csr.Subject.Org, "organizations not equal")
assert.Error(t, err, fmt.Sprintf("Profile %s should not be valid", test.profile))
assert.Errorf(t, err, fmt.Sprintf("test %s", test.testName))
assert.Truef(t, targetTs.Equal(ts), "the timestamp should be as expected (%s) but was %s", targetTs)
// And other go vet's printf checks...

✅
assert.ElementsMatchf(t, certConfig.Org, csr.Subject.Org, "organizations not equal")
assert.Errorf(t, err, "Profile %s should not be valid", test.profile)
assert.Errorf(t, err, "test %s", test.testName)
assert.Truef(t, targetTs.Equal(ts), "the timestamp should be as expected (%s) but was %s", targetTs, ts)
```

**Autofix**: partially. <br>
**Enabled by default**: true. <br>
**Reason**: Code simplification, protection from bugs, following the "Go Way".

The `formatter` checker has the following features:

#### 1)

Detecting unnecessary `fmt.Sprintf` in assertions. Somewhat reminiscent of the
[staticcheck's S1028 check](https://staticcheck.dev/docs/checks/#S1028).

#### 2)

Validating consistency of assertions format strings and corresponding arguments, using a patched fork of `go vet`'s
[printf](https://cs.opensource.google/go/x/tools/+/master:go/analysis/passes/printf/printf.go) analyzer. To
disable this feature, use `--formatter.check-format-string=false` flag.

#### 3)

Requirement of the f-assertions (e.g. assert.Equal**f**) if format string is used. Disabled by default, use
`--formatter.require-f-funcs` flag to enable. <br>

This helps follow Go's implicit convention _"Printf-like functions must end with `f`"_ and sets the stage for moving to
`v2` of `testify`. In this way the checker resembles
the [goprintffuncname](https://github.com/jirfag/go-printf-func-name)
linter (included in [golangci-lint](https://golangci-lint.run/usage/linters/)). <br>

Also, verbs in the format string of f-assertions are highlighted by an IDE, e.g. GoLand:

<img width="600" alt="F-assertion IDE highlighting" src="https://github.com/Antonboom/testifylint/assets/17127404/9bdab802-d6eb-477d-a411-6cba043d33a5">

<br>

> [!CAUTION]
> `--formatter.require-f-funcs` requires f-assertions, **even if there are no variable-length variables**, i.e. it
> requires `require.NoErrorf` for both these cases:
> ```
> require.NoErrorf(t, err, "unexpected error")
> require.NoErrorf(t, err, "unexpected error for sid: %v", sid)
> ```
> To understand this behavior, please read the reference below.

#### Historical reference of formatter

<details>

<summary>Click to expand...</summary>

<br>
Those who are new to `testify` may be discouraged by the duplicative API:

```go
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool
func Equalf(t TestingT, expected, actual any, msg string, args ...any) bool
```

The f-functions (Equal**f**, Error**f**, etc.) were introduced a long time ago (2017) to close
[uber-go/zap's issue](https://github.com/stretchr/testify/issues/339): `go1.7 vet` complained
about the following logger
[test](https://github.com/uber-go/zap/blame/8f5ee80ab2dbc713823341ce30334cd9c03a98e5/flag_test.go#L60):

```go
if tc.wantErr {
    // flag_test.go:61: possible formatting directive in Error call
    assert.Error(t, err, "Parse(%v) should fail.", tc.args)
    return
}
```

But! It was the incorrect logic inside `go vet`'s **printf** analyzer, and not `testify`'s issue.

Fact is that in Go 1.7 **printf** only
[checked the name of the function](https://github.com/golang/go/blob/2b7a7b710f096b1b7e6f2ab5e9e3ec003ad7cd12/src/cmd/vet/print.go#L69),
but did not take into account its package, thereby reacting to everything that is possible:

```go
// isPrint records the unformatted-print functions.
var isPrint = map[string]bool{
    "error": true,
    "fatal": true,
    // ...
}
```

This behaviour
was [fixed](https://github.com/golang/go/blob/ad7c32dc3b6d5edc3dd72b3e15c80dc4f4c27064/src/cmd/vet/print.go#L62)
in Go 1.10 after a related [issue](https://github.com/golang/go/issues/22936):

```go
// isPrint records the print functions.
var isPrint = map[string]bool{
    "fmt.Errorf": true,
    "fmt.Fprint": true,
    // ...
}
```

Now **printf** only checked Golang standard library functions (unless configured otherwise) and had nothing against
`testify`'s assertions signatures.

Despite this, f-functions have already been released, giving rise to ambiguous API.

But surely the maintainers had no choice to change the signatures in accordance with Go convention, because it would
break backwards compatibility:

```go
func Equal(t TestingT, expected, actual any) bool
func Equalf(t TestingT, expected, actual any, msg string, args ...any) bool
```

But I hope it will be [introduced](https://github.com/stretchr/testify/issues/1089#issuecomment-1695059265)
in `v2` of `testify`.

</details>

#### 4)

Validating the first argument of `msgAndArgs` has `string` type (based on `testify`'s
maintainer's [feedback](https://github.com/stretchr/testify/issues/1679#issuecomment-2480629257)) and this string is
not empty:

```go
❌
assert.Equal(t, 1, strings.Count(b.String(), "hello"), tc)
assert.Equalf(t, want, got, "")

✅
assert.Equal(t, 1, strings.Count(b.String(), "hello"), "%+v", tc)
assert.Equal(t, want, got)
```

You can disable this behaviour with the `--formatter.require-string-msg=false` flag.

#### 5)

Validating there are no arguments in `msgAndArgs` if message is not a string:

```go
❌
assert.True(t, cco.IsCardNumber(valid), i, valid) // Causes panic.
```

See [testify's issue](https://github.com/stretchr/testify/issues/1679) for details.

#### 6) 

Finally, it checks that failure message in `Fail` and `FailNow` is not used as a format string (which won't work):

```go
❌
assert.Fail(t, "test case [%d] failed. %+v != %+v", idx, tc.expected, actual) // Causes panic.

✅
assert.Fail(t, "good luck!", "test case [%d] failed. %+v != %+v", idx, tc.expected, actual)
```

---

### go-require

```go
go func() {
    conn, err = lis.Accept()
    require.NoError(t, err) ❌

    if assert.Error(err) {     ✅
        assert.FailNow(t, msg) ❌
    }
}()

var wg sync.WaitGroup
wg.Go(func() {
    conn, err = lis.Accept()
    require.NoError(t, err) ❌
})
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: Incorrect use of functions.

This checker is a radically improved analogue of `go vet`'s
[testinggoroutine](https://cs.opensource.google/go/x/tools/+/master:go/analysis/passes/testinggoroutine/doc.go) check.

The point of the check is that, according to the [documentation](https://pkg.go.dev/testing#T),
functions leading to `t.FailNow` (essentially to `runtime.GoExit`) must only be used in the goroutine that runs the
test.
Otherwise, they will not work as declared, namely, finish the test function.

You can disable the `go-require` checker and continue to use `require` as the current goroutine finisher, but this could
lead

1. to possible resource leaks in tests;
2. to increasing of confusion, because functions will be not used as intended.

Typically, any assertions inside goroutines are a marker of poor test architecture.
Try to execute them in the main goroutine and distribute the data necessary for this into it
([example](https://github.com/ipfs/kubo/issues/2043#issuecomment-164136026)).

Also a bad solution would be to simply replace all `require` in goroutines with `assert`
(like
[here](https://github.com/gravitational/teleport/pull/22567/files#diff-9f5fd20913c5fe80c85263153fa9a0b28dbd1407e53da4ab5d09e13d2774c5dbR7377))
– this will only mask the problem.

The checker is enabled by default, because `testinggoroutine` is enabled by default in `go vet`.

In addition, the checker warns about `require` in HTTP handlers (functions and methods whose signature matches
[http.HandlerFunc](https://pkg.go.dev/net/http#HandlerFunc)), because handlers run in a separate
[service goroutine](https://cs.opensource.google/go/go/+/refs/tags/go1.22.3:src/net/http/server.go;l=2782;drc=1d45a7ef560a76318ed59dfdb178cecd58caf948)
that services the HTTP connection. Terminating these goroutines can lead to undefined behaviour and difficulty debugging
tests. You can turn off the check using the `--go-require.ignore-http-handlers` flag. 

Indirect callbacks, such as `go callback()` or `wg.Go(callback)`, are not supported.

P.S. Look at [testify's issue](https://github.com/stretchr/testify/issues/772), related to assertions in the goroutines.

---

### len

```go
❌
assert.Equal(t, 42, len(arr))
assert.Equal(t, len(arr), 42)
assert.EqualValues(t, 42, len(arr))
assert.EqualValues(t, len(arr), 42)
assert.Exactly(t, 42, len(arr))
assert.Exactly(t, len(arr), 42)
assert.True(t, 42 == len(arr))
assert.True(t, len(arr) == 42)

assert.Equal(t, value, len(arr))
assert.EqualValues(t, value, len(arr))
assert.Exactly(t, value, len(arr))
assert.True(t, len(arr) == value)

assert.Equal(t, len(expArr), len(arr))
assert.EqualValues(t, len(expArr), len(arr))
assert.Exactly(t, len(expArr), len(arr))
assert.True(t, len(arr) == len(expArr))

✅
assert.Len(t, arr, 42)
assert.Len(t, arr, value)
assert.Len(t, arr, len(expArr))
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: More appropriate `testify` API with clearer failure message.

> [!CAUTION]
> The checker ignores assertions in which length checking is not a priority, e.g.
> ```go
> assert.Equal(t, len(arr), value)
> ```

---

### manual-assert

`manual-assert` rewrites hand-rolled `if cond { t.Fatal/Error(...) }` patterns into the equivalent
`testify` assertion.

```go
❌
if err != nil {
    t.Fatalf("ValidateToken() error = %v", err)
}
if token == "" {
    t.Fatal("GenerateToken() returned empty token")
}
if claims.VisitorID != "visitor-123" {
    t.Errorf("ValidateToken() VisitorID = %v, want %v", claims.VisitorID, "visitor-123")
}

✅
require.NoError(t, err, "ValidateToken() error = %v", err)
require.NotEmpty(t, token, "GenerateToken() returned empty token")
assert.Equal(t, "visitor-123", claims.VisitorID, "ValidateToken() VisitorID = %v, want %v", claims.VisitorID, "visitor-123")
```

`t.Fatal*` is rewritten to `require.*` (test stops on failure); `t.Error*` is rewritten to `assert.*`
(test continues). The original failure message is forwarded as `msgAndArgs` by default; pass
`-manual-assert.drop-message=true` to drop it instead.

Patterns covered:

| Hand-rolled condition                  | Suggested fix         |
|----------------------------------------|-----------------------|
| `err != nil` / `err == nil`            | `NoError` / `Error`   |
| `s == ""` / `s != ""`                  | `NotEmpty` / `Empty`  |
| `x == nil` / `x != nil` (non-error)    | `NotNil` / `Nil`      |
| `cond` / `!cond` (bool)                | `False` / `True`      |
| `a != b` / `a == b`                    | `Equal` / `NotEqual`  |
| `len(x) == 0` / `len(x) != 0`          | `NotEmpty` / `Empty`  |
| `len(x) != N`                          | `Len`                 |
| `!errors.Is(...)` / `errors.Is(...)`   | `ErrorIs` / `NotErrorIs` |
| `!strings.Contains(...)` / `strings.Contains(...)` | `Contains` / `NotContains` |

**Autofix**: true. <br>
**Enabled by default**: false. <br>
**Reason**: Code simplification — testify assertions self-describe and produce richer failure messages than ad-hoc `t.Fatal/Errorf` calls.

> [!NOTE]
> The checker ignores `if` statements with an `else` branch, multi-statement bodies, and `if x := f(); cond { ... }`
> forms with an init clause (the autofix would have to lift the init out of the header).

---

### mock-expect

`mock-expect` helps to migrate mocks generated by `mockery` from the string-based
`testify/mock` API to [Expecter Structs](https://vektra.github.io/mockery/latest/template/testify/#expecter-structs).

With `On`, the mocked method name is a string and its arguments are variadic. The Go compiler therefore cannot verify
that the method exists or that the expectation has the correct signature. Typos and stale expectations are often
discovered only when the test runs.

```go
❌
m.On("CreateUser", mock.Anything, User{}).Return(nil)
m.On("CountUsers").Return(123)

✅
m.EXPECT().CreateUser(mock.Anything, User{}).Return(nil)
m.EXPECT().CountUsers().Return(123)
```

**Autofix**: partially. <br>
**Enabled by default**: true. <br>
**Reason**: Prefer the generated, compile-time checked `mockery` API over string-based expectations.

Calls chained with `Run` are reported without an autofix because their callback signature cannot always be converted
safely.

---

### negative-positive

```go
❌
assert.Less(t, a, 0)
assert.Greater(t, 0, a)
assert.True(t, a < 0)
assert.True(t, 0 > a)
assert.False(t, a >= 0)
assert.False(t, 0 <= a)

assert.Greater(t, a, 0)
assert.Less(t, 0, a)
assert.True(t, a > 0)
assert.True(t, 0 < a)
assert.False(t, a <= 0)
assert.False(t, 0 >= a)

✅
assert.Negative(t, a)
assert.Positive(t, a)
```

**Autofix**: true. <br>
**Enabled by default**: true <br>
**Reason**: More appropriate `testify` API with clearer failure message.

Typed zeros (like `int8(0)`, ..., `uint64(0)`) are also supported.

---

### nil-compare

```go
❌
assert.Equal(t, nil, value)
assert.EqualValues(t, nil, value)
assert.Exactly(t, nil, value)

assert.NotEqual(t, nil, value)
assert.NotEqualValues(t, nil, value)

✅
assert.Nil(t, value)
assert.NotNil(t, value)
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from bugs and more appropriate `testify` API with clearer failure message.

Using untyped `nil` in the functions above along with a non-interface type does not make sense:

```go
assert.Equal(t, nil, eventsChan)    // Always fail.
assert.NotEqual(t, nil, eventsChan) // Always pass.
```

The right way:

```go
assert.Equal(t, (chan Event)(nil), eventsChan)
assert.NotEqual(t, (chan Event)(nil), eventsChan)
```

But in the case of `Equal`, `NotEqual` and `Exactly` type conversion approach still doesn't work for the function type.

The best option here is to just use `Nil` / `NotNil` (see [details](https://github.com/stretchr/testify/issues/1524)).

---

### regexp

```go
❌
assert.Regexp(t, regexp.MustCompile(`\[.*\] DEBUG \(.*TestNew.*\): message`), out)
assert.NotRegexp(t, regexp.MustCompile(`\[.*\] TRACE message`), out)
assert.Regexp(t, []byte(`\w+`), out)

✅
assert.Regexp(t, `\[.*\] DEBUG \(.*TestNew.*\): message`, out)
assert.NotRegexp(t, `\[.*\] TRACE message`, out)
assert.Regexp(t, `\w+`, out)
```

**Autofix**: partially (removes unnecessary `regexp.MustCompile`). <br>
**Enabled by default**: true. <br>
**Reason**: Code simplification when `regexp.MustCompile` is unnecessary and protection against
unintended patterns. `testify` accepts a pattern as a `string` or `*regexp.Regexp`. For other types,
it compiles the result of `fmt.Sprint`.

---

### require-error

```go
❌
assert.Error(t, err) // s.Error(err), s.Assert().Error(err)
assert.ErrorIs(t, err, io.EOF)
assert.ErrorAs(t, err, &target)
assert.EqualError(t, err, "end of file")
assert.ErrorContains(t, err, "end of file")
assert.NoError(t, err)
assert.NotErrorIs(t, err, io.EOF)

✅
require.Error(t, err) // s.Require().Error(err), s.Require().Error(err)
require.ErrorIs(t, err, io.EOF)
require.ErrorAs(t, err, &target)
// And so on...
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: Such "ignoring" of errors leads to further panics, making the test harder to debug.

[testify/require](https://pkg.go.dev/github.com/stretchr/testify@master/require#hdr-Assertions) allows
to stop test execution when a test fails.

By default `require-error` only checks the `*Error*` assertions, presented above. <br>

You can set `--require-error.fn-pattern` flag to limit the checking to certain calls (but still from the list above).
For example, `--require-error.fn-pattern="^(Errorf?|NoErrorf?)$"` will only check `Error`, `Errorf`, `NoError`,
and `NoErrorf`.

Also, to minimize false positives, `require-error` ignores:

- assertions in the `if` condition;
- assertions in the bool expression;
- the entire `if-else[-if]` block, if there is an assertion in any `if` condition;
- the last assertion in the block, if there are no methods/functions calls after it;
- assertions in an explicit goroutine (including `http.Handler` and inline `sync.WaitGroup.Go` calls); indirect
  callbacks, such as `go callback()` or `wg.Go(callback)`, are not supported;
- assertions in an explicit testing cleanup function or suite teardown methods;
- sequence of `NoError` assertions.

---

### suite-broken-parallel

```go
func (s *MySuite) SetupTest() {
    s.T().Parallel() ❌
}

// And other hooks...

func (s *MySuite) TestSomething() {
    s.T().Parallel() ❌
    
    for _, tt := range cases {
        s.Run(tt.name, func() {
            s.T().Parallel() ❌
        })
        
        s.T().Run(tt.name, func(t *testing.T) {
            t.Parallel() ❌
        })
    }
}
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from undefined behaviour.

`v1` of `testify` doesn't support suite's parallel tests and subtests.

Depending on [case](./analyzer/testdata/src/debug/suite_broken_parallel_test.go) using of `t.Parallel()` leads to

- data race
- panic
- non-working suite hooks
- silent ignoring of this directive

So, `testify`'s maintainers recommend discourage parallel tests inside suite.

<details>
<summary>Related issues...</summary>

- https://github.com/stretchr/testify/issues/187
- https://github.com/stretchr/testify/issues/466
- https://github.com/stretchr/testify/issues/934
- https://github.com/stretchr/testify/issues/1139
- https://github.com/stretchr/testify/issues/1253

</details>

---

### suite-dont-use-pkg

```go
func (s *MySuite) TestSomething() {
    ❌ assert.Equal(s.T(), 42, value)
    ✅ s.Equal(42, value)
}
```

**Autofix**: true. <br>
**Enabled by default**: true. <br>
**Reason**: More simple and uniform code.

---

### suite-extra-assert-call

By default, the checker wants you to remove unnecessary `Assert()` calls:

```go
func (s *MySuite) TestSomething() {
    ❌ s.Assert().Equal(42, value)
    ✅ s.Equal(42, value)
}
```

But sometimes, on the contrary, people want consistency with `s.Assert()` and `s.Require()`:

```go
func (s *MySuite) TestSomething() {
    // ...

    ❌
    s.Require().NoError(err)
    s.Equal(42, value)

    ✅
    s.Require().NoError(err)
    s.Assert().Equal(42, value)
}
```

You can enable such behavior through `--suite-extra-assert-call.mode=require`.

**Autofix**: true. <br>
**Enabled by default**: true, in the `remove` mode. <br>
**Reason**: More simple or uniform code.

---

### suite-method-signature

```go
❌
func (s *MySuite) SetupTest(i int) { /* ... */ }
func (s *MySuite) TestAlice(t *testing.T) { s.SetupTest(rand()) /* ... */ }
func (s *MySuite) TestBob() { s.SetupTest(rand()) /* ... */ }

✅
func (s *MySuite) SetupTest() { s.setupTest(rand()) } // Use inversion-of-control's methods from suite interfaces.  
func (s *MySuite) TestAlice() { /* ... */  }          // Keep test methods clean from args and returning values.
func (s *MySuite) TestBob() { /* ... */  }
func (s *MySuite) setupTest(i int) { /* ... */ }
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from panics and bugs.

All suite functionality methods are presented [here](https://github.com/stretchr/testify/blob/master/suite/interfaces.go).

---

### suite-subtest-run

```go
func (s *MySuite) TestSomething() {
    ❌
    s.T().Run("subtest", func(t *testing.T) {
        assert.Equal(t, 42, result)
    })
     
    ✅
    s.Run("subtest", func() {
        s.Equal(42, result)
    }) 
}
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from undefined behavior.

According to `testify` [documentation](https://pkg.go.dev/github.com/stretchr/testify/suite#Suite.Run), `s.Run` should
be used for running subtests. This call (among other things) initializes the suite with a fresh instance of `t` and
protects tests from undefined behavior (such as data races).

Autofix is disabled because in the most cases it requires rewriting the assertions in the subtest and can leads to dead
code.

The checker is especially useful in combination with [suite-dont-use-pkg](#suite-dont-use-pkg).

---

### suite-thelper

```go
❌
func (s *RoomSuite) assertRoomRound(roundID RoundID) {
    s.Equal(roundID, s.getRoom().CurrentRound.ID)
}

✅
func (s *RoomSuite) assertRoomRound(roundID RoundID) {
    s.T().Helper()
    s.Equal(roundID, s.getRoom().CurrentRound.ID)
}
```

**Autofix**: true. <br>
**Enabled by default**: false. <br>
**Reason**: Consistency with non-suite test helpers. Explicit markup of helper methods.

`s.T().Helper()` call is not important actually because `testify` prints full `Error Trace`
[anyway](https://github.com/stretchr/testify/blob/882382d845cd9780bd93c1acc8e1fa2ffe266ca1/assert/assertions.go#L317).

The checker rather acts as an example of
a [checkers.AdvancedChecker](https://github.com/Antonboom/testifylint/blob/676324836555445fded4e9afc004101ec6f597fe/internal/checkers/checker.go#L56).

---

### time-compare

The checker detects flaky time assertions like

```go
❌
assert.Equal(t, expTime, actualTime)
assert.EqualValues(t, expTime, actualTime)
assert.Exactly(t, expTime, actualTime)
assert.NotEqual(t, expTime, actualTime)
assert.NotEqualValues(t, expTime, actualTime)
```

Equality-based assertions on `time.Time` can be flaky because it contains internal state such as
[monotonic clock](https://pkg.go.dev/time#hdr-Monotonic_Clocks) readings and location data:

```go
type Time struct {
    wall uint64
    ext  int64
    loc *Location
}
```

A typical example: two values may print identically and describe the same moment, but `reflect.DeepEqual` will detect
differences in their internal state. This is especially common when one value comes from `time.Now()` and retains a
monotonic component, while the other was parsed, serialized, retrieved from a database/API, or created via `time.Date`
and no longer has this monotonic component.

So, prefer to use

```go
✅
assert.WithinDuration(t, t1, t2, 0) // The most readable error message.
assert.True(t, t1.Equal(t2))
assert.Equal(t, t1.Unix(), t2.Unix())     // Or UnixMilli, UnixMicro, UnixNano.
assert.Equal(t, t1.UTC(), t2.UTC())       // Or Local.
assert.Equal(t, t1.Round(0), t2.Round(0)) // Or Truncate.
...
```

depending on the case and your wants.

`time-compare` ignores the entire assertion if the string representation of the call matches
`--time-compare.suppress-calls-pattern`.

P.S. `time.Compare` detection is on `compares` checker, and zero time comparison is on `zero` checker.

---

### useless-assert

The checker guards against assertion of the same variable:

```go
assert.Contains(t, tt.value, tt.value)
assert.ElementsMatch(t, tt.value, tt.value)
assert.Equal(t, tt.value, tt.value)
assert.EqualExportedValues(t, tt.value, tt.value)
// And other assert functions...

assert.True(t, num > num)
assert.True(t, num < num)
assert.True(t, num >= num)
assert.True(t, num <= num)
assert.True(t, num == num)
assert.True(t, num != num)

assert.False(t, num > num)
assert.False(t, num < num)
assert.False(t, num >= num)
assert.False(t, num <= num)
assert.False(t, num == num)
assert.False(t, num != num)
```

And against these meaningless assertions:

```go
assert.Empty(t, "value") // Any string literal.
assert.Error(t, nil)
assert.False(t, false) // Any bool literal.
assert.Implements(t, (*any)(nil), new(Conn))
assert.Negative(t, 42) // Any int literal.
assert.Nil(t, nil)
assert.Nil(t, false) // Any non-nillable type.
assert.NoError(t, nil)
assert.NotEmpty(t, "value") // Any string literal.
assert.NotImplements(t, (*any)(nil), new(Conn))
assert.NotNil(t, nil)
assert.NotNil(t, "value") // Any non-nillable type.
assert.NotZero(t, 42)      // Any int literal.
assert.NotZero(t, "value") // Any string literal.
assert.NotZero(t, nil)
assert.NotZero(t, false) // Any bool literal.
assert.NotZero(t, time.Time{})
assert.NotZero(t, zeroTime)
assert.Positive(t, 42)   // Any int literal.
assert.True(t, true)     // Any bool literal.
assert.Zero(t, 42)       // Any int literal.
assert.Zero(t, "value")  // Any string literal.
assert.Zero(t, nil)
assert.Zero(t, false) // Any bool literal.
assert.Zero(t, time.Time{})
assert.Zero(t, zeroTime)

assert.Negative(len(x))
assert.Less(len(x), 0)
assert.Greater(0, len(x))
assert.GreaterOrEqual(len(x), 0)
assert.LessOrEqual(0, len(x))

assert.Negative(uintVal)
assert.Less(uintVal, 0)
assert.Greater(0, uintVal)
assert.GreaterOrEqual(uintVal, 0)
assert.LessOrEqual(0, uintVal)
```

**Autofix**: false. <br>
**Enabled by default**: true. <br>
**Reason**: Protection from bugs and dead code.

---

### zero

Currently only `time.Time` is supported (open for contribution):

```go
❌
assert.Equal(t, time.Time{}, ts)
assert.EqualValues(t, time.Time{}, ts)
assert.Exactly(t, time.Time{}, ts)
assert.True(t, ts.IsZero())
assert.True(t, ts.Equal(time.Time{}))

assert.NotEqual(t, time.Time{}, ts)
assert.NotEqualValues(t, time.Time{}, ts)
assert.False(t, ts.IsZero())
assert.False(t, ts.Equal(time.Time{}))

✅
assert.Zero(t, ts)
assert.NotZero(t, ts)
```

**Autofix**: true. <br>
**Enabled by default**: true <br>
**Reason**: More appropriate `testify` API with clearer failure message.

Additionally, variables starting with `zero` are considered to have zero values.

---

## Chain of warnings

Linter does not automatically handle the "evolution" of changes.
And in some cases may be dissatisfied with your code several times, for example:

```go
assert.True(err == nil) // compares: use assert.Equal
assert.Equal(t, err, nil) // error-nil: use assert.NoError
assert.NoError(t, err) // require-error: for error assertions use require
require.NoError(t, err)
```

Please [contribute](./CONTRIBUTING.md) if you have ideas on how to make this better.

## testify v2

The second version of `testify` [promises](https://github.com/stretchr/testify/issues/1089) more "pleasant" API and
makes some above checkers irrelevant.

In this case, the possibility of supporting `v2` in the linter is not excluded.

But at the moment it looks like we
are [extremely far](https://github.com/stretchr/testify/issues/1089#issuecomment-1812734472)
from `v2`. Related milestone [here](https://github.com/stretchr/testify/milestone/4).
