package dto

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=admin painter"`
}

type UpdateUserRequest struct {
	// Tidak dikirim berarti nama tidak diubah.
	Name *string `json:"name"`
	Role string  `json:"role" binding:"required,oneof=admin painter"`

	// Kosong berarti password tidak diganti.
	Password string `json:"password"`
}
