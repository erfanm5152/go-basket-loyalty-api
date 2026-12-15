package handler

import (
	"awesomeProject/internal/domain/model"
	"awesomeProject/internal/domain/repository/userrepo"
	"github.com/labstack/echo/v4"
	"net/http"
)

type User struct {
	repo userrepo.Repository
}

func NewUser(repo userrepo.Repository) *User {
	return &User{
		repo: repo,
	}
}

func (u *User) GET(c echo.Context) error {
	var getCommand userrepo.GetCommand
	if err := c.Bind(&getCommand); err != nil {
		return err
	}
	if getCommand.Username == nil || getCommand.Password == nil {
		return echo.ErrBadRequest
	}
	token, err := u.repo.Get(c.Request().Context(), getCommand)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, echo.Map{"token": token})
}

func (u *User) POST(c echo.Context) error {
	var user model.User
	if err := c.Bind(&user); err != nil {
		return err
	}
	if user.Username == "" || user.Password == "" {
		return echo.ErrBadRequest
	}
	token, err := u.repo.Add(c.Request().Context(), user)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, echo.Map{"token": token})
}

func (u *User) Register(g *echo.Group) {
	g.GET("", u.GET)
	g.POST("", u.POST)
}
