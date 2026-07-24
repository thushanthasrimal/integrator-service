package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/config"
	payherepkg "github.com/noventra/gearhound/services/api/internal/payment"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/shopspring/decimal"
)

// PaymentService orchestrates PayHere payments.
type PaymentService struct {
	cfg          *config.Config
	payments     *repository.PaymentRepository
	verification *repository.VerificationRepository
	listings     *repository.MarketplaceRepository
	vehicles     *repository.VehicleRepository
	users        *repository.UserRepository
	social       *repository.SocialRepository
}

func NewPaymentService(
	cfg *config.Config,
	payments *repository.PaymentRepository,
	verification *repository.VerificationRepository,
	listings *repository.MarketplaceRepository,
	vehicles *repository.VehicleRepository,
	users *repository.UserRepository,
	social *repository.SocialRepository,
) *PaymentService {
	return &PaymentService{
		cfg:          cfg,
		payments:     payments,
		verification: verification,
		listings:     listings,
		vehicles:     vehicles,
		users:        users,
		social:       social,
	}
}

func (s *PaymentService) resolveUser(ctx context.Context, firebaseUID string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *PaymentService) CreateVerificationCheckout(ctx context.Context, firebaseUID string, in domain.CreateVerificationPaymentInput) (*domain.PayHereCheckoutPayload, error) {
	if s.cfg.PayHereMerchantID == "" || s.cfg.PayHereMerchantSecret == "" {
		return nil, apperrors.Internal("PayHere is not configured", nil)
	}
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	vr, err := s.verification.GetRequest(ctx, in.VerificationRequestID)
	if err != nil {
		return nil, err
	}
	if vr.UserID != user.ID {
		return nil, apperrors.Forbidden("not your verification request")
	}
	if vr.Status != domain.VerificationRequestApprovedPayment {
		return nil, apperrors.BadRequest("verification request is not approved for payment")
	}
	amount, err := decimal.NewFromString(s.cfg.VerificationFeeLKR)
	if err != nil {
		return nil, apperrors.Internal("invalid verification fee config", err)
	}
	orderID := fmt.Sprintf("VR-%s", uuid.New().String())
	p := &domain.Payment{
		UserID:         user.ID,
		VehicleID:      &vr.VehicleID,
		ReferenceID:    vr.ID,
		PaymentType:    domain.PaymentTypeVerification,
		Amount:         amount,
		Currency:       "LKR",
		Status:         domain.PaymentStatusPending,
		PayHereOrderID: orderID,
	}
	if _, err := s.payments.Create(ctx, p); err != nil {
		return nil, err
	}
	return s.buildCheckout(user, orderID, amount, "GearHound Vehicle Verification"), nil
}

func (s *PaymentService) CreateListingCheckout(ctx context.Context, firebaseUID string, in domain.CreateListingPaymentInput) (*domain.PayHereCheckoutPayload, error) {
	if s.cfg.PayHereMerchantID == "" || s.cfg.PayHereMerchantSecret == "" {
		return nil, apperrors.Internal("PayHere is not configured", nil)
	}
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, in.ListingID)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("not your listing")
	}
	if l.Status != domain.ListingStatusPaymentPending {
		return nil, apperrors.BadRequest("listing is not pending payment")
	}
	amount, err := decimal.NewFromString(s.cfg.ListingFeeLKR)
	if err != nil {
		return nil, apperrors.Internal("invalid listing fee config", err)
	}
	orderID := fmt.Sprintf("LS-%s", uuid.New().String())
	vehicleID := l.VehicleID
	p := &domain.Payment{
		UserID:         user.ID,
		VehicleID:      &vehicleID,
		ReferenceID:    l.ID,
		PaymentType:    domain.PaymentTypeListing,
		Amount:         amount,
		Currency:       "LKR",
		Status:         domain.PaymentStatusPending,
		PayHereOrderID: orderID,
	}
	if _, err := s.payments.Create(ctx, p); err != nil {
		return nil, err
	}
	return s.buildCheckout(user, orderID, amount, "GearHound Listing Publication"), nil
}

// MockCompleteListingPayment activates a PAYMENT_PENDING listing owned by the caller.
// Used by the Flutter mock payment screen until PayHere is wired.
func (s *PaymentService) MockCompleteListingPayment(ctx context.Context, firebaseUID string, in domain.MockCompleteListingPaymentInput) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, in.ListingID)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("not your listing")
	}
	if l.Status != domain.ListingStatusPaymentPending {
		return nil, apperrors.BadRequest("listing is not pending payment")
	}
	if err := s.listings.ActivateListing(ctx, l.ID); err != nil {
		return nil, err
	}
	_ = s.social.CreateNotification(ctx, user.ID, "payment.success", map[string]any{
		"type":       "listing",
		"listing_id": l.ID,
		"mock":       true,
	})
	return s.listings.GetByID(ctx, l.ID)
}

func (s *PaymentService) buildCheckout(user *domain.User, orderID string, amount decimal.Decimal, items string) *domain.PayHereCheckoutPayload {
	amountStr := repository.FormatAmount(amount)
	hash := payherepkg.GeneratePayHereHash(s.cfg.PayHereMerchantID, orderID, amountStr, "LKR", s.cfg.PayHereMerchantSecret)
	notifyURL := s.cfg.BackendURL + "/v1/payments/webhook/payhere"
	return &domain.PayHereCheckoutPayload{
		CheckoutURL: payherepkg.CheckoutURL(s.cfg.PayHereSandbox),
		MerchantID:  s.cfg.PayHereMerchantID,
		ReturnURL:   s.cfg.FrontendURL + "payment/return",
		CancelURL:   s.cfg.FrontendURL + "payment/cancel",
		NotifyURL:   notifyURL,
		OrderID:     orderID,
		Items:       items,
		Currency:    "LKR",
		Amount:      amountStr,
		FirstName:   user.Name,
		LastName:    "User",
		Email:       user.Email,
		Phone:       "",
		Address:     "Colombo",
		City:        "Colombo",
		Country:     "Sri Lanka",
		Hash:        hash,
	}
}

func (s *PaymentService) HandleWebhook(ctx context.Context, payload domain.PayHereWebhookPayload) error {
	if s.cfg.PayHereMerchantSecret == "" {
		return apperrors.Internal("PayHere is not configured", nil)
	}
	if !payherepkg.VerifyWebhookMD5(
		payload.MerchantID, payload.OrderID, payload.PayHereAmount, payload.PayHereCurrency,
		payload.StatusCode, s.cfg.PayHereMerchantSecret, payload.MD5Sig,
	) {
		return apperrors.Unauthorized("invalid webhook signature")
	}
	if payload.StatusCode != "2" {
		return nil
	}
	exists, err := s.payments.PaymentIDExists(ctx, payload.PaymentID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	tx, err := s.payments.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	p, err := s.payments.GetByIDForUpdate(ctx, tx, payload.OrderID)
	if err != nil {
		return err
	}
	expected := repository.FormatAmount(p.Amount)
	if payload.PayHereAmount != expected {
		return apperrors.BadRequest("payment amount mismatch")
	}
	raw, _ := json.Marshal(payload)
	if err := s.payments.MarkSuccess(ctx, tx, p.ID, payload.PaymentID, raw); err != nil {
		return err
	}
	switch p.PaymentType {
	case domain.PaymentTypeVerification:
		if err := s.verification.MarkVerified(ctx, p.ReferenceID); err != nil {
			return err
		}
		if p.VehicleID != nil {
			if err := s.vehicles.SetVerified(ctx, *p.VehicleID); err != nil {
				return err
			}
		}
		vr, _ := s.verification.GetRequest(ctx, p.ReferenceID)
		if vr != nil {
			_ = s.social.CreateNotification(ctx, p.UserID, "payment.success", map[string]any{
				"type": "verification",
				"verification_request_id": p.ReferenceID,
			})
		}
	case domain.PaymentTypeListing:
		if err := s.listings.ActivateListing(ctx, p.ReferenceID); err != nil {
			return err
		}
		_ = s.social.CreateNotification(ctx, p.UserID, "payment.success", map[string]any{
			"type":      "listing",
			"listing_id": p.ReferenceID,
		})
	}
	return tx.Commit(ctx)
}
