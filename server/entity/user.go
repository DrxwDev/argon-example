package entity

type User struct {
	Name         string
	PasswordHash string
}

type UserDTO struct {
	Name     string `json:"name" binding:"required,min=3,max=30"`
	Password string `json:"password" binding:"required,min=8,max=20"`
}
