package user

import "gorm.io/gorm"

type Repository struct {
	Db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{Db: db}
}

func (r *Repository) Create(entity *User) error {
	return r.Db.Create(&entity).Error
}
