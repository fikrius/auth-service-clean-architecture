package gormrepo

import (
	"time"

	"auth-service/internal/entity"
	"auth-service/internal/repo"

	"gorm.io/gorm"
)

type refreshRepoGorm struct {
	db *gorm.DB
}

func NewRefreshRepoGorm(db *gorm.DB) repo.RefreshRepository {
	return &refreshRepoGorm{db: db}
}

func (r *refreshRepoGorm) Create(rt *entity.RefreshToken) error {
	return r.db.Create(rt).Error
}

func (r *refreshRepoGorm) FindByHash(hash string) (*entity.RefreshToken, error) {
	var rt entity.RefreshToken
	if err := r.db.Where("token_hash = ?", hash).First(&rt).Error; err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *refreshRepoGorm) Delete(id uint) error {
	return r.db.Delete(&entity.RefreshToken{}, id).Error
}

func (r *refreshRepoGorm) DeleteExpired(before time.Time) error {
	return r.db.Where("expires_at < ?", before).Delete(&entity.RefreshToken{}).Error
}
