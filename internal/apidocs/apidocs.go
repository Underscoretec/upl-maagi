// Package apidocs embeds the bundled OpenAPI spec and serves it with Redoc.
//
// openapi.yaml is GENERATED from docs/api/openapi.yaml (the source of truth)
// by `make api-embed`. Do not edit it by hand.
package apidocs

import (
	"bytes"
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var rawSpec []byte

// spec is what we serve. Redoc 2.x rejects "openapi: 3.2.x", and the spec uses
// no 3.2-only features, so the served copy declares 3.1.0. The source file
// (docs/api/openapi.yaml) is unchanged. Drop this once Redoc supports 3.2.
var spec = bytes.Replace(rawSpec, []byte("openapi: 3.2.1"), []byte("openapi: 3.1.0"), 1)

const redocHTML = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>MAAGI API Reference</title>
</head>
<body>
  <redoc spec-url="/openapi.yaml"></redoc>
  <script src="https://cdn.jsdelivr.net/npm/redoc@2.1.5/bundles/redoc.standalone.js"></script>
</body>
</html>`

// RegisterRoutes mounts the spec and the Redoc UI. Callers decide whether to
// call this (it is skipped in production).
func RegisterRoutes(router *gin.Engine) {
	router.GET("/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", spec)
	})
	ui := func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(redocHTML))
	}
	router.GET("/api-docs", ui)
	router.GET("/api-ui", ui)
}
