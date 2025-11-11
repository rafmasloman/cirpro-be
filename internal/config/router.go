package config

import (
	"cirpro-be/internal/delivery/http"

	"github.com/gin-gonic/gin"
)

type RouteConfig struct {
	App            *gin.Engine
	AuthController *http.AuthControllerImpl
}

func NewRoute() *gin.Engine {
	router := gin.Default()

	return router

}

func (c *RouteConfig) SetupRoute() {

	v1 := c.App.Group("/api/v1")

	authRoute := v1.Group("/auth")
	authRoute.POST("/register", c.AuthController.Register)
	authRoute.POST("/login", c.AuthController.Login)

	// port := os.Getenv("SERVER_PORT")
	// fmt.Println("port = ", port)
	// c.App.Run(":%s", port)
	c.App.Run()
}
