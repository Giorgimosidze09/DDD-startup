package resolvers

import (
	"context"

	"novalift/internal/modules/user/application/command"
	"novalift/internal/modules/user/application/service"
	"novalift/internal/modules/user/domain/entity"
	"novalift/internal/platform/graphql"
)

type Resolver struct {
	userService *service.UserApplicationService
}

func NewResolver(userService *service.UserApplicationService) *Resolver {
	return &Resolver{
		userService: userService,
	}
}

func (r *Resolver) Register(ctx context.Context, input graphql.RegisterInput) (*graphql.RegisterResult, error) {
	cmd := &command.RegisterUserCommand{
		Email:    input.Email,
		Password: input.Password,
	}

	result, err := r.userService.RegisterUser(ctx, cmd)
	if err != nil {
		return nil, err
	}

	return &graphql.RegisterResult{
		UserID:  result.UserID,
		Email:   result.Email,
		Role:    result.Role,
		Message: result.Message,
	}, nil
}

func (r *Resolver) Login(ctx context.Context, input graphql.LoginInput) (*graphql.LoginResult, error) {
	cmd := &command.LoginUserCommand{
		Email:    input.Email,
		Password: input.Password,
	}

	result, err := r.userService.LoginUser(ctx, cmd)
	if err != nil {
		return nil, err
	}

	return &graphql.LoginResult{
		Token:   result.Token,
		UserID:  result.UserID,
		Email:   result.Email,
		Role:    result.Role,
		Message: result.Message,
	}, nil
}

func (r *Resolver) Me(ctx context.Context) (*entity.User, error) {
	// TODO: Implement JWT token validation and user retrieval
	return nil, nil
}
