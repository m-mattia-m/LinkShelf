package domain

import (
	"backend/internal/infrastructure/mailer"
	mailerMocks "backend/internal/infrastructure/mailer/mocks"
	"backend/internal/infrastructure/repository"
	"backend/internal/infrastructure/repository/mocks"
	"testing"

	"go.uber.org/mock/gomock"
)

type MockService struct {
	Ctrl    *gomock.Controller
	Service *Service

	UserRepository             *mocks.MockUserRepository
	ShelfRepository            *mocks.MockShelfRepository
	CustomDomainRepository     *mocks.MockCustomDomainRepository
	SectionRepository          *mocks.MockSectionRepository
	LinkRepository             *mocks.MockLinkRepository
	ThemeRepository            *mocks.MockThemeRepository
	SettingRepository          *mocks.MockSettingRepository
	StatisticRepository        *mocks.MockStatisticRepository
	RefreshTokenRepository     *mocks.MockRefreshTokenRepository
	EmailActionTokenRepository *mocks.MockEmailActionTokenRepository
	Mailer                     *mailerMocks.MockMailer
}

func NewMockService(t *testing.T) *MockService {
	t.Helper()

	ctrl := gomock.NewController(t)

	userRepository := mocks.NewMockUserRepository(ctrl)
	shelfRepository := mocks.NewMockShelfRepository(ctrl)
	customDomainRepository := mocks.NewMockCustomDomainRepository(ctrl)
	sectionRepository := mocks.NewMockSectionRepository(ctrl)
	linkRepository := mocks.NewMockLinkRepository(ctrl)
	themeRepository := mocks.NewMockThemeRepository(ctrl)
	settingRepository := mocks.NewMockSettingRepository(ctrl)
	statisticRepository := mocks.NewMockStatisticRepository(ctrl)
	refreshTokenRepository := mocks.NewMockRefreshTokenRepository(ctrl)
	emailActionTokenRepository := mocks.NewMockEmailActionTokenRepository(ctrl)
	mailerMock := mailerMocks.NewMockMailer(ctrl)

	repo := &repository.Repository{
		UserRepository:             userRepository,
		ShelfRepository:            shelfRepository,
		CustomDomainRepository:     customDomainRepository,
		SectionRepository:          sectionRepository,
		LinkRepository:             linkRepository,
		ThemeRepository:            themeRepository,
		SettingRepository:          settingRepository,
		StatisticRepository:        statisticRepository,
		RefreshTokenRepository:     refreshTokenRepository,
		EmailActionTokenRepository: emailActionTokenRepository,
	}

	var m mailer.Mailer = mailerMock

	service := NewService(repo, nil, m)

	return &MockService{
		Ctrl:                       ctrl,
		Service:                    service,
		UserRepository:             userRepository,
		ShelfRepository:            shelfRepository,
		CustomDomainRepository:     customDomainRepository,
		SectionRepository:          sectionRepository,
		LinkRepository:             linkRepository,
		ThemeRepository:            themeRepository,
		SettingRepository:          settingRepository,
		StatisticRepository:        statisticRepository,
		RefreshTokenRepository:     refreshTokenRepository,
		EmailActionTokenRepository: emailActionTokenRepository,
		Mailer:                     mailerMock,
	}
}
