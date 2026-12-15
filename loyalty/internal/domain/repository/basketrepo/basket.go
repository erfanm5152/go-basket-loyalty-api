package basketrepo

import (
	"awesomeProject/internal/domain/model"
	"context"
	"encoding/json"
	"errors"
)

type GetCommand struct {
	ID       *uint64
	Data     *json.RawMessage
	State    *model.StateType
	Username *string `json:"username"`
}

var ErrStateCompleted = errors.New("basket state is complete")

type Repository interface {
	Add(ctx context.Context, model model.Basket) (model.Basket, error)
	Get(ctx context.Context, cmd GetCommand) ([]model.Basket, error)
	Update(ctx context.Context, cmd GetCommand) (model.Basket, error)
	Delete(ctx context.Context, cmd GetCommand) (model.Basket, error)
}
