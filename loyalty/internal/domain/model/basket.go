package model

import (
	"encoding/json"
	"time"
)

type Basket struct {
	Id        uint64          `json:"id" gorm:"primaryKey,autoIncrement"`
	CreatedAt time.Time       `json:"created_at" gorm:"not null,autoCreateTime"`
	UpdatedAt time.Time       `json:"updated_at" gorm:"not null,autoUpdateTime"`
	Data      json.RawMessage `json:"data" gorm:"type:jsonb, CHECK(LENGTH(data::text) <= 2048)"`
	State     StateType       `json:"state" gorm:"not null"`
	Username  string          `json:"username" gorm:"foreignKey:UserUsername"`
}

type StateType string

const (
	StateP StateType = "PENDING"
	StateC StateType = "COMPLETED"
)
