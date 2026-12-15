package usersql

import (
	"awesomeProject/internal/domain/model"
	"awesomeProject/internal/domain/repository/userrepo"
	"context"
	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"os"
	"time"
)

var jwtKey = []byte(os.Getenv("BASKET_JWT_SECRET"))

type UserDTO struct {
	model.User
}

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}
func (r *Repository) Add(ctx context.Context, model model.User) (string, error) {
	userDTO := UserDTO{User: model}
	tx := r.db.WithContext(ctx).Create(&userDTO)
	if tx.Error != nil {
		return "", tx.Error
	}
	token, err := createToken(userDTO.Username)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (r *Repository) Get(_ context.Context, cmd userrepo.GetCommand) (string, error) {
	var userDTO UserDTO
	var user UserDTO
	userDTO.Username = *cmd.Username

	if tx := r.db.Where(&userDTO).Find(&user); tx.Error != nil {
		return "", tx.Error
	}

	if user.Password != *cmd.Password {
		return "", echo.ErrNotAcceptable
	}
	token, err := createToken(user.Username)
	if err != nil {
		return "", err
	}

	return token, nil

}

func createToken(username string) (string, error) {
	claims := &model.Claims{
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Hour * 24).Unix(), // Token expiration time
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
