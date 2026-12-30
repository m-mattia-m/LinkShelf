package controller

import (
	"backend/internal/domain"
	"backend/internal/infrastructure/api/mapper"
	"backend/internal/infrastructure/api/model"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
)

func ListDomains(svc *domain.Service) func(c context.Context, input *struct{}) (*model.DomainListResponse, error) {
	return func(c context.Context, input *struct{}) (*model.DomainListResponse, error) {
		domains, err := svc.CustomDomainService.List(UserIdFromContext(c), IsAdminFromContext(c))
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to list domains", err)
		}
		return &model.DomainListResponse{Body: domains}, nil
	}
}

func CreateDomain(svc *domain.Service) func(c context.Context, input *model.DomainRequestBody) (*model.DomainResponse, error) {
	return func(c context.Context, input *model.DomainRequestBody) (*model.DomainResponse, error) {
		created, err := svc.CustomDomainService.Create(UserIdFromContext(c), input.Body.Name)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrConflict) {
				return nil, mapper.MapOwnershipError("failed to add the domain", err)
			}
			return nil, mapper.MapWriteError("failed to add the domain", err)
		}
		return &model.DomainResponse{Body: *created}, nil
	}
}

func DeleteDomain(svc *domain.Service) func(c context.Context, input *model.DomainRequestFilter) (*struct{}, error) {
	return func(c context.Context, input *model.DomainRequestFilter) (*struct{}, error) {
		if err := svc.CustomDomainService.Delete(input.DomainId, UserIdFromContext(c), IsAdminFromContext(c)); err != nil {
			return nil, mapper.MapOwnershipError("failed to delete the domain", err)
		}
		return nil, nil
	}
}

// GetServedDomain tells the frontend whether a host is a domain of an account.
func GetServedDomain(svc *domain.Service) func(c context.Context, input *model.ShelfDomainFilter) (*model.ServedDomainResponse, error) {
	return func(c context.Context, input *model.ShelfDomainFilter) (*model.ServedDomainResponse, error) {
		served, err := svc.CustomDomainService.IsServed(input.Domain)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to look up the domain", err)
		}
		if !served {
			return nil, huma.Error404NotFound("domain not found")
		}
		return &model.ServedDomainResponse{Body: model.ServedDomain{Domain: domain.NormalizeDomain(input.Domain)}}, nil
	}
}
