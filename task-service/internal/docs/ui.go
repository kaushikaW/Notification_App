package docs

import (
	"embed"
	"io/fs"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

//go:embed openapi.yaml
var openAPISpec embed.FS

func OpenAPISpecFS() fs.FS {
	return openAPISpec
}

func SwaggerUIHandler() http.Handler {
	return httpSwagger.Handler(
		httpSwagger.URL("/docs/openapi.yaml"),
	)
}
