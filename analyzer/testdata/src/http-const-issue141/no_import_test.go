package httpconstissue141

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHTTPConstantsWithoutImport(t *testing.T) {
	method, status := "GET", 200
	assert.HTTPStatusCode(t, handleOK, "GET", "/", nil, status) // want "http-method: use http\\.MethodGet"
	assert.HTTPStatusCode(t, handleOK, method, "/", nil, 200)   // want "http-status-code: use http\\.StatusOK"
}
