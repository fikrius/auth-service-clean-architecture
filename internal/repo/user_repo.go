package repo

import "auth-service/internal/entity"

type UserRepository interface {
	FindByEmail(email string) (*entity.User, error)
	FindByID(id uint) (*entity.User, error)
}
