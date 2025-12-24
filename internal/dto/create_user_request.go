package dto

type CreateUserRequest struct {
    Name            string `json:"name" binding:"required"`
    Email           string `json:"email" binding:"required,email"`
    Phone           string `json:"phone" binding:"required"`
    Password        string `json:"password" binding:"required"`
    ConfirmPassword string `json:"confirm_password" binding:"required"`
}
