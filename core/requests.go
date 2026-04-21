package core

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	rdb *redis.Client
}

func NewService(rdb *redis.Client) *Service {
	return &Service{rdb: rdb}
}

type RequestInput struct {
	UserID  string          `json:"user_id" binding:"required"`
	Payload json.RawMessage `json:"payload" binding:"required"`
}

var ErrInvalidUserID = errors.New("invalid user_id")

func (s *Service) RecordRequest(ctx context.Context, in RequestInput) error {
	userID := in.UserID
	if userID == "" {
		return ErrInvalidUserID
	}
	return nil
}
