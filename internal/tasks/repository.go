package tasks

import (
	"gorm.io/gorm"
)

type Repository struct {
	Db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{Db: db}
}

func (r *Repository) Create(entity *Task) error {
	return r.Db.Create(&entity).Error
}

func (r *Repository) List(entity *[]Task, uId *int) error {
	return r.Db.Select("task_name", "task_detail").Where("user_id = ?", &uId).Take(&entity).Error
}
