package dto

type MeResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateProfileResponse struct {
	Name string `json:"name"`
}
