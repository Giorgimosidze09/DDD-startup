package command

// LoginUserCommand represents the command to login a user
type LoginUserCommand struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginUserResult represents the result of user login
type LoginUserResult struct {
	Token   string `json:"token"`
	UserID  string `json:"userId"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Message string `json:"message"`
}
