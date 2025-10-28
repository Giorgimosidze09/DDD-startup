package service

import (
	"context"
	"fmt"

	"novalift/internal/modules/user/application/command"
	"novalift/internal/modules/user/domain/entity"
	"novalift/internal/modules/user/domain/errors"
	"novalift/internal/modules/user/domain/repository"
	"novalift/internal/modules/user/domain/service"
	"novalift/internal/modules/user/domain/vo"
)

// UserApplicationService handles application-level user operations
type UserApplicationService struct {
	userRepo          repository.UserRepository
	userDomainService *service.UserDomainService
	passwordHasher    PasswordHasher
	tokenGenerator    TokenGenerator
}

// PasswordHasher interface for password operations
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, password string) bool
}

// TokenGenerator interface for JWT token operations
type TokenGenerator interface {
	GenerateToken(userID, email, role string) (string, error)
}

// NewUserApplicationService creates a new user application service
func NewUserApplicationService(
	userRepo repository.UserRepository,
	userDomainService *service.UserDomainService,
	passwordHasher PasswordHasher,
	tokenGenerator TokenGenerator,
) *UserApplicationService {
	return &UserApplicationService{
		userRepo:          userRepo,
		userDomainService: userDomainService,
		passwordHasher:    passwordHasher,
		tokenGenerator:    tokenGenerator,
	}
}

// RegisterUser handles user registration
func (s *UserApplicationService) RegisterUser(ctx context.Context, cmd *command.RegisterUserCommand) (*command.RegisterUserResult, error) {
	// Validate email format
	emailVO, err := vo.NewEmail(cmd.Email)
	if err != nil {
		return nil, err
	}

	// Check if email is unique
	if err := s.userDomainService.ValidateUserCreation(ctx, emailVO.Value()); err != nil {
		return nil, err
	}

	// Create password value object
	passwordVO, err := vo.NewPassword(cmd.Password)
	if err != nil {
		return nil, err
	}

	// Create user entity with default role
	user := entity.NewUser(emailVO.Value(), passwordVO.Hash(), entity.RoleUser)

	// Save user
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &command.RegisterUserResult{
		UserID:  user.ID.String(),
		Email:   user.Email,
		Role:    string(user.Role),
		Message: "User registered successfully",
	}, nil
}

// LoginUser handles user login
func (s *UserApplicationService) LoginUser(ctx context.Context, cmd *command.LoginUserCommand) (*command.LoginUserResult, error) {
	// Validate email format
	emailVO, err := vo.NewEmail(cmd.Email)
	if err != nil {
		return nil, err
	}

	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, emailVO.Value())
	if err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	// Verify password
	passwordVO := vo.NewPasswordFromHash(user.Password)
	if !passwordVO.Verify(cmd.Password) {
		return nil, errors.ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := s.tokenGenerator.GenerateToken(user.ID.String(), user.Email, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &command.LoginUserResult{
		Token:   token,
		UserID:  user.ID.String(),
		Email:   user.Email,
		Role:    string(user.Role),
		Message: "Login successful",
	}, nil
}
