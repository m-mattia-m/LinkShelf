package main

import (
	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/infrastructure/analytics"
	"backend/internal/infrastructure/api/controller"
	"backend/internal/infrastructure/mailer"
	"backend/internal/infrastructure/oidcclient"
	"backend/internal/infrastructure/repository"
	"backend/internal/infrastructure/storage"
	"backend/internal/infrastructure/webhook"
	"backend/internal/logger"
	"context"
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
)

func main() {
	err := config.LoadConfig()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	logger.Init(config.String("logging.level"))

	zap.L().Debug("Following configuration is used: ", zap.Any("config", config.Get()))

	repo, err := repository.NewRepository()
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	if err := domain.EnsureBootstrapAdmin(repo); err != nil {
		zap.L().Fatal(err.Error())
	}

	// Order matters: bootstrap admin, then username backfill, then the path check.
	if err := domain.BackfillUsernames(repo); err != nil {
		zap.L().Fatal(err.Error())
	}

	if err := domain.EnsureUniquePaths(repo); err != nil {
		zap.L().Fatal(err.Error())
	}

	if err := domain.SyncInstanceThemes(repo); err != nil {
		zap.L().Fatal(err.Error())
	}

	var oidcClient *oidcclient.Client
	// TODO: bad practice -> do not open the repository directly -> add it behind the domain layer
	if strings.EqualFold(config.String("authentication.type"), "OIDC") {
		oidcClient, err = oidcclient.New(context.Background(), repo.OidcStateRepository)
		if err != nil {
			zap.L().Fatal(err.Error())
		}
	}

	var m mailer.Mailer
	if config.Bool("authentication.emailVerification.enabled") || config.Bool("authentication.passwordReset.enabled") {
		m = mailer.New()
	}

	files, err := storage.New()
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	svc := domain.NewService(repo, oidcClient, m)
	svc.Storage = files
	// Assigned only when there is one: a nil *Dispatcher in the interface would not be nil.
	if dispatcher := webhook.New(config.WebhookEndpoints()); dispatcher != nil {
		defer dispatcher.Close()
		svc.Events = dispatcher
	}

	if config.Bool("analytics.enabled") {
		if config.Bool("analytics.plausible.enabled") {
			svc.Plausible = analytics.NewPlausible(
				config.String("analytics.plausible.host"),
				config.String("analytics.plausible.siteId"),
				config.String("analytics.plausible.apiKey"),
				config.String("app.frontendUrl"),
			)
			defer svc.Plausible.Close()
		}
		if path := strings.TrimSpace(config.String("analytics.geoip.database")); path != "" {
			if svc.GeoIP, err = analytics.OpenGeoIP(path); err != nil {
				zap.L().Fatal("could not open analytics.geoip.database", zap.Error(err))
			}
		}
		if len(config.Strings("server.trustedProxies")) == 0 {
			zap.L().Warn("analytics: server.trustedProxies is empty. Behind a reverse proxy every visitor would look like the same one")
		}
		go domain.RunAnalyticsMaintenance(context.Background(), svc.AnalyticsService)
	}

	router, err := controller.Router(svc)
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	err = router.Run(fmt.Sprintf(":%s", config.String("server.port")))
	if err != nil {
		zap.L().Fatal(err.Error())
	}
}
