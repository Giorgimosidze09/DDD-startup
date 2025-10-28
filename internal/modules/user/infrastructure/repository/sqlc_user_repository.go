package repository

import (
	"context"
	"fmt"

	"novalift/internal/modules/user/domain/entity"
	"novalift/internal/modules/user/domain/errors"
	"novalift/internal/modules/user/domain/repository"
	platformdb "novalift/internal/platform/sqlc/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQLCUserRepository implements UserRepository using sqlc-generated queries
type SQLCUserRepository struct {
	pool    *pgxpool.Pool
	queries *platformdb.Queries
}

// NewSQLCUserRepository creates a new SQLC-based user repository
func NewSQLCUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &SQLCUserRepository{
		pool:    pool,
		queries: platformdb.New(pool),
	}
}

func (r *SQLCUserRepository) Create(ctx context.Context, user *entity.User) error {
	params := platformdb.CreateUserParams{
		ID:        user.ID,
		Email:     user.Email,
		Password:  user.Password,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
	if err := r.queries.CreateUser(ctx, params); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *SQLCUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get by id: %w", err)
	}
	return &entity.User{
		ID:        row.ID,
		Email:     row.Email,
		Password:  row.Password,
		Role:      entity.Role(row.Role),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *SQLCUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get by email: %w", err)
	}
	return &entity.User{
		ID:        row.ID,
		Email:     row.Email,
		Password:  row.Password,
		Role:      entity.Role(row.Role),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *SQLCUserRepository) Update(ctx context.Context, user *entity.User) error {
	rows, err := r.queries.UpdateUser(ctx, platformdb.UpdateUserParams{
		ID:        user.ID,
		Email:     user.Email,
		Password:  user.Password,
		Role:      string(user.Role),
		UpdatedAt: user.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if rows == 0 {
		return errors.ErrUserNotFound
	}
	return nil
}

func (r *SQLCUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if rows == 0 {
		return errors.ErrUserNotFound
	}
	return nil
}

func (r *SQLCUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	exists, err := r.queries.ExistsUserByEmail(ctx, email)
	if err != nil {
		return false, fmt.Errorf("exists by email: %w", err)
	}
	return exists, nil
}
