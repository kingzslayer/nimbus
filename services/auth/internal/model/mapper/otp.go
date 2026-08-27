package mapper

import "nimbus.ai/services/auth/internal/model/dto"

func ToVerifyOTPResponse(token string) dto.VerifyOTPResponse {
	return dto.VerifyOTPResponse{Token: token}
}
