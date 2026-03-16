package repository

import (
	"context"

	db "project-management/db/sqlc"
)

// AuthRepository defines the interface for user data operations
type AuthRepository interface {
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error)
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetUserByID(ctx context.Context, id int64) (db.User, error)
	ListUsers(ctx context.Context) ([]db.User, error)
}

type authRepository struct {
	queries *db.Queries
}

// NewAuthRepository creates a new AuthRepository
func NewAuthRepository(q *db.Queries) AuthRepository {
	return &authRepository{queries: q}
}

func (r *authRepository) CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *authRepository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return r.queries.GetUserByEmail(ctx, email)
}

func (r *authRepository) GetUserByID(ctx context.Context, id int64) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *authRepository) ListUsers(ctx context.Context) ([]db.User, error) {
	return r.queries.ListUsers(ctx)
}