package controller

import (
	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/infrastructure/api/mapper"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/mailer"
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

func UpdateSetting(svc *domain.Service) func(c context.Context, input *model.SettingRequest) (*model.SettingPageResponse, error) {
	return func(c context.Context, input *model.SettingRequest) (*model.SettingPageResponse, error) {
		err := svc.SettingService.Update(input.Body)
		if err != nil {
			return nil, huma.Error400BadRequest("failed to update setting", err)
		}

		settings, err := svc.SettingService.List()
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get setting", err)
		}

		return mapper.MapSettingToSettingPageResponse(input.Body.LanguageCode, settings, settingPageFlags(svc)), nil
	}
}

// UpdateSettingsBatch saves valid items and reports the rest as failures.
func UpdateSettingsBatch(svc *domain.Service) func(c context.Context, input *model.SettingBatchRequest) (*model.SettingBatchResponse, error) {
	return func(c context.Context, input *model.SettingBatchRequest) (*model.SettingBatchResponse, error) {
		if len(input.Body.Settings) == 0 {
			return nil, huma.Error400BadRequest("settings must not be empty")
		}

		failures := svc.SettingService.UpdateMany(input.Body.Settings)

		settings, err := svc.SettingService.List()
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get settings", err)
		}

		// The frontend saves one language at a time.
		languageCode := input.Body.Settings[0].LanguageCode

		page := mapper.MapSettingToSettingPageResponse(languageCode, settings, settingPageFlags(svc))

		return &model.SettingBatchResponse{
			Body: model.SettingBatchResponseBody{
				Settings: page.Body,
				Failures: failures,
			},
		}, nil
	}
}

func GetPageSettings(svc *domain.Service) func(c context.Context, input *model.SettingRequestFiler) (*model.SettingPageResponse, error) {
	return func(c context.Context, input *model.SettingRequestFiler) (*model.SettingPageResponse, error) {
		settings, err := svc.SettingService.List()
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get settings", err)
		}

		return mapper.MapSettingToSettingPageResponse(input.LanguageCode, settings, settingPageFlags(svc)), nil
	}
}

// GetEmailDeliveryInfo returns the SMTP host and from address. Admin-only.
func GetEmailDeliveryInfo(svc *domain.Service) func(c context.Context, input *struct{}) (*model.EmailDeliveryInfoResponse, error) {
	return func(c context.Context, input *struct{}) (*model.EmailDeliveryInfoResponse, error) {
		return &model.EmailDeliveryInfoResponse{
			Body: model.EmailDeliveryInfo{
				Enabled: config.Bool("authentication.emailVerification.enabled"),
				Host:    config.String("smtp.host"),
				From:    mailer.FormatFromHeader(config.String("smtp.from"), config.String("smtp.fromName")),
			},
		}, nil
	}
}

// GetConfiguration returns the applied configuration without its secrets. Admin-only.
func GetConfiguration(svc *domain.Service) func(c context.Context, input *struct{}) (*model.ConfigurationResponse, error) {
	return func(c context.Context, input *struct{}) (*model.ConfigurationResponse, error) {
		yaml, err := config.RedactedYAML()
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to read the configuration", err)
		}
		return &model.ConfigurationResponse{
			CacheControl: "no-store",
			Body:         model.ConfigurationBody{Yaml: yaml},
		}, nil
	}
}

// settingPageFlags returns the config-derived values of the settings page.
func settingPageFlags(svc *domain.Service) mapper.SettingPageFlags {
	// LoadConfig already validated the links.
	links, _ := config.SidebarLinks()
	sidebarLinks := make([]model.SidebarLink, 0, len(links))
	for _, l := range links {
		sidebarLinks = append(sidebarLinks, model.SidebarLink{Name: l.Name, Url: l.Url, Icon: l.Icon})
	}
	return mapper.SettingPageFlags{
		OidcEnabled: svc.AuthService.IsOidcEnabled(),
		// Sign-up and reset depend on local auth.
		RegistrationEnabled:      config.Bool("authentication.registrationEnabled") && config.LocalAuthEnabled(),
		EmailVerificationEnabled: config.Bool("authentication.emailVerification.enabled"),
		UserBasedPaths:           config.Bool("app.userBasedPaths"),
		DnsCname:                 strings.TrimSpace(config.String("customDomains.dns.cname")),
		DnsIpv4:                  strings.TrimSpace(config.String("customDomains.dns.ipv4")),
		DnsIpv6:                  strings.TrimSpace(config.String("customDomains.dns.ipv6")),
		AnalyticsDashboard:       domain.AnalyticsDashboardSource(),
		PasswordResetEnabled:     config.Bool("authentication.passwordReset.enabled") && config.LocalAuthEnabled(),
		LocalAuthEnabled:         config.LocalAuthEnabled(),
		UpgradeUrl:               strings.TrimSpace(config.String("limits.upgradeUrl")),
		SidebarLinks:             sidebarLinks,
	}
}
