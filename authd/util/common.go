package util

// Common errors
var (
	ErrInvalidCredentials = Error("invalid credentials")
	ErrInvalidToken       = Error("invalid token")
	ErrExpiredToken       = Error("token has expired")
	ErrRevokedToken       = Error("token has been revoked")
	ErrUserNotFound       = Error("user not found")
	ErrClientNotFound     = Error("client not found")
	ErrClientExists       = Error("client already exists")
	ErrInvalidInput       = Error("invalid input")
)

// Error represents a domain error
type Error string

func (e Error) Error() string {
	return string(e)
}
