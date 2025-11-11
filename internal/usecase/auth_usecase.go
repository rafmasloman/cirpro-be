package usecase

import (
	"cirpro-be/internal/model"
	"cirpro-be/internal/repository"
	"cirpro-be/internal/utils"
	"fmt"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type AuthUsecaseImpl struct {
	repo *repository.UserRepositoryImpl
}

type AuthUsecase interface {
	Register(dto model.RegisterUserRequest) error
	Login(dto model.LoginUserRequest) (*string, error)
}

func NewAuthUsecase(repo *repository.UserRepositoryImpl) *AuthUsecaseImpl {
	return &AuthUsecaseImpl{
		repo: repo,
	}
}

func (u AuthUsecaseImpl) Register(dto model.RegisterUserRequest) error {

	_, err := u.repo.FindUserByUsername(dto.Username)

	if err == nil {
		return fmt.Errorf("Username has been already registerd")
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(dto.Password), 16)

	if err != nil {
		return fmt.Errorf(`failed to hash password : %v`, err)
	}

	request := model.CreateUserRequest{
		Firstname: dto.Firstname,
		Lastname:  dto.Lastname,
		Username:  dto.Username,
		Password:  string(hashPassword),
	}

	fmt.Println("request : ", request)

	model := u.repo.CreateUser(request)

	if model != nil {
		return model
	}

	return nil

}

func (u AuthUsecaseImpl) Login(dto model.LoginUserRequest) (*string, error) {
	user, err := u.repo.FindUserByUsername(dto.Username)

	if err != nil {
		return nil, fmt.Errorf("Username or password invalid %v", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(dto.Password))

	if err != nil {
		return nil, fmt.Errorf("Username or password invalid %v", err)
	}

	fmt.Println("username = ", user.Username)

	var userId = strconv.FormatUint(uint64(user.ID), 10)

	token, err := utils.CreateJwtToken(userId)

	fmt.Println("token : ", token)

	if err != nil {
		fmt.Errorf("error parse token : ", err)
		return nil, err
	}

	return &token, nil

}
