package usecase

import (
	"context"
	"go-template/internal/domain"
	"go-template/internal/logger"
	"go-template/internal/repository"
)

type EnvUseCase struct {
	repo repository.EnvRepository
	log  logger.Logger
}

func NewEnvUseCase(r repository.EnvRepository, logger logger.Logger) *EnvUseCase {
	return &EnvUseCase{
		repo: r,
		log:  logger,
	}
}

func (u *EnvUseCase) ListRoutes(ctx context.Context) ([]domain.Env, error) {
	return u.repo.GetAll(ctx)
}
