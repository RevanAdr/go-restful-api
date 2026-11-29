package user

import (
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	Db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{Db: db}
}

func (r *Repository) Create(entity *User) error {
	return r.Db.Create(&entity).Error
}

func (r *Repository) FindByEmail(entity *User) error {
	if err := r.Db.Select("id", "password").Where("email = ?", entity.Email).Take(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}
