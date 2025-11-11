package http

import (
	"cirpro-be/internal/model"
	"cirpro-be/internal/usecase"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthControllerImpl struct {
	usecase *usecase.AuthUsecaseImpl
}

func NewAuthController(usecase *usecase.AuthUsecaseImpl) *AuthControllerImpl {
	return &AuthControllerImpl{
		usecase: usecase,
	}
}

func (c AuthControllerImpl) Login(ctx *gin.Context) {
	var dto model.LoginUserRequest

	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status_code": http.StatusBadRequest,
			"message":     "Gagal login Akun",
			"error":       err.Error(),
			"time_stamp":  time.Now(),
		})

		return
	}

	token, err := c.usecase.Login(dto)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status_code": http.StatusBadRequest,
			"message":     "Gagal login akun",
			"error":       err.Error(),
			"time_stamp":  time.Now(),
		})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{
		"status_code": http.StatusOK,
		"message":     "Berhasil register akun",
		"token":       token,
		"time_stamp":  time.Now(),
	})
}

func (c AuthControllerImpl) Register(ctx *gin.Context) {
	var dto model.RegisterUserRequest

	if err := ctx.ShouldBindBodyWithJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status_code": http.StatusBadRequest,
			"message":     "Gagal register akun",
			"error":       err.Error(),
			"time_stamp":  time.Now(),
		})

		return
	}

	serviceError := c.usecase.Register(dto)

	if serviceError != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status_code": http.StatusBadRequest,
			"message":     "Gagal register akun",
			"error":       serviceError.Error(),
			"time_stamp":  time.Now(),
		})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{
		"status_code": http.StatusOK,
		"message":     "Berhasil register akun",
		"data":        nil,
		"time_stamp":  time.Now(),
	})
}
