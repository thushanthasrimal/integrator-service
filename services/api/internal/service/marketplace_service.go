package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/internal/storage"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/shopspring/decimal"
)

// MarketplaceService handles listing logic.
type MarketplaceService struct {
	listings *repository.MarketplaceRepository
	vehicles *repository.VehicleRepository
	users    *repository.UserRepository
	storage  *storage.S3Storage
}

func NewMarketplaceService(
	listings *repository.MarketplaceRepository,
	vehicles *repository.VehicleRepository,
	users *repository.UserRepository,
	s3 *storage.S3Storage,
) *MarketplaceService {
	return &MarketplaceService{listings: listings, vehicles: vehicles, users: users, storage: s3}
}

func (s *MarketplaceService) resolveUser(ctx context.Context, firebaseUID string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *MarketplaceService) Create(ctx context.Context, firebaseUID string, in domain.CreateListingInput) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	v, err := s.vehicles.GetByID(ctx, in.VehicleID)
	if err != nil {
		return nil, err
	}
	if v.OwnerID != user.ID {
		return nil, apperrors.Forbidden("vehicle does not belong to seller")
	}
	if in.Price.IsNegative() || in.Price.IsZero() {
		return nil, apperrors.BadRequest("price must be greater than zero")
	}
	// NUMERIC(14,2) — keep clients from causing opaque DB overflow errors.
	if in.Price.GreaterThan(decimal.RequireFromString("999999999999.99")) {
		return nil, apperrors.BadRequest("price is too large")
	}

	existing, err := s.listings.GetOpenListingForVehicle(ctx, user.ID, in.VehicleID)
	if err == nil && existing != nil {
		switch existing.Status {
		case domain.ListingStatusActive:
			return nil, apperrors.Conflict("this vehicle is already listed for sale")
		case domain.ListingStatusPaymentPending:
			// Resume unfinished checkout (unique index allows only one pending/active per vehicle).
			return existing, nil
		case domain.ListingStatusDraft:
			cur := defaultCurrency(in.Currency)
			return s.listings.Update(ctx, existing.ID, domain.UpdateListingInput{
				Price:          &in.Price,
				Currency:       &cur,
				AuctionEnabled: &in.AuctionEnabled,
			})
		}
	} else if err != nil && !isNotFound(err) {
		return nil, err
	}

	return s.listings.Create(ctx, user.ID, in)
}

func defaultCurrency(c string) string {
	if c == "" {
		return "LKR"
	}
	return c
}

func (s *MarketplaceService) Update(ctx context.Context, firebaseUID string, id uuid.UUID, in domain.UpdateListingInput) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("not the listing owner")
	}
	if l.Status != domain.ListingStatusDraft {
		return nil, apperrors.BadRequest("only draft listings can be edited")
	}
	return s.listings.Update(ctx, id, in)
}

func (s *MarketplaceService) Publish(ctx context.Context, firebaseUID string, id uuid.UUID) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("not the listing owner")
	}
	switch l.Status {
	case domain.ListingStatusPaymentPending:
		return l, nil
	case domain.ListingStatusActive:
		return nil, apperrors.Conflict("listing is already active")
	case domain.ListingStatusDraft:
		return s.listings.PublishPending(ctx, id)
	default:
		return nil, apperrors.BadRequest("listing cannot be published from status " + l.Status)
	}
}

func (s *MarketplaceService) GetByID(ctx context.Context, firebaseUID string, id uuid.UUID) (*domain.MarketplaceListing, error) {
	var viewerID *uuid.UUID
	if firebaseUID != "" {
		if user, err := s.resolveUser(ctx, firebaseUID); err == nil {
			viewerID = &user.ID
		}
	}
	l, err := s.listings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.Status != domain.ListingStatusActive {
		if viewerID == nil || l.SellerID != *viewerID {
			return nil, apperrors.NotFound("listing not found")
		}
	}
	if v, err := s.vehicles.GetByID(ctx, l.VehicleID); err == nil {
		l.Vehicle = v
		s.attachVehicleMedia(ctx, l.Vehicle)
	}
	return l, nil
}

func (s *MarketplaceService) Search(ctx context.Context, firebaseUID string, f domain.ListingFilters) ([]domain.MarketplaceListing, error) {
	var viewerID *uuid.UUID
	if firebaseUID != "" {
		if user, err := s.resolveUser(ctx, firebaseUID); err == nil {
			viewerID = &user.ID
		}
	}
	list, err := s.listings.Search(ctx, f, viewerID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if v, err := s.vehicles.GetByID(ctx, list[i].VehicleID); err == nil {
			list[i].Vehicle = v
			s.attachVehicleMedia(ctx, list[i].Vehicle)
		}
	}
	return list, nil
}

func (s *MarketplaceService) Save(ctx context.Context, firebaseUID string, listingID uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return err
	}
	if l.Status != domain.ListingStatusActive {
		return apperrors.BadRequest("listing is not active")
	}
	return s.listings.Save(ctx, user.ID, listingID)
}

func (s *MarketplaceService) PlaceBid(ctx context.Context, firebaseUID string, listingID uuid.UUID, in domain.PlaceBidInput) (*domain.Bid, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if !l.AuctionEnabled {
		return nil, apperrors.BadRequest("auction not enabled for this listing")
	}
	if l.Status != domain.ListingStatusActive {
		return nil, apperrors.BadRequest("listing is not active")
	}
	if l.SellerID == user.ID {
		return nil, apperrors.BadRequest("cannot bid on own listing")
	}
	return s.listings.PlaceBid(ctx, listingID, user.ID, in.Amount)
}

func (s *MarketplaceService) ListBids(ctx context.Context, listingID uuid.UUID) ([]domain.Bid, error) {
	return s.listings.ListBids(ctx, listingID)
}

func (s *MarketplaceService) CreateInquiry(ctx context.Context, firebaseUID string, listingID uuid.UUID, in domain.CreateListingInquiryInput) (*domain.ListingInquiry, error) {
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		return nil, apperrors.BadRequest("message is required")
	}
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if l.Status != domain.ListingStatusActive {
		return nil, apperrors.BadRequest("can only contact seller on active listings")
	}
	if l.SellerID == user.ID {
		return nil, apperrors.BadRequest("cannot inquire on your own listing")
	}
	return s.listings.CreateInquiry(ctx, listingID, user.ID, l.SellerID, msg)
}

func (s *MarketplaceService) ListListingInquiries(ctx context.Context, firebaseUID string, listingID uuid.UUID) ([]domain.ListingInquiry, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("only the seller can view listing inquiries")
	}
	return s.listings.ListInquiriesForListing(ctx, listingID)
}

func (s *MarketplaceService) ListMyInquiries(ctx context.Context, firebaseUID string, role string) ([]domain.ListingInquiry, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	return s.listings.ListInquiriesForUser(ctx, user.ID, role)
}

func (s *MarketplaceService) attachVehicleMedia(ctx context.Context, v *domain.Vehicle) {
	if v == nil {
		return
	}
	media, err := s.vehicles.ListMedia(ctx, v.ID)
	if err != nil {
		return
	}
	if s.storage != nil {
		for i := range media {
			if media[i].S3Key == "" {
				continue
			}
			if url, err := s.storage.PresignGet(ctx, media[i].S3Key); err == nil {
				media[i].URL = url
			}
		}
	}
	v.Media = media
}

func (s *MarketplaceService) OpenConversation(ctx context.Context, firebaseUID string, listingID uuid.UUID, in domain.OpenConversationInput) (*domain.ListingConversation, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if l.Status != domain.ListingStatusActive {
		return nil, apperrors.BadRequest("can only message on active listings")
	}
	if l.SellerID == user.ID {
		return nil, apperrors.BadRequest("cannot message yourself on your own listing")
	}
	conv, err := s.listings.GetOrCreateConversation(ctx, listingID, user.ID, l.SellerID)
	if err != nil {
		return nil, err
	}
	if msg := strings.TrimSpace(in.Message); msg != "" {
		if _, err := s.listings.AddMessage(ctx, conv.ID, user.ID, msg); err != nil {
			return nil, err
		}
		// Reload for updated_at / last message preview consistency.
		if refreshed, err := s.listings.GetConversationByID(ctx, conv.ID); err == nil {
			conv = refreshed
		}
	}
	return s.enrichConversation(ctx, conv)
}

func (s *MarketplaceService) ListMyConversations(ctx context.Context, firebaseUID string) ([]domain.ListingConversation, int, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, 0, err
	}
	list, err := s.listings.ListConversationsForUser(ctx, user.ID)
	if err != nil {
		return nil, 0, err
	}
	totalUnread := 0
	for i := range list {
		s.attachConversationCover(ctx, &list[i])
		totalUnread += list[i].UnreadCount
	}
	return list, totalUnread, nil
}

func (s *MarketplaceService) UnreadConversationCount(ctx context.Context, firebaseUID string) (int, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return 0, err
	}
	return s.listings.CountUnreadMessagesForUser(ctx, user.ID)
}

func (s *MarketplaceService) ListListingConversations(ctx context.Context, firebaseUID string, listingID uuid.UUID) ([]domain.ListingConversation, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	l, err := s.listings.GetByID(ctx, listingID)
	if err != nil {
		return nil, err
	}
	if l.SellerID != user.ID {
		return nil, apperrors.Forbidden("only the seller can list listing conversations")
	}
	list, err := s.listings.ListConversationsForListing(ctx, listingID, user.ID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		s.attachConversationCover(ctx, &list[i])
	}
	return list, nil
}

func (s *MarketplaceService) GetConversation(ctx context.Context, firebaseUID string, conversationID uuid.UUID) (*domain.ListingConversation, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	conv, err := s.listings.GetConversationByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	if conv.BuyerID != user.ID && conv.SellerID != user.ID {
		return nil, apperrors.Forbidden("not a conversation participant")
	}
	return s.enrichConversation(ctx, conv)
}

func (s *MarketplaceService) ListMessages(ctx context.Context, firebaseUID string, conversationID uuid.UUID) ([]domain.ListingMessage, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	conv, err := s.listings.GetConversationByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	if conv.BuyerID != user.ID && conv.SellerID != user.ID {
		return nil, apperrors.Forbidden("not a conversation participant")
	}
	msgs, err := s.listings.ListMessages(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	// Opening the thread marks inbound messages as read for the badge count.
	_ = s.listings.MarkConversationRead(ctx, conversationID, user.ID)
	return msgs, nil
}

func (s *MarketplaceService) SendMessage(ctx context.Context, firebaseUID string, conversationID uuid.UUID, in domain.SendMessageInput) (*domain.ListingMessage, error) {
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return nil, apperrors.BadRequest("message body is required")
	}
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	conv, err := s.listings.GetConversationByID(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	if conv.BuyerID != user.ID && conv.SellerID != user.ID {
		return nil, apperrors.Forbidden("not a conversation participant")
	}
	return s.listings.AddMessage(ctx, conversationID, user.ID, body)
}

func (s *MarketplaceService) enrichConversation(ctx context.Context, conv *domain.ListingConversation) (*domain.ListingConversation, error) {
	if conv == nil {
		return nil, apperrors.NotFound("conversation not found")
	}
	title, vehicleID, err := s.listings.ConversationListingTitle(ctx, conv.ListingID)
	if err == nil {
		conv.ListingTitle = title
		media, _ := s.vehicles.ListMedia(ctx, vehicleID)
		if s.storage != nil {
			for _, m := range media {
				if m.S3Key == "" {
					continue
				}
				if url, err := s.storage.PresignGet(ctx, m.S3Key); err == nil && url != "" {
					conv.CoverURL = url
					break
				}
			}
		}
	}
	msgs, err := s.listings.ListMessages(ctx, conv.ID)
	if err == nil && len(msgs) > 0 {
		last := msgs[len(msgs)-1]
		conv.LastMessage = &last
	}
	return conv, nil
}

func (s *MarketplaceService) attachConversationCover(ctx context.Context, conv *domain.ListingConversation) {
	if conv == nil {
		return
	}
	_, vehicleID, err := s.listings.ConversationListingTitle(ctx, conv.ListingID)
	if err != nil {
		return
	}
	media, err := s.vehicles.ListMedia(ctx, vehicleID)
	if err != nil || s.storage == nil {
		return
	}
	for _, m := range media {
		if m.S3Key == "" {
			continue
		}
		if url, err := s.storage.PresignGet(ctx, m.S3Key); err == nil && url != "" {
			conv.CoverURL = url
			return
		}
	}
}
