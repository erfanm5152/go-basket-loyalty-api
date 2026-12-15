package request

import (
	"awesomeProject/internal/domain/model"
	"encoding/json"
	"fmt"
	"github.com/go-playground/validator/v10"
)

type BasketCreateOrUpdate struct {
	Data  *json.RawMessage `json:"data,omitempty" validate:"omitempty,json"`
	State *model.StateType `json:"state,omitempty" validate:"omitempty,oneof=PENDING COMPLETED"`
}

func (bc BasketCreateOrUpdate) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(bc); err != nil {
		return fmt.Errorf("create request validation failed %w", err)
	}
	return nil
}
