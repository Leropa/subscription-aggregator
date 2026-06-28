package usecase

import (
	"subscription-aggregator/internal/domain"
	"subscription-aggregator/internal/repository"

	"github.com/google/uuid"
)

type SubscriptionUseCase struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionUseCase(repo *repository.SubscriptionRepository) *SubscriptionUseCase {
	return &SubscriptionUseCase{repo: repo}
}

func (u *SubscriptionUseCase) Create(sub *domain.Subscription) error {
	sub.ID = uuid.New()
	return u.repo.Create(sub)
}

func (u *SubscriptionUseCase) Get(id uuid.UUID) (*domain.Subscription, error) {
	return u.repo.GetByID(id)
}

func (u *SubscriptionUseCase) Update(sub *domain.Subscription) error {
	return u.repo.Update(sub)
}

func (u *SubscriptionUseCase) Delete(id uuid.UUID) error {
	return u.repo.Delete(id)
}

func (u *SubscriptionUseCase) List() ([]domain.Subscription, error) {
	return u.repo.List()
}

func (u *SubscriptionUseCase) GetTotalCost(filter domain.Filter) (int, error) {
	return u.repo.CalculateTotalCost(filter)
}
