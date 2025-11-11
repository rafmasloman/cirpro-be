package config

import (
	"cirpro-be/internal/delivery/http"
	"cirpro-be/internal/repository"
	"cirpro-be/internal/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB  *gorm.DB
	App *gin.Engine
}

func Bootstrap(conf *BootstrapConfig) {

	userRepository := repository.NewUserRepository(conf.DB)
	authUsecase := usecase.NewAuthUsecase(userRepository)
	authController := http.NewAuthController(authUsecase)

	routeConfig := RouteConfig{
		AuthController: authController,
		App:            conf.App,
	}

	routeConfig.SetupRoute()

}
