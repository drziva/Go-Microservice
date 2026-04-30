package dto

type RequestType string

const (
	ResetPassword RequestType = "reset_password"
	ConfirmEmail  RequestType = "confirm_email"
	LinkAccount   RequestType = "link_account"
)

type EmailRequest struct {
	Email       string      `json:"email"`
	RequestType RequestType `json:"request_type"`
	Code        string      `json:"code"`
}
