package repository

import (
	"context"
	"database/sql"

	db "github.com/yourusername/go-users-api/db/sqlc"
)

// UserRepository defines the contract for user data operations.
type UserRepository interface {
	Create(ctx context.Context, params db.CreateUserParams) (db.User, error)
	GetByID(ctx context.Context, id int32) (db.User, error)
	Update(ctx context.Context, params db.UpdateUserParams) (db.User, error)
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context, params db.ListUsersParams) ([]db.User, error)
	Count(ctx context.Context) (int64, error)
}

type userRepository struct {
	queries db.Querier
}

// NewUserRepository creates a new repository backed by *db.Queries.
func NewUserRepository(sqlDB *sql.DB) UserRepository {
	return &userRepository{
		queries: db.New(sqlDB),
	}
}

func (r *userRepository) Create(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *userRepository) GetByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *userRepository) Update(ctx context.Context, params db.UpdateUserParams) (db.User, error) {
	return r.queries.UpdateUser(ctx, params)
}

func (r *userRepository) Delete(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

func (r *userRepository) List(ctx context.Context, params db.ListUsersParams) ([]db.User, error) {
	return r.queries.ListUsers(ctx, params)
}

func (r *userRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
