package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/bol-platform/backend/internal/auth"
	"github.com/bol-platform/backend/internal/config"
	"github.com/bol-platform/backend/internal/database"
	"github.com/bol-platform/backend/internal/emailoutbox"
	"github.com/bol-platform/backend/internal/files"
	"github.com/bol-platform/backend/internal/httpapi"
	"github.com/bol-platform/backend/internal/mailer"
	"github.com/bol-platform/backend/internal/ratelimit"
	"github.com/bol-platform/backend/internal/service"
	"github.com/bol-platform/backend/internal/storage"
	"github.com/bol-platform/backend/internal/whatsapp"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Support both backend/.env and the repository-root .env used by the Makefile.
	_ = godotenv.Load("../.env")
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database unavailable", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	var redisClient *redis.Client
	if cfg.RedisURL != "" {
		options, parseErr := redis.ParseURL(cfg.RedisURL)
		if parseErr != nil {
			log.Warn("redis url invalid; continuing without redis", "error", parseErr)
		} else {
			client := redis.NewClient(options)
			pingCtx, pingCancel := context.WithTimeout(ctx, 2*time.Second)
			if pingErr := client.Ping(pingCtx).Err(); pingErr != nil {
				log.Warn("redis unavailable; rate limits will use the in-process fallback", "error", pingErr)
				_ = client.Close()
			} else {
				redisClient = client
				defer client.Close()
			}
			pingCancel()
		}
	}

	var mail mailer.Mailer = &mailer.LogMailer{Logger: log, AppURL: cfg.AppURL}
	var outboxSender *mailer.PlunkMailer
	if cfg.PlunkSecretKey != "" {
		plunk := mailer.NewPlunk(mailer.PlunkOptions{
			SecretKey:        cfg.PlunkSecretKey,
			AppURL:           cfg.AppURL,
			AuthFromEmail:    cfg.PlunkFromEmail,
			SupportFromEmail: cfg.PlunkSupportFromEmail,
			WelcomeFromEmail: cfg.PlunkWelcomeFromEmail,
		})
		// Direct emails are persisted in the outbox and delivered by the worker
		// below; Plunk workflows still own the welcome and reminder sequences.
		plunk.Queue = emailoutbox.NewEnqueuer(pool, cfg.EmailRetryLimit+1, log)
		mail = plunk
		outboxSender = plunk
	}
	authManager := auth.NewManager(cfg.JWTSecret, cfg.AccessTTL)
	svc := service.New(pool, authManager, redisClient, cfg, mail, log)

	// Object storage is optional in development; uploads return 503 until the
	// R2 credentials are present.
	if cfg.R2Configured() {
		store, storeErr := storage.NewR2(context.Background(), storage.R2Config{
			AccountID:       cfg.R2AccountID,
			AccessKeyID:     cfg.R2AccessKeyID,
			SecretAccessKey: cfg.R2SecretAccessKey,
			Bucket:          cfg.R2Bucket,
			Endpoint:        cfg.R2Endpoint,
			PublicBaseURL:   cfg.R2PublicBaseURL,
			PresignTTL:      cfg.R2PresignTTL,
		})
		if storeErr != nil {
			log.Warn("object storage is unavailable; uploads will be disabled", "error", storeErr)
		} else {
			svc.Files = files.New(store, files.NewPGRepository(pool)).WithTTL(cfg.R2PresignTTL)
			log.Info("object storage enabled", "bucket", cfg.R2Bucket, "public_base", cfg.R2PublicBaseURL)
		}
	} else {
		log.Info("object storage disabled; set R2_* to enable uploads")
	}
	bootstrapCtx, bootstrapCancel := context.WithTimeout(context.Background(), 10*time.Second)
	created, bootstrapErr := svc.EnsureSuperAdmin(bootstrapCtx, cfg.SuperAdminEmail, cfg.SuperAdminPassword)
	bootstrapCancel()
	if bootstrapErr != nil {
		log.Warn("could not bootstrap the platform super admin", "error", bootstrapErr)
	} else if created {
		log.Info("platform super admin created", "email", cfg.SuperAdminEmail)
	}
	// WhatsApp is optional. The provider is chosen by WHATSAPP_PROVIDER and
	// everything downstream talks to the provider-independent sender.
	whatsAppSender, whatsAppErr := whatsapp.New(whatsapp.Options{
		Provider: cfg.WhatsAppProvider,
		Meta: whatsapp.MetaOptions{
			AccessToken:   cfg.WhatsAppAccessToken,
			PhoneNumberID: cfg.WhatsAppPhoneNumberID,
			APIVersion:    cfg.WhatsAppGraphAPIVersion,
		},
		WAHA: whatsapp.WAHAOptions{
			BaseURL: cfg.WhatsAppWAHABaseURL,
			APIKey:  cfg.WhatsAppWAHAAPIKey,
			Session: cfg.WhatsAppWAHASession,
		},
		Templates: whatsapp.TemplateConfig{
			VerificationName:     cfg.WhatsAppOTPTemplate,
			VerificationLanguage: cfg.WhatsAppTemplateLanguage,
			BookingName:          cfg.WhatsAppBookingTemplate,
			DeliveryName:         cfg.WhatsAppDeliveryTemplate,
		},
		RetryLimit:     cfg.WhatsAppRetryLimit,
		RetryBaseDelay: cfg.WhatsAppRetryBaseDelay,
	}, whatsapp.NewPGStatusStore(pool), log)
	if whatsAppErr != nil {
		log.Warn("WhatsApp notifications are unavailable; verification and shipping updates will be skipped",
			"provider", cfg.WhatsAppProvider, "error", whatsAppErr)
	} else {
		svc.WhatsApp = whatsAppSender
		log.Info("WhatsApp notifications enabled", "provider", whatsAppSender.ProviderName())
	}
	appCtx, stopApp := context.WithCancel(context.Background())
	defer stopApp()
	if outboxSender != nil {
		worker := emailoutbox.NewWorker(pool, outboxSender, log)
		go worker.Run(appCtx)
		if cfg.EmailFailureAlertThreshold > 0 {
			alerter := emailoutbox.NewAlerter(pool, mail, log, cfg.EmailFailureAlertThreshold)
			go alerter.Run(appCtx)
		}
	}
	limiter := ratelimit.New(redisClient)
	router := httpapi.New(cfg, svc, authManager, limiter, log)
	httpapi.StartBookingJobs(context.Background(), cfg, svc, log)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("BOL API listening", "port", cfg.Port, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	stopApp()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	log.Info("BOL API stopped")
}
