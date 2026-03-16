package service

import (
	"context"
	"errors"

	db "project-management/db/sqlc"
	"project-management/internal/dto"
	"project-management/internal/repository"
	"project-management/pkg/jwt"
	"project-management/pkg/utils"
)

// AuthService defines the interface for authentication business logic
type AuthService interface {
	Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	UserList(ctx context.Context) ([]dto.UserInfo, error)
}

type authService struct {
	authRepo       repository.AuthRepository
	jwtSecret      string
	jwtExpiryHours int
}

// NewAuthService creates a new AuthService
func NewAuthService(repo repository.AuthRepository, secret string, expiry int) AuthService {
	return &authService{
		authRepo:       repo,
		jwtSecret:      secret,
		jwtExpiryHours: expiry,
	}
}

func (s *authService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	// Default role to "user"
	role := db.UserRoleUser
	if req.Role == "admin" {
		role = db.UserRoleAdmin
	}

	hashedPwd, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.authRepo.CreateUser(ctx, db.CreateUserParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPwd,
		Role:     role,
	})
	if err != nil {
		return nil, errors.New("email already exists or invalid data")
	}

	token, err := jwt.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, s.jwtExpiryHours)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		Token: token,
		User: dto.UserInfo{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
		},
	}, nil
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.authRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	token, err := jwt.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, s.jwtExpiryHours)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		Token: token,
		User: dto.UserInfo{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
		},
	}, nil
}


func (s *authService) UserList(ctx context.Context) ([]dto.UserInfo, error) {
	users, err := s.authRepo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	var userInfos []dto.UserInfo
	for _, user := range users {
		userInfos = append(userInfos, dto.UserInfo{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
		})
	}

	return userInfos, nil
}