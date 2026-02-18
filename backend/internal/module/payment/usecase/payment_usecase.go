package usecase

import (
	"context"

	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type PaymentUsecase struct {
	repo *repository.PaymentRepository
}

func NewPaymentUsecase(repo *repository.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: repo}
}

func (u *PaymentUsecase) GetPayments(
	ctx context.Context,
	status string,
	id string,
	sort string,
) ([]entity.Payment, error) {

	return u.repo.GetPayments(ctx, status, id, sort)
}

