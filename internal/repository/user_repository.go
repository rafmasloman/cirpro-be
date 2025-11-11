package repository

import (
	"cirpro-be/internal/entity"
	"cirpro-be/internal/model"
	"fmt"

	"gorm.io/gorm"
)

type UserRepositoryImpl struct {
	db *gorm.DB
}

type UserRepository interface {
	CreateUser(dto model.CreateUserRequest) error
	FindUserByUsername(username string) (*model.VerifyPasswordResponse, error)
	FindUserById(id int) (*model.UserResponse, error)
}

func NewUserRepository(db *gorm.DB) *UserRepositoryImpl {
	return &UserRepositoryImpl{
		db: db,
	}
}

func (r UserRepositoryImpl) CreateUser(dto model.CreateUserRequest) error {

	user := entity.User{
		Firstname: dto.Firstname,
		Lastname:  dto.Lastname,
		Username:  dto.Username,
		Password:  dto.Password,
	}

	if err := r.db.Create(&user).Error; err != nil {
		return fmt.Errorf(`failed to create user : %v`, err)
	}

	return nil
}

func (r UserRepositoryImpl) FindUserByUsername(username string) (*model.VerifyPasswordResponse, error) {
	var user entity.User

	query := r.db.Where(`username = ?`, username).Find(&user)

	result := model.VerifyPasswordResponse{
		ID:       user.ID,
		Username: user.Username,
		Password: user.Password,
	}

	if query.Error != nil {
		return nil, fmt.Errorf(`failed to find user : %v`, query.Error)
	}

	return &result, nil

}

func (r UserRepositoryImpl) FindUserById(id int) (*model.UserResponse, error) {
	var user entity.User

	query := r.db.Where(`id = ?`, id).Find(&user)

	result := model.UserResponse{
		ID:        user.ID,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
	}

	if query.Error != nil {
		return nil, fmt.Errorf(`failed to find user : %v`, query.Error)
	}

	return &result, nil

}
