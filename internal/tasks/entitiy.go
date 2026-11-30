package tasks

type Task struct {
	ID          int    `gorm:"id"`
	Task_name   string `gorm:"task_name"`
	Task_detail string `gorm:"task_detail"`
	User_id     int    `gorm:"user_id"`
}
