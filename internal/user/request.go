package user

type RegisterRequest struct {
	Username       string `json:"username" validate:"required,min=3,max=25"`
	Email          string `json:"email" validate:"required,email"`
	Password       string `json:"password" validate:"required,min=8,max=72"`
	InvitationCode string `json:"invitationCode" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
