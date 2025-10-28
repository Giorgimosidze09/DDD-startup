package command

// RegisterUserCommand represents the command to register a new user
type RegisterUserCommand struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// RegisterUserResult represents the result of user registration
type RegisterUserResult struct {
	UserID  string `json:"userId"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	Message string `json:"message"`
}
