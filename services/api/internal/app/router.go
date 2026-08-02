package app

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/noventra/gearhound/services/api/internal/config"
	"github.com/noventra/gearhound/services/api/internal/handler"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/internal/webhook"
)

// Handlers groups HTTP handlers for routing.
type Handlers struct {
	Health       *handler.HealthHandler
	User         *handler.UserHandler
	Vehicle      *handler.VehicleHandler
	Marketplace  *handler.MarketplaceHandler
	Verification *handler.VerificationHandler
	Admin        *handler.AdminHandler
	Follow       *handler.FollowHandler
	Social       *handler.SocialHandler
	Payment      *handler.PaymentHandler
	Webhook      *webhook.PayHereHandler
}

// NewFiberApp builds the Fiber application with routes and middleware.
func NewFiberApp(cfg *config.Config, auth *middleware.AuthMiddleware, users *repository.UserRepository, h Handlers) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "GearHound API",
		ErrorHandler: defaultErrorHandler,
	})

	app.Use(recover.New())
	app.Use(compress.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, " + middleware.RequestIDHeader,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
	}))
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())

	app.Get("/health", h.Health.Health)

	v1 := app.Group("/v1")

	// Public webhook (PayHere — no Firebase auth)
	v1.Post("/payments/webhook/payhere", h.Webhook.Notify)

	authGroup := v1.Group("", auth.Protect())
	admin := middleware.RequireAdmin(users)

	// Auth & users
	authGroup.Get("/users/me", h.User.GetMe)
	authGroup.Put("/users/me", h.User.UpdateMe)
	authGroup.Get("/users/me/inquiries", h.Marketplace.ListMyInquiries)
	authGroup.Get("/users/me/conversations", h.Marketplace.ListMyConversations)
	authGroup.Get("/users/me/conversations/unread-count", h.Marketplace.UnreadConversationCount)
	authGroup.Post("/auth/sync-profile", h.User.SyncProfile)
	authGroup.Get("/users/:id", h.User.GetByID)
	authGroup.Post("/users/:id/follow", h.Follow.FollowUser)
	authGroup.Delete("/users/:id/follow", h.Follow.UnfollowUser)

	// Vehicles
	authGroup.Post("/vehicles", h.Vehicle.Create)
	authGroup.Get("/users/me/vehicles", h.Vehicle.ListMine)
	authGroup.Get("/users/:id/vehicles", h.Vehicle.ListByOwner)
	authGroup.Get("/vehicles/:id", h.Vehicle.GetByID)
	authGroup.Put("/vehicles/:id", h.Vehicle.Update)
	authGroup.Delete("/vehicles/:id", h.Vehicle.Delete)
	authGroup.Get("/vehicles/:id/verification", h.Vehicle.GetVerification)
	authGroup.Post("/vehicles/:id/follow", h.Follow.FollowVehicle)
	authGroup.Delete("/vehicles/:id/follow", h.Follow.UnfollowVehicle)
	authGroup.Post("/vehicles/:id/media/presign", h.Vehicle.PresignMedia)
	authGroup.Post("/vehicles/:id/media/confirm", h.Vehicle.ConfirmMedia)
	authGroup.Post("/vehicles/:id/documents/presign", h.Vehicle.PresignDocument)
	authGroup.Post("/vehicles/:id/documents/confirm", h.Vehicle.ConfirmDocument)
	authGroup.Post("/vehicles/:id/modifications", h.Vehicle.CreateModification)
	authGroup.Put("/vehicles/:id/modifications/:modId", h.Vehicle.UpdateModification)
	authGroup.Delete("/vehicles/:id/modifications/:modId", h.Vehicle.DeleteModification)

	// Marketplace
	authGroup.Post("/marketplace/listings", h.Marketplace.Create)
	authGroup.Put("/marketplace/listings/:id", h.Marketplace.Update)
	authGroup.Post("/marketplace/listings/:id/publish", h.Marketplace.Publish)
	authGroup.Get("/marketplace/listings/:id", h.Marketplace.GetByID)
	authGroup.Get("/marketplace/listings", h.Marketplace.List)
	authGroup.Post("/marketplace/listings/:id/save", h.Marketplace.Save)
	authGroup.Post("/marketplace/listings/:id/bids", h.Marketplace.PlaceBid)
	authGroup.Get("/marketplace/listings/:id/bids", h.Marketplace.ListBids)
	authGroup.Post("/marketplace/listings/:id/inquiries", h.Marketplace.CreateInquiry)
	authGroup.Get("/marketplace/listings/:id/inquiries", h.Marketplace.ListListingInquiries)
	authGroup.Post("/marketplace/listings/:id/conversations", h.Marketplace.OpenConversation)
	authGroup.Get("/marketplace/listings/:id/conversations", h.Marketplace.ListListingConversations)
	authGroup.Get("/conversations/:id", h.Marketplace.GetConversation)
	authGroup.Get("/conversations/:id/messages", h.Marketplace.ListMessages)
	authGroup.Post("/conversations/:id/messages", h.Marketplace.SendMessage)

	// Payments
	authGroup.Post("/payments/create-verification", h.Payment.CreateVerification)
	authGroup.Post("/payments/create-listing", h.Payment.CreateListing)
	authGroup.Post("/payments/mock-complete-listing", h.Payment.MockCompleteListing)

	// Inspection & verification
	authGroup.Get("/inspection-centers/nearby", h.Verification.ListNearbyCenters)
	authGroup.Get("/inspection-centers/:id", h.Verification.GetCenter)
	authGroup.Post("/verification-requests", h.Verification.CreateRequest)
	authGroup.Get("/verification-requests", h.Verification.ListRequests)
	authGroup.Get("/verification-requests/:id", h.Verification.GetRequest)
	authGroup.Post("/verification-requests/:id/documents/presign", h.Verification.PresignDocument)
	authGroup.Post("/verification-requests/:id/documents/confirm", h.Verification.ConfirmDocument)

	// Social
	authGroup.Post("/vehicles/:id/comments", h.Social.CreateVehicleComment)
	authGroup.Get("/vehicles/:id/comments", h.Social.ListVehicleComments)
	authGroup.Delete("/vehicles/:id/comments/:commentId", h.Social.DeleteComment)
	authGroup.Post("/vehicles/:id/likes", h.Social.LikeVehicle)
	authGroup.Delete("/vehicles/:id/likes", h.Social.UnlikeVehicle)
	authGroup.Post("/groups", h.Social.CreateGroup)
	authGroup.Get("/groups/:id", h.Social.GetGroup)
	authGroup.Put("/groups/:id", h.Social.UpdateGroup)
	authGroup.Delete("/groups/:id", h.Social.DeleteGroup)
	authGroup.Post("/groups/:id/join", h.Social.JoinGroup)
	authGroup.Get("/notifications", h.Social.ListNotifications)
	authGroup.Put("/notifications/:id/read", h.Social.MarkNotificationRead)
	authGroup.Post("/devices/register", h.Social.RegisterDevice)

	// Admin
	adminGroup := authGroup.Group("/admin", admin)
	adminGroup.Post("/verification-requests/:id/approve", h.Admin.ApproveVerification)
	adminGroup.Post("/verification-requests/:id/reject", h.Admin.RejectVerification)
	adminGroup.Post("/inspection-centers", h.Admin.CreateInspectionCenter)

	return app
}

func defaultErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    "REQUEST_ERROR",
			"message": err.Error(),
		},
	})
}
