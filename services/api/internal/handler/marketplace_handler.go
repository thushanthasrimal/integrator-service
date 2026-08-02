package handler

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
	"github.com/shopspring/decimal"
)

// MarketplaceHandler handles marketplace routes.
type MarketplaceHandler struct {
	marketplace *service.MarketplaceService
}

func NewMarketplaceHandler(marketplace *service.MarketplaceService) *MarketplaceHandler {
	return &MarketplaceHandler{marketplace: marketplace}
}

func (h *MarketplaceHandler) Create(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	var raw map[string]any
	if err := c.BodyParser(&raw); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	vehicleID, err := uuid.Parse(asString(raw["vehicle_id"]))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle_id"))
	}
	price, err := parseDecimal(raw["price"])
	if err != nil || !price.GreaterThan(decimal.Zero) {
		return response.Fail(c, apperrors.BadRequest("valid price is required"))
	}
	currency := asString(raw["currency"])
	if currency == "" {
		currency = "LKR"
	}
	auction, _ := raw["auction_enabled"].(bool)
	in := domain.CreateListingInput{
		VehicleID:      vehicleID,
		Price:          price,
		Currency:       currency,
		AuctionEnabled: auction,
	}
	l, err := h.marketplace.Create(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, l)
}

func (h *MarketplaceHandler) Update(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	var in domain.UpdateListingInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	l, err := h.marketplace.Update(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, l)
}

func (h *MarketplaceHandler) Publish(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	l, err := h.marketplace.Publish(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, l)
}

func (h *MarketplaceHandler) GetByID(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	l, err := h.marketplace.GetByID(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, l)
}

func (h *MarketplaceHandler) List(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	f := domain.ListingFilters{
		Query:        c.Query("q"),
		Brand:        c.Query("brand"),
		Model:        c.Query("model"),
		VerifiedOnly: c.Query("verified_only") == "true",
		AuctionOnly:  c.Query("auction_enabled") == "true",
		Cursor:       c.Query("cursor"),
	}
	if v := c.Query("seller_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return response.Fail(c, apperrors.BadRequest("invalid seller_id"))
		}
		f.SellerID = &id
	}
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.Limit = n
		}
	}
	if v := c.Query("year_min"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.YearMin = &n
		}
	}
	if v := c.Query("year_max"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			f.YearMax = &n
		}
	}
	if v := c.Query("price_min"); v != "" {
		if d, err := decimal.NewFromString(v); err == nil {
			f.PriceMin = &d
		}
	}
	if v := c.Query("price_max"); v != "" {
		if d, err := decimal.NewFromString(v); err == nil {
			f.PriceMax = &d
		}
	}
	list, err := h.marketplace.Search(c.Context(), claims.Sub, f)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"listings": list})
}

func (h *MarketplaceHandler) Save(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	if err := h.marketplace.Save(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"saved": true})
}

func (h *MarketplaceHandler) PlaceBid(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	var in domain.PlaceBidInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	b, err := h.marketplace.PlaceBid(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, b)
}

func (h *MarketplaceHandler) ListBids(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	bids, err := h.marketplace.ListBids(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"bids": bids})
}

func (h *MarketplaceHandler) CreateInquiry(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	var in domain.CreateListingInquiryInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	inq, err := h.marketplace.CreateInquiry(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, inq)
}

func (h *MarketplaceHandler) ListListingInquiries(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	list, err := h.marketplace.ListListingInquiries(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"inquiries": list})
}

func (h *MarketplaceHandler) ListMyInquiries(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	role := c.Query("role")
	list, err := h.marketplace.ListMyInquiries(c.Context(), claims.Sub, role)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"inquiries": list})
}

func (h *MarketplaceHandler) OpenConversation(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	var in domain.OpenConversationInput
	_ = c.BodyParser(&in)
	conv, err := h.marketplace.OpenConversation(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, conv)
}

func (h *MarketplaceHandler) ListMyConversations(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	list, totalUnread, err := h.marketplace.ListMyConversations(c.Context(), claims.Sub)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{
		"conversations": list,
		"unread_count":  totalUnread,
	})
}

func (h *MarketplaceHandler) UnreadConversationCount(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	n, err := h.marketplace.UnreadConversationCount(c.Context(), claims.Sub)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"unread_count": n})
}

func (h *MarketplaceHandler) ListListingConversations(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid listing id"))
	}
	list, err := h.marketplace.ListListingConversations(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"conversations": list})
}

func (h *MarketplaceHandler) GetConversation(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid conversation id"))
	}
	conv, err := h.marketplace.GetConversation(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, conv)
}

func (h *MarketplaceHandler) ListMessages(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid conversation id"))
	}
	list, err := h.marketplace.ListMessages(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"messages": list})
}

func (h *MarketplaceHandler) SendMessage(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid conversation id"))
	}
	var in domain.SendMessageInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	msg, err := h.marketplace.SendMessage(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, msg)
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}

func parseDecimal(v any) (decimal.Decimal, error) {
	switch t := v.(type) {
	case nil:
		return decimal.Zero, fmt.Errorf("missing")
	case string:
		return decimal.NewFromString(t)
	case float64:
		return decimal.NewFromFloat(t), nil
	case float32:
		return decimal.NewFromFloat32(t), nil
	case int:
		return decimal.NewFromInt(int64(t)), nil
	case int64:
		return decimal.NewFromInt(t), nil
	default:
		return decimal.NewFromString(fmt.Sprint(t))
	}
}
