package service

import (
	"context"

	"novalift/internal/modules/user/domain/errors"
	"novalift/internal/modules/user/domain/repository"
)

// UserDomainService handles domain-specific business logic
type UserDomainService struct {
	userRepo repository.UserRepository
}

// NewUserDomainService creates a new user domain service
func NewUserDomainService(userRepo repository.UserRepository) *UserDomainService {
	return &UserDomainService{
		userRepo: userRepo,
	}
}

// IsEmailUnique checks if the email is unique in the system
func (s *UserDomainService) IsEmailUnique(ctx context.Context, email string) (bool, error) {
	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return false, err
	}
	return !exists, nil
}

// ValidateUserCreation validates if a user can be created
func (s *UserDomainService) ValidateUserCreation(ctx context.Context, email string) error {
	isUnique, err := s.IsEmailUnique(ctx, email)
	if err != nil {
		return err
	}

	if !isUnique {
		return errors.ErrUserAlreadyExists
	}

	return nil
}
