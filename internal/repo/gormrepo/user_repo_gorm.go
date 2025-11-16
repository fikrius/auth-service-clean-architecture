package gormrepo

import (
	"auth-service/internal/entity"
	"auth-service/internal/repo"

	"gorm.io/gorm"
)

type userRepoGorm struct {
	db *gorm.DB
}

func NewUserRepoGorm(db *gorm.DB) repo.UserRepository {
	return &userRepoGorm{db: db}
}

func (r *userRepoGorm) FindByEmail(email string) (*entity.User, error) {
	var u entity.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepoGorm) FindByID(id uint) (*entity.User, error) {
	var u entity.User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
