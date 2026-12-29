//go:generate mockgen -source=shelf.go -destination=mocks/shelf_service.go -package=mocks

package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"fmt"
	"strings"
)

type ShelfService interface {
	Get(id, callerUserId string, isAdmin bool) (*model.Shelf, error)
	GetByPath(path string) (*model.Shelf, error)
	// GetByDomain returns the shelf under path on a domain ("" for its root), or nil.
	GetByDomain(domain, path string) (*model.Shelf, error)
	GetByUsernameAndPath(username, path string) (*model.Shelf, error)
	List(callerUserId string, isAdmin bool) ([]model.Shelf, error)
	Create(callerUserId string, u *model.Shelf) (string, error)
	Update(shelfId, callerUserId string, isAdmin bool, shelfRequest *model.Shelf) (*model.Shelf, error)
	Delete(u *model.Shelf) error
}

type shelfServiceImpl struct {
	Repository *repository.Repository
	Domain     *Service
}

func NewShelfService(repository *repository.Repository, domain *Service) ShelfService {
	return &shelfServiceImpl{
		Repository: repository,
		Domain:     domain,
	}
}

// annotateThemeMissing flags shelves whose selected theme no longer exists.
func (s *shelfServiceImpl) annotateThemeMissing(shelf *model.Shelf) error {
	_, missing, err := s.Domain.ThemeService.Resolve(shelf.ThemeId)
	if err != nil {
		return err
	}
	shelf.ThemeMissing = missing
	return nil
}

// annotatePublicTheme resolves the shelf's theme into CSS properties, or nil.
func (s *shelfServiceImpl) annotatePublicTheme(shelf *model.Shelf) error {
	config, _, err := s.Domain.ThemeService.Resolve(shelf.ThemeId)
	if err != nil {
		return err
	}
	shelf.Theme = config
	return nil
}

// Get returns a shelf, enforcing that only its owner or an admin may see it.
func (s *shelfServiceImpl) Get(id, callerUserId string, isAdmin bool) (*model.Shelf, error) {
	shelf, err := s.Repository.ShelfRepository.Get(id)
	if err != nil || shelf == nil {
		return shelf, err
	}
	if !isAdmin && shelf.UserId != callerUserId {
		return nil, ErrForbidden
	}
	if err := s.annotateThemeMissing(shelf); err != nil {
		return nil, err
	}
	return shelf, nil
}

// GetByPath is the public lookup by path. It only answers while app.userBasedPaths is off.
func (s *shelfServiceImpl) GetByPath(path string) (*model.Shelf, error) {
	if config.Bool("app.userBasedPaths") {
		return nil, nil
	}

	shelf, err := s.Repository.ShelfRepository.GetByPath(path)
	if err != nil || shelf == nil {
		return shelf, err
	}
	if err := s.annotatePublicTheme(shelf); err != nil {
		return nil, err
	}
	return shelf, nil
}

// GetByDomain is the public lookup on a domain. It does not depend on app.userBasedPaths,
// since the domain already says whose shelves are meant.
func (s *shelfServiceImpl) GetByDomain(domain, path string) (*model.Shelf, error) {
	domain = NormalizeDomain(domain)
	if ValidateDomain(domain) != nil {
		return nil, nil
	}
	// The instance's own hosts never resolve to a shelf.
	if _, reserved := reservedShelfDomains()[domain]; reserved {
		return nil, nil
	}

	shelf, err := s.Repository.ShelfRepository.GetByDomain(domain, path, config.CustomDomainsRequireReady())
	if err != nil || shelf == nil {
		return shelf, err
	}
	if err := s.annotatePublicTheme(shelf); err != nil {
		return nil, err
	}
	return shelf, nil
}

// GetByUsernameAndPath is the public lookup while app.userBasedPaths is on.
func (s *shelfServiceImpl) GetByUsernameAndPath(username, path string) (*model.Shelf, error) {
	if !config.Bool("app.userBasedPaths") {
		return nil, nil
	}

	shelf, err := s.Repository.ShelfRepository.GetByUsernameAndPath(strings.ToLower(username), path)
	if err != nil || shelf == nil {
		return shelf, err
	}
	if err := s.annotatePublicTheme(shelf); err != nil {
		return nil, err
	}
	return shelf, nil
}

// validatePath checks that a path is unique and, without user-based paths, not reserved.
func (s *shelfServiceImpl) validatePath(path, ownerId, exceptShelfId string) error {
	if path == "" {
		return nil
	}

	if config.Bool("app.userBasedPaths") {
		taken, err := s.Repository.ShelfRepository.PathInUseByUser(ownerId, path, exceptShelfId)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("%w: you already have a shelf with the path %q", ErrConflict, path)
		}
		return nil
	}

	if isRouteReserved(path) {
		return fmt.Errorf("%w: the path %q is reserved and can't be used for a shelf", ErrInvalidInput, path)
	}
	taken, err := s.Repository.ShelfRepository.PathInUse(path, exceptShelfId)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%w: the path %q is already in use", ErrConflict, path)
	}
	return nil
}

// validateDomainLocation checks that the domain is the owner's and the place on it is free.
func (s *shelfServiceImpl) validateDomainLocation(domainId, path, ownerId, exceptShelfId string) error {
	d, err := s.Repository.CustomDomainRepository.Get(domainId)
	if err != nil {
		return err
	}
	if d == nil || d.UserId != ownerId {
		return fmt.Errorf("%w: the domain does not belong to this account", ErrInvalidInput)
	}

	// The frontend's own pages are served on every domain.
	if path != "" && isRouteReserved(path) {
		return fmt.Errorf("%w: the path %q is reserved and can't be used for a shelf", ErrInvalidInput, path)
	}

	taken, err := s.Repository.ShelfRepository.PathInUseOnDomain(domainId, path, exceptShelfId)
	if err != nil {
		return err
	}
	if !taken {
		return nil
	}
	if path == "" {
		return fmt.Errorf("%w: another shelf is already on the root of %q, choose a path", ErrConflict, d.Name)
	}
	return fmt.Errorf("%w: the path %q is already in use on %q", ErrConflict, path, d.Name)
}

// validateLocation requires a path, one of the owner's domains or both; unchanged
// values aren't re-checked.
func (s *shelfServiceImpl) validateLocation(request, existing *model.Shelf, ownerId string) error {
	exceptShelfId := ""
	if existing != nil {
		exceptShelfId = existing.Id
		if request.Path == existing.Path && request.DomainId == existing.DomainId {
			return nil
		}
	}

	if request.DomainId != "" {
		return s.validateDomainLocation(request.DomainId, request.Path, ownerId, exceptShelfId)
	}
	if request.Path == "" {
		return fmt.Errorf("%w: a shelf needs a path or a domain", ErrInvalidInput)
	}
	return s.validatePath(request.Path, ownerId, exceptShelfId)
}

// List returns every shelf for an admin, or only the caller's own shelves otherwise.
func (s *shelfServiceImpl) List(callerUserId string, isAdmin bool) ([]model.Shelf, error) {
	if isAdmin {
		return s.Repository.ShelfRepository.List()
	}
	return s.Repository.ShelfRepository.ListByUserId(callerUserId)
}

// Create assigns the caller as owner, returning 404 if the caller no longer exists.
func (s *shelfServiceImpl) Create(callerUserId string, shelfRequest *model.Shelf) (string, error) {
	user, err := s.Repository.UserRepository.Get(callerUserId)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrNotFound
	}

	if user.MaxShelves != nil {
		count, err := s.Repository.ShelfRepository.CountByUserId(callerUserId)
		if err != nil {
			return "", err
		}
		if count >= *user.MaxShelves {
			return "", shelfLimitError(*user.MaxShelves)
		}
	}

	if err := s.Domain.ThemeService.ValidateAssignable(shelfRequest.ThemeId, callerUserId); err != nil {
		return "", err
	}

	// Should not happen: every user has a username.
	if config.Bool("app.userBasedPaths") && shelfRequest.Path != "" && shelfRequest.DomainId == "" && user.Username == "" {
		return "", fmt.Errorf("%w: set a username before creating a shelf with a path", ErrInvalidInput)
	}
	if err := s.validateLocation(shelfRequest, nil, callerUserId); err != nil {
		return "", err
	}

	social, err := normalizeSocialLinks(shelfRequest.SocialLinks)
	if err != nil {
		return "", err
	}
	shelfRequest.SocialLinks = social

	shelfRequest.UserId = callerUserId
	// Stamped here, never taken from the client, and left alone by Update.
	shelfRequest.CreatedWithUserBasedPaths = config.Bool("app.userBasedPaths")
	id, err := s.Repository.ShelfRepository.Create(shelfRequest)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *shelfServiceImpl) Update(shelfId, callerUserId string, isAdmin bool, shelfRequest *model.Shelf) (*model.Shelf, error) {
	user, err := s.Repository.UserRepository.Get(callerUserId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}

	existing, err := s.Repository.ShelfRepository.Get(shelfId)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}
	if !isAdmin && existing.UserId != callerUserId {
		return nil, ErrForbidden
	}

	if err := s.Domain.ThemeService.ValidateAssignable(shelfRequest.ThemeId, existing.UserId); err != nil {
		return nil, err
	}

	if err := s.validateLocation(shelfRequest, existing, existing.UserId); err != nil {
		return nil, err
	}

	social, err := normalizeSocialLinks(shelfRequest.SocialLinks)
	if err != nil {
		return nil, err
	}
	shelfRequest.SocialLinks = social

	shelfRequest.Id = shelfId
	err = s.Repository.ShelfRepository.Update(shelfRequest)
	if err != nil {
		return nil, err
	}

	shelf, err := s.Repository.ShelfRepository.Get(shelfId)
	if err != nil {
		return nil, err
	}
	if err := s.annotateThemeMissing(shelf); err != nil {
		return nil, err
	}
	return shelf, nil
}

// Delete expects the caller to have checked ownership via Get.
func (s *shelfServiceImpl) Delete(shelfRequest *model.Shelf) error {
	if err := s.Repository.ShelfRepository.Delete(shelfRequest); err != nil {
		return err
	}
	s.Domain.deleteFiles(shelfRequest.FaviconFile, shelfRequest.LogoFile)
	return nil
}

func shelfLimitError(limit int) error {
	if u := strings.TrimSpace(config.String("limits.upgradeUrl")); u != "" {
		return fmt.Errorf("%w: your account is limited to %d shelves, upgrade at %s", ErrShelfLimitReached, limit, u)
	}
	return fmt.Errorf("%w: your account is limited to %d shelves", ErrShelfLimitReached, limit)
}
