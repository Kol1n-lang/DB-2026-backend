package payment

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/transport/http/payment"

	"github.com/google/uuid"
)

type PaymentRepository interface {
	CreatePayment(ctx context.Context, payment *domain.Payment) error
	UpdatePayment(ctx context.Context, payment *domain.Payment) error
	GetPaymentByNewsID(ctx context.Context, newsID uuid.UUID) (*domain.Payment, error)
	GetPaymentByInvoiceID(ctx context.Context, invoiceID int64) (*domain.Payment, error)
}

type NewsRepository interface {
	GetNewsByID(ctx context.Context, newsID uuid.UUID) (*domain.News, error)
	UpdateNewsStatusWithExpiry(ctx context.Context, newsID uuid.UUID, status domain.NewsStatus, publishedAt, expiresAt *time.Time) error
}

type PlanRepository interface {
	GetPlanByID(ctx context.Context, planID uuid.UUID) (*domain.NewsPlan, error)
	GetAllPlans(ctx context.Context) ([]domain.NewsPlan, error)
}

type Service struct {
	paymentRepo   PaymentRepository
	newsRepo      NewsRepository
	planRepo      PlanRepository
	merchantLogin string
	passwordFirst string
	isTest        bool
	successURL    string
	failURL       string
}

func NewService(
	paymentRepo PaymentRepository,
	newsRepo NewsRepository,
	planRepo PlanRepository,
	merchantLogin, passwordFirst string,
	isTest bool,
	successURL, failURL string,
) *Service {
	return &Service{
		paymentRepo:   paymentRepo,
		newsRepo:      newsRepo,
		planRepo:      planRepo,
		merchantLogin: merchantLogin,
		passwordFirst: passwordFirst,
		isTest:        isTest,
		successURL:    successURL,
		failURL:       failURL,
	}
}

func (s *Service) CreatePayment(ctx context.Context, newsID, userID, planID uuid.UUID) (string, error) {
	news, err := s.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return "", err
	}
	if news.Status != domain.NewsStatusDraft {
		return "", errors.New("news must be in DRAFT status")
	}

	plan, err := s.planRepo.GetPlanByID(ctx, planID)
	if err != nil {
		return "", err
	}

	payment := &domain.Payment{
		ID:     uuid.New(),
		NewsID: newsID,
		UserID: userID,
		PlanID: planID,
		Amount: plan.PriceCents,
		Status: domain.PaymentStatusPending,
	}

	if err := s.paymentRepo.CreatePayment(ctx, payment); err != nil {
		return "", err
	}

	paymentURL := s.buildRobokassaURL(payment, news)

	payment.PaymentURL = &paymentURL
	if err := s.paymentRepo.UpdatePayment(ctx, payment); err != nil {
		return "", err
	}

	return paymentURL, nil
}

func (s *Service) buildRobokassaURL(payment *domain.Payment, news *domain.News) string {
	outSum := float64(payment.Amount) / 100.0

	invId := payment.InvoiceID

	signStr := fmt.Sprintf(
		"%s:%.2f:%d:%s",
		s.merchantLogin,
		outSum,
		invId,
		s.passwordFirst,
	)

	hash := md5.Sum([]byte(signStr))
	signature := hex.EncodeToString(hash[:])

	return fmt.Sprintf(
		"https://auth.robokassa.ru/Merchant/Index.aspx?MerchantLogin=%s&OutSum=%.2f&InvId=%d&SignatureValue=%s&IsTest=1",
		s.merchantLogin,
		outSum,
		invId,
		signature,
	)
}

func (s *Service) ProcessSuccessfulPayment(ctx context.Context, invoiceID int64) error {
	payment, err := s.paymentRepo.GetPaymentByInvoiceID(ctx, invoiceID)
	if err != nil {
		return err
	}

	if payment.Status == domain.PaymentStatusPaid {
		return errors.New("payment already processed")
	}

	plan, err := s.planRepo.GetPlanByID(ctx, payment.PlanID)
	if err != nil {
		return err
	}

	news, err := s.newsRepo.GetNewsByID(ctx, payment.NewsID)
	if err != nil {
		return err
	}

	if news.Status != domain.NewsStatusDraft {
		return errors.New("news is not in DRAFT status")
	}

	payment.Status = domain.PaymentStatusPaid
	if err := s.paymentRepo.UpdatePayment(ctx, payment); err != nil {
		return err
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour)

	if err := s.newsRepo.UpdateNewsStatusWithExpiry(
		ctx,
		news.ID,
		domain.NewsStatusPublished,
		&now,
		&expiresAt,
	); err != nil {
		return err
	}

	return nil
}

func (s *Service) GetPlans(ctx context.Context) ([]payment.PlanOutput, error) {
	plans, err := s.planRepo.GetAllPlans(ctx)
	if err != nil {
		return nil, err
	}

	var result []payment.PlanOutput
	for _, plan := range plans {
		result = append(result, payment.PlanOutput{
			ID:           plan.ID,
			Name:         plan.Name,
			DurationDays: plan.DurationDays,
			PriceCents:   plan.PriceCents,
			PriceRubles:  float64(plan.PriceCents) / 100.0,
		})
	}

	return result, nil
}
