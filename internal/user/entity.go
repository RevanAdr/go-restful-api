package user

type User struct {
	ID       int    `gorm:"id"`
	Name     string `gorm:"name"`
	Email    string `gorm:"email"`
	Password string `gorm:"password"`
}
