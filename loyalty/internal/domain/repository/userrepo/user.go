package userrepo

import (
	"awesomeProject/internal/domain/model"
	"context"
)

type GetCommand struct {
	Username *string
	Password *string
}

type Repository interface {
	Add(ctx context.Context, model model.User) (string, error)
	Get(ctx context.Context, cmd GetCommand) (string, error)
}
