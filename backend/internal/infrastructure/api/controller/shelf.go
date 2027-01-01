package controller

import (
	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/infrastructure/api/mapper"
	"backend/internal/infrastructure/api/model"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
)

func CreateShelf(svc *domain.Service) func(c context.Context, input *model.ShelfRequestBody) (*model.ShelfResponse, error) {
	return func(c context.Context, input *model.ShelfRequestBody) (*model.ShelfResponse, error) {
		shelfId, err := svc.ShelfService.Create(UserIdFromContext(c), mapper.MapShelfBaseToShelfPointer(input.Body))
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, huma.Error404NotFound("user not found", err)
			}
			if errors.Is(err, domain.ErrShelfLimitReached) {
				return nil, huma.Error403Forbidden(err.Error())
			}
			if errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrConflict) {
				return nil, mapper.MapOwnershipError("failed to create shelf", err)
			}
			return nil, mapper.MapWriteError("failed to create shelf", err)
		}

		shelf, err := svc.ShelfService.Get(shelfId, UserIdFromContext(c), IsAdminFromContext(c))
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to get shelf", err)
		}

		return mapper.MapShelfToShelfResponse(*shelf), nil
	}
}

func ListShelf(svc *domain.Service) func(c context.Context, input *struct{}) (*model.ShelfListResponse, error) {
	return func(c context.Context, input *struct{}) (*model.ShelfListResponse, error) {
		shelves, err := svc.ShelfService.List(UserIdFromContext(c), IsAdminFromContext(c))
		if err != nil {
			return nil, huma.Error400BadRequest("failed to list shelves", err)
		}

		return mapper.MapShelfToShelfListResponse(shelves), nil
	}
}

func GetShelfById(svc *domain.Service) func(c context.Context, input *model.ShelfRequestFilter) (*model.ShelfResponse, error) {
	return func(c context.Context, input *model.ShelfRequestFilter) (*model.ShelfResponse, error) {
		shelf, err := svc.ShelfService.Get(input.ShelfId, UserIdFromContext(c), IsAdminFromContext(c))
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to get shelf", err)
		}
		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		return mapper.MapShelfToShelfResponse(*shelf), nil
	}
}

func GetPublicShelfByPath(svc *domain.Service) func(c context.Context, input *model.ShelfPathFilter) (*model.PublicShelfResponse, error) {
	return func(c context.Context, input *model.ShelfPathFilter) (*model.PublicShelfResponse, error) {
		shelf, err := svc.ShelfService.GetByPath(input.Path)
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get shelf", err)
		}

		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		return publicShelf(*shelf), nil
	}
}

// GetPublicShelfByDomainAndPath is the public lookup of a shelf under a path of a domain.
func GetPublicShelfByDomainAndPath(svc *domain.Service) func(c context.Context, input *model.ShelfDomainPathFilter) (*model.PublicShelfResponse, error) {
	return func(c context.Context, input *model.ShelfDomainPathFilter) (*model.PublicShelfResponse, error) {
		shelf, err := svc.ShelfService.GetByDomain(input.Domain, input.Path)
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get shelf", err)
		}
		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}
		return publicShelf(*shelf), nil
	}
}

// GetPublicShelfByDomain is the public lookup of the shelf on a domain's root.
func GetPublicShelfByDomain(svc *domain.Service) func(c context.Context, input *model.ShelfDomainFilter) (*model.PublicShelfResponse, error) {
	return func(c context.Context, input *model.ShelfDomainFilter) (*model.PublicShelfResponse, error) {
		shelf, err := svc.ShelfService.GetByDomain(input.Domain, "")
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get shelf", err)
		}

		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		return publicShelf(*shelf), nil
	}
}

// GetPublicShelfByUsernameAndPath answers only while app.userBasedPaths is on.
func GetPublicShelfByUsernameAndPath(svc *domain.Service) func(c context.Context, input *model.ShelfUsernamePathFilter) (*model.PublicShelfResponse, error) {
	return func(c context.Context, input *model.ShelfUsernamePathFilter) (*model.PublicShelfResponse, error) {
		shelf, err := svc.ShelfService.GetByUsernameAndPath(input.Username, input.Path)
		if err != nil {
			return nil, huma.Error400BadRequest("failed to get shelf", err)
		}

		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		return publicShelf(*shelf), nil
	}
}

func UpdateShelf(svc *domain.Service) func(c context.Context, input *model.ShelfFilterFilterAndBody) (*model.ShelfResponse, error) {
	return func(c context.Context, input *model.ShelfFilterFilterAndBody) (*model.ShelfResponse, error) {
		shelf, err := svc.ShelfService.Update(input.ShelfId, UserIdFromContext(c), IsAdminFromContext(c), mapper.MapShelfBaseToShelfPointer(input.Body))
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to update shelf", err)
		}
		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		return mapper.MapShelfToShelfResponse(*shelf), nil
	}
}

func DeleteShelf(svc *domain.Service) func(c context.Context, input *model.ShelfRequestFilter) (*struct{}, error) {
	return func(c context.Context, input *model.ShelfRequestFilter) (*struct{}, error) {
		shelf, err := svc.ShelfService.Get(input.ShelfId, UserIdFromContext(c), IsAdminFromContext(c))
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to get shelf", err)
		}
		if shelf == nil {
			return nil, huma.Error404NotFound("shelf not found")
		}

		err = svc.ShelfService.Delete(shelf)
		if err != nil {
			return nil, huma.Error400BadRequest("failed to delete shelf", err)
		}

		return nil, nil
	}
}

// publicShelf also tells the page whether to report visits.
func publicShelf(shelf model.Shelf) *model.PublicShelfResponse {
	response := mapper.MapShelfToPublicShelfResponse(shelf)
	response.Body.AnalyticsEnabled = config.Bool("analytics.enabled")
	return response
}
