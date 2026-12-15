package handler

import (
	"awesomeProject/internal/domain/model"
	"awesomeProject/internal/domain/repository/basketrepo"
	"awesomeProject/internal/infra/http/request"
	"encoding/json"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

type Basket struct {
	repo basketrepo.Repository
}

func NewBasket(repo basketrepo.Repository) *Basket {
	return &Basket{
		repo: repo,
	}
}

func (b *Basket) GET(c echo.Context) error {
	baskets, err := b.repo.Get(c.Request().Context(), basketrepo.GetCommand{
		ID:    nil,
		Data:  nil,
		State: nil,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, baskets)
}

func (b *Basket) POST(c echo.Context) error {
	var req request.BasketCreateOrUpdate
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	var data json.RawMessage
	if req.Data == nil {
		data = nil
	} else {
		data = *req.Data
	}
	var state model.StateType
	if req.State == nil {
		state = model.StateP
	} else {
		state = *req.State
	}

	basket, err := b.repo.Add(c.Request().Context(), model.Basket{
		Data:  data,
		State: state,
	})
	if err != nil {
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusCreated, basket.Id)
}

func (b *Basket) PATCH(c echo.Context) error {
	var req request.BasketCreateOrUpdate
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	basket, updateError := b.repo.Update(c.Request().Context(), basketrepo.GetCommand{
		ID:    &id,
		Data:  req.Data,
		State: req.State,
	})
	if updateError != nil {
		return updateError
	}
	return c.JSON(http.StatusOK, basket)
}

func (b *Basket) GetByID(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	baskets, getError := b.repo.Get(c.Request().Context(), basketrepo.GetCommand{
		ID:    &id,
		Data:  nil,
		State: nil,
	})
	if getError != nil {
		return getError
	}

	if len(baskets) == 0 {
		return echo.ErrNotFound
	}
	if len(baskets) > 1 {
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusOK, baskets[0])
}
func (b *Basket) DeleteByID(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	basket, deleteError := b.repo.Delete(c.Request().Context(), basketrepo.GetCommand{
		ID:    &id,
		Data:  nil,
		State: nil,
	})
	if deleteError != nil {
		return deleteError
	}

	return c.JSON(http.StatusOK, basket)
}

func (b *Basket) Register(g *echo.Group) {
	g.GET("", b.GET)
	g.POST("", b.POST)
	g.PATCH(":id", b.PATCH)
	g.GET(":id", b.GetByID)
	g.DELETE(":id", b.DeleteByID)
}
