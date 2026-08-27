package notifications

import (
	"embed"

	"nimbus.ai/pkg/email"
	"nimbus.ai/services/auth/internal/model/dto"
)

//go:embed templates/*.html
var templatesFS embed.FS

const otpTemplate = "otp.html"

type Renderer struct {
	renderer *email.Renderer
}

func NewRenderer() (*Renderer, error) {
	renderer, err := email.New(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Renderer{renderer: renderer}, nil
}

func (r *Renderer) OTP(data dto.OtpEmailData) (string, error) {
	return r.renderer.Render(otpTemplate, data)
}

func OTPSubject(code string) string {
	return code + " — that's the one."
}
