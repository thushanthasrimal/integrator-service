package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/internal/config"
	"github.com/noventra/gearhound/services/api/internal/handler"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/payment"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/internal/storage"
	"github.com/noventra/gearhound/services/api/internal/webhook"
)

// Application holds wired dependencies.
type Application struct {
	Config *config.Config
	DB     *postgres.DB
	Fiber  *fiber.App
}

// New wires dependencies and returns the application.
func New(ctx context.Context, cfg *config.Config) (*Application, error) {
	var db *postgres.DB
	if cfg.DatabaseURL != "" {
		var err error
		db, err = postgres.New(ctx, cfg.DatabaseURL)
		if err != nil {
			slog.Warn("database unavailable, running without persistence", "error", err)
		}
	} else {
		slog.Warn("DATABASE_URL not set, running without persistence")
	}

	s3Storage, err := storage.NewS3Storage(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("s3 storage: %w", err)
	}

	userRepo := repository.NewUserRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)
	marketplaceRepo := repository.NewMarketplaceRepository(db)
	verificationRepo := repository.NewVerificationRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	followRepo := repository.NewFollowRepository(db)
	socialRepo := repository.NewSocialRepository(db)

	userSvc := service.NewUserService(userRepo)
	vehicleSvc := service.NewVehicleService(vehicleRepo, userRepo, s3Storage)
	marketplaceSvc := service.NewMarketplaceService(marketplaceRepo, vehicleRepo, userRepo)
	verificationSvc := service.NewVerificationService(verificationRepo, vehicleRepo, userRepo, socialRepo, s3Storage)
	paymentSvc := service.NewPaymentService(cfg, paymentRepo, verificationRepo, marketplaceRepo, vehicleRepo, userRepo, socialRepo)
	followSvc := service.NewFollowService(followRepo, userRepo, vehicleRepo)
	socialSvc := service.NewSocialService(socialRepo, userRepo)

	auth := middleware.NewAuthMiddleware(cfg)

	handlers := Handlers{
		Health:       handler.NewHealthHandler(db),
		User:         handler.NewUserHandler(userSvc),
		Vehicle:      handler.NewVehicleHandler(vehicleSvc),
		Marketplace:  handler.NewMarketplaceHandler(marketplaceSvc),
		Verification: handler.NewVerificationHandler(verificationSvc),
		Admin:        handler.NewAdminHandler(verificationSvc),
		Follow:       handler.NewFollowHandler(followSvc),
		Social:       handler.NewSocialHandler(socialSvc),
		Payment:      payment.NewHandler(paymentSvc),
		Webhook:      webhook.NewPayHereHandler(paymentSvc),
	}

	fiberApp := NewFiberApp(cfg, auth, userRepo, handlers)

	return &Application{
		Config: cfg,
		DB:     db,
		Fiber:  fiberApp,
	}, nil
}

// Close releases resources.
func (a *Application) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}

// Listen starts the HTTP server on the configured port.
func (a *Application) Listen() error {
	addr := fmt.Sprintf(":%s", a.Config.Port)
	slog.Info("starting server", "addr", addr, "env", a.Config.Env)
	return a.Fiber.Listen(addr)
}
