package routes

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Kala Hive API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.18.2/swagger-ui.css">
    <link rel="icon" type="image/png" href="https://unpkg.com/swagger-ui-dist@5.18.2/favicon-32x32.png" sizes="32x32" />
    <style>
        html { box-sizing: border-box; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin:0; background: #fafafa; }
        .swagger-ui .topbar { display: none; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.18.2/swagger-ui-bundle.js" charset="UTF-8"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.18.2/swagger-ui-standalone-preset.js" charset="UTF-8"></script>
    <script>
        window.onload = function() {
            window.ui = SwaggerUIBundle({
                url: "/docs/openapi.bundle.yaml?cacheBust=" + Date.now(),
                dom_id: '#swagger-ui',
                deepLinking: true,
                tryItOutEnabled: true,
                displayRequestDuration: true,
                defaultModelsExpandDepth: -1,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`

// RegisterSwaggerRoutes registers the Swagger UI interactive documentation and static OpenAPI spec files.
func RegisterSwaggerRoutes(router *gin.Engine) {
	// Swagger UI resolves several YAML files. Prevent a browser from reusing an
	// older path/model document after the OpenAPI files have changed.
	router.Use(func(ctx *gin.Context) {
		if strings.HasPrefix(ctx.Request.URL.Path, "/docs/") {
			ctx.Header("Cache-Control", "no-store, max-age=0")
		}
		ctx.Next()
	})

	// Serve OpenAPI specification files statically at /docs
	router.Static("/docs", "./docs")

	// Render interactive Swagger UI at /swagger
	swaggerUIHandler := func(ctx *gin.Context) {
		ctx.Header("Content-Type", "text/html; charset=utf-8")
		ctx.String(http.StatusOK, swaggerHTML)
	}

	router.GET("/swagger", swaggerUIHandler)
	router.GET("/swagger/*any", swaggerUIHandler)
}
