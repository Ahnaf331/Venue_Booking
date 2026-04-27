package service

import (
	"context"

	"github.com/ahnaf/venue-booking/internal/domain"
	"github.com/ahnaf/venue-booking/internal/repository"
	"github.com/google/uuid"
)

// UserService handles user registration and lookup.
// It depends on the UserRepository interface, not any concrete implementation
// (Dependency Inversion Principle).
type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

type CreateUserInput struct {
	Name  string
	Email string
	Phone string
	Role  domain.Role
}

func (s *UserService) Create(ctx context.Context, in CreateUserInput) (*domain.User, error) {
	if in.Name == "" || in.Email == "" {
		return nil, domain.ErrInvalidInput
	}
	if _, err := s.repo.FindByEmail(ctx, in.Email); err == nil {
		return nil, domain.ErrAlreadyExists
	}
	role := in.Role
	if role == "" {
		role = domain.RoleCustomer
	}
	user := domain.NewUser(uuid.New().String(), in.Name, in.Email, in.Phone, role)
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *UserService) List(ctx context.Context) ([]*domain.User, error) {
	return s.repo.List(ctx)
}
