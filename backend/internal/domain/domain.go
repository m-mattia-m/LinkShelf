package domain

import (
	"backend/internal/infrastructure/analytics"
	"backend/internal/infrastructure/mailer"
	"backend/internal/infrastructure/oidcclient"
	"backend/internal/infrastructure/repository"
	"backend/internal/infrastructure/storage"
)

type Service struct {
	UserService              UserService
	ShelfService             ShelfService
	CustomDomainService      CustomDomainService
	SectionService           SectionService
	LinkService              LinkService
	ThemeService             ThemeService
	SettingService           SettingService
	StatisticService         StatisticService
	AnalyticsService         AnalyticsService
	AuthService              AuthService
	EmailVerificationService EmailVerificationService
	ImageService             ImageService
	// Storage keeps uploaded images, nil disables uploads.
	Storage storage.Storage
	// Events is optional, nil publishes nothing.
	Events EventPublisher
	// Plausible and GeoIP are optional.
	Plausible *analytics.Plausible
	GeoIP     *analytics.GeoIP
}

// NewService wires up every domain service. oidc and m are nil when disabled.
func NewService(repository *repository.Repository, oidc *oidcclient.Client, m mailer.Mailer) *Service {
	service := Service{}
	service.UserService = NewUserService(repository, &service)
	service.ShelfService = NewShelfService(repository, &service)
	service.CustomDomainService = NewCustomDomainService(repository, &service)
	service.SectionService = NewSectionService(repository, &service)
	service.LinkService = NewLinkService(repository, &service)
	service.ThemeService = NewThemeService(repository, &service)
	service.SettingService = NewSettingService(repository, &service)
	service.StatisticService = NewStatisticService(repository, &service)
	service.AnalyticsService = NewAnalyticsService(repository, &service)
	service.AuthService = NewAuthService(repository, &service, oidc)
	service.EmailVerificationService = NewEmailVerificationService(repository, &service, m)

	service.ImageService = NewImageService(repository, &service)

	return &service
}
