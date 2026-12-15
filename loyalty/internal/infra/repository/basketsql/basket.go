package basketsql

import (
	"awesomeProject/internal/domain/model"
	"awesomeProject/internal/domain/repository/basketrepo"
	"context"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
)

type BasketDTO struct {
	model.Basket
}

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Add(ctx context.Context, model model.Basket) (model.Basket, error) {
	basketDTO := BasketDTO{Basket: model}
	tx := r.db.WithContext(ctx).Create(&basketDTO)
	if tx.Error != nil {
		return model, tx.Error
	}
	return basketDTO.Basket, nil
}

func (r *Repository) Get(_ context.Context, cmd basketrepo.GetCommand) ([]model.Basket, error) {
	var basketDTOs []BasketDTO
	var condition BasketDTO
	if cmd.ID != nil {
		condition.Id = *cmd.ID
	}
	if cmd.Data != nil {
		condition.Data = *cmd.Data
	}
	if cmd.State != nil {
		condition.State = *cmd.State
	}
	condition.Username = *cmd.Username

	if tx := r.db.Where(&condition).Find(&basketDTOs); tx.Error != nil {
		return nil, tx.Error
	}

	baskets := make([]model.Basket, len(basketDTOs))

	for i, dto := range basketDTOs {
		baskets[i] = dto.Basket
	}

	return baskets, nil
}

func (r *Repository) Update(_ context.Context, cmd basketrepo.GetCommand) (model.Basket, error) {
	var condition BasketDTO
	var basketDTO BasketDTO
	if cmd.ID != nil {
		condition.Id = *cmd.ID
	}
	condition.Username = *cmd.Username

	if tx := r.db.Where(&condition).Find(&basketDTO); tx.Error != nil {
		return model.Basket{}, tx.Error
	}

	if basketDTO.Username != condition.Username {
		return model.Basket{}, echo.ErrNotAcceptable
	}

	if basketDTO.State != model.StateP {
		return model.Basket{}, echo.NewHTTPError(http.StatusForbidden, basketrepo.ErrStateCompleted)
	}
	if cmd.State != nil {
		basketDTO.State = *cmd.State
	}
	if cmd.Data != nil {
		basketDTO.Data = *cmd.Data
	}

	if tx := r.db.Save(&basketDTO); tx.Error != nil {
		return model.Basket{}, tx.Error
	}

	return basketDTO.Basket, nil
}

func (r *Repository) Delete(_ context.Context, cmd basketrepo.GetCommand) (model.Basket, error) {
	var condition BasketDTO
	var basketDTOs []BasketDTO
	if cmd.ID != nil {
		condition.Id = *cmd.ID
	}
	if cmd.Data != nil {
		condition.Data = *cmd.Data
	}
	if cmd.State != nil {
		condition.State = *cmd.State
	}
	condition.Username = *cmd.Username

	if tx := r.db.Where(&condition).Find(&basketDTOs); tx.Error != nil {
		return model.Basket{}, tx.Error
	}
	if len(basketDTOs) == 0 {
		return model.Basket{}, echo.ErrNotFound
	}
	if tx := r.db.Delete(&basketDTOs[0]); tx.Error != nil {
		return model.Basket{}, tx.Error
	}
	return basketDTOs[0].Basket, nil
}
