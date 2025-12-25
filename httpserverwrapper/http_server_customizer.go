package httpserverwrapper

import (
	"github.com/gin-gonic/gin"
)

// RouterCustomizer allows customization of HTTP server configuration and routing
type RouterCustomizer interface {
	// Configure allows modification of server builder before engine creation
	Configure(builder *HTTPServerBuilder) error

	// RegisterRoutes allows registration of routes on the Gin engine
	RegisterRoutes(engine *gin.Engine) error
}
