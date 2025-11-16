package repo

import (
	"auth-service/internal/entity"
	"time"
)

type RefreshRepository interface {
	Create(rt *entity.RefreshToken) error
	FindByHash(hash string) (*entity.RefreshToken, error)
	Delete(id uint) error
	DeleteExpired(before time.Time) error
}
