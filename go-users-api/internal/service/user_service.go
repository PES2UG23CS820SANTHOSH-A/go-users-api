package service

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	db "github.com/yourusername/go-users-api/db/sqlc"
	"github.com/yourusername/go-users-api/internal/models"
	"github.com/yourusername/go-users-api/internal/repository"
	"go.uber.org/zap"
)

const dobLayout = "2006-01-02"

// UserService defines all user business operations.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, page, pageSize int) (models.PaginatedUsersResponse, error)
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

// NewUserService wires the service with its dependencies.
func NewUserService(repo repository.UserRepository, logger *zap.Logger) UserService {
	return &userService{repo: repo, logger: logger}
}

// CalculateAge computes the integer age from a date of birth to today.
// Exported so it can be unit-tested independently.
func CalculateAge(dob time.Time) int {
	now := time.Now().UTC()
	dob = dob.UTC()
	years := now.Year() - dob.Year()
	// Subtract one year if this year's birthday hasn't happened yet.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return int(math.Max(0, float64(years)))
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, errors.New("invalid dob format, expected YYYY-MM-DD")
	}

	s.logger.Info("creating user", zap.String("name", req.Name), zap.String("dob", req.DOB))

	u, err := s.repo.Create(ctx, db.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user created", zap.Int32("id", u.ID))
	return toUserResponse(u), nil
}

func (s *userService) GetUserByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	s.logger.Info("fetching user", zap.Int32("id", id))

	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserWithAgeResponse{}, ErrNotFound
		}
		s.logger.Error("failed to fetch user", zap.Int32("id", id), zap.Error(err))
		return models.UserWithAgeResponse{}, err
	}

	return toUserWithAgeResponse(u), nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, errors.New("invalid dob format, expected YYYY-MM-DD")
	}

	s.logger.Info("updating user", zap.Int32("id", id))

	// Verify exists first.
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserResponse{}, ErrNotFound
		}
		return models.UserResponse{}, err
	}

	u, err := s.repo.Update(ctx, db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.logger.Error("failed to update user", zap.Int32("id", id), zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user updated", zap.Int32("id", u.ID))
	return toUserResponse(u), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	s.logger.Info("deleting user", zap.Int32("id", id))

	if _, err := s.repo.GetByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("failed to delete user", zap.Int32("id", id), zap.Error(err))
		return err
	}

	s.logger.Info("user deleted", zap.Int32("id", id))
	return nil
}

func (s *userService) ListUsers(ctx context.Context, page, pageSize int) (models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	s.logger.Info("listing users", zap.Int("page", page), zap.Int("page_size", pageSize))

	total, err := s.repo.Count(ctx)
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	offset := (page - 1) * pageSize
	users, err := s.repo.List(ctx, db.ListUsersParams{
		Limit:  int32(pageSize),
		Offset: int32(offset),
	})
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	var data []models.UserWithAgeResponse
	for _, u := range users {
		data = append(data, toUserWithAgeResponse(u))
	}
	if data == nil {
		data = []models.UserWithAgeResponse{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return models.PaginatedUsersResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

func toUserResponse(u db.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
	}
}

func toUserWithAgeResponse(u db.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
		Age:  CalculateAge(u.Dob),
	}
}

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("user not found")
