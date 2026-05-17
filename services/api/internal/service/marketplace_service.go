package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// MarketplaceService handles listing logic.
type MarketplaceService struct {
	listings *repository.MarketplaceRepository
	vehicles *repository.VehicleRepository
	users    *repository.UserRepository
}

func NewMarketplaceService(listings *repository.MarketplaceRepository, vehicles *repository.VehicleRepository, users *repository.UserRepository) *MarketplaceService {
	return &MarketplaceService{listings: listings, vehicles: vehicles, users: users}
}

func (s *MarketplaceService) resolveUser(ctx context.Context, cognitoSub string) (*domain.User, error) {
	user, err := s.users.GetByCognitoSub(ctx, cognitoSub)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *MarketplaceService) Create(ctx context.Context, cognitoSub string, in domain.CreateListingInput) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, cognitoSub)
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
	return s.listings.Create(ctx, user.ID, in)
}

func (s *MarketplaceService) Update(ctx context.Context, cognitoSub string, id uuid.UUID, in domain.UpdateListingInput) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, cognitoSub)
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

func (s *MarketplaceService) Publish(ctx context.Context, cognitoSub string, id uuid.UUID) (*domain.MarketplaceListing, error) {
	user, err := s.resolveUser(ctx, cognitoSub)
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
	return s.listings.PublishPending(ctx, id)
}

func (s *MarketplaceService) GetByID(ctx context.Context, cognitoSub string, id uuid.UUID) (*domain.MarketplaceListing, error) {
	var viewerID *uuid.UUID
	if cognitoSub != "" {
		if user, err := s.resolveUser(ctx, cognitoSub); err == nil {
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
	}
	return l, nil
}

func (s *MarketplaceService) Search(ctx context.Context, cognitoSub string, f domain.ListingFilters) ([]domain.MarketplaceListing, error) {
	var viewerID *uuid.UUID
	if cognitoSub != "" {
		if user, err := s.resolveUser(ctx, cognitoSub); err == nil {
			viewerID = &user.ID
		}
	}
	return s.listings.Search(ctx, f, viewerID)
}

func (s *MarketplaceService) Save(ctx context.Context, cognitoSub string, listingID uuid.UUID) error {
	user, err := s.resolveUser(ctx, cognitoSub)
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

func (s *MarketplaceService) PlaceBid(ctx context.Context, cognitoSub string, listingID uuid.UUID, in domain.PlaceBidInput) (*domain.Bid, error) {
	user, err := s.resolveUser(ctx, cognitoSub)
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
