package mapper

import (
	"nimbus.ai/services/auth/internal/model/db"
	"nimbus.ai/services/auth/internal/model/dto"
)

func ToMeResponse(u *db.User) dto.MeResponse {
	if u == nil {
		return dto.MeResponse{}
	}
	return dto.MeResponse{
		ID:    u.ID.String(),
		Email: u.Email,
		Name:  u.Name,
	}
}

func ToUpdateProfileResponse(u *db.User) dto.UpdateProfileResponse {
	if u == nil {
		return dto.UpdateProfileResponse{}
	}
	return dto.UpdateProfileResponse{Name: u.Name}
}
