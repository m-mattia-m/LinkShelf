//go:generate mockgen -source=custom_domain.go -destination=mocks/custom_domain_service.go -package=mocks

package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CustomDomainService manages the domains of accounts.
type CustomDomainService interface {
	// List returns every domain for an admin, or only the caller's own otherwise.
	List(callerUserId string, isAdmin bool) ([]model.Domain, error)
	Create(callerUserId, name string) (*model.Domain, error)
	// Delete removes a domain no shelf is served on. Only its owner or an admin may.
	Delete(id, callerUserId string, isAdmin bool) error
	// IsServed reports whether this instance answers on the domain (frontend routing and CORS).
	IsServed(name string) (bool, error)
	// ListService is one page of the domains, for the service API. An empty next
	// cursor means the last page.
	ListService(cursor string, limit int) (items []model.ServiceDomain, next string, err error)
	// SetStatus stores what an external controller reports about a domain.
	SetStatus(name, domainId string, status model.DomainStatus) (*model.ServiceDomain, error)
}

type customDomainServiceImpl struct {
	Repository *repository.Repository
	Domain     *Service
}

func NewCustomDomainService(repository *repository.Repository, domain *Service) CustomDomainService {
	return &customDomainServiceImpl{Repository: repository, Domain: domain}
}

func (s *customDomainServiceImpl) List(callerUserId string, isAdmin bool) ([]model.Domain, error) {
	if isAdmin {
		return s.Repository.CustomDomainRepository.List()
	}
	return s.Repository.CustomDomainRepository.ListByUserId(callerUserId)
}

func (s *customDomainServiceImpl) Create(callerUserId, name string) (*model.Domain, error) {
	name, err := checkShelfDomain(name)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, fmt.Errorf("%w: a domain name is required", ErrInvalidInput)
	}

	owned, err := s.Repository.CustomDomainRepository.UserHasName(callerUserId, name)
	if err != nil {
		return nil, err
	}
	if owned {
		return nil, fmt.Errorf("%w: you already added the domain %q", ErrConflict, name)
	}

	// With requireReady a saved domain is a claim, not yet a right to serve: the
	// uniqueness applies when a controller marks it ready (SetStatus).
	if !config.CustomDomainsRequireReady() {
		taken, err := s.Repository.CustomDomainRepository.NameInUse(name, "")
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, fmt.Errorf("%w: the domain %q is already in use", ErrConflict, name)
		}
	}

	d := &model.Domain{Name: name, UserId: callerUserId}
	if _, err := s.Repository.CustomDomainRepository.Create(d); err != nil {
		return nil, err
	}
	s.Domain.publishDomainChanged(d.Id, d.UserId, d.Name, "")
	return d, nil
}

func (s *customDomainServiceImpl) Delete(id, callerUserId string, isAdmin bool) error {
	d, err := s.Repository.CustomDomainRepository.Get(id)
	if err != nil {
		return err
	}
	if d == nil {
		return ErrNotFound
	}
	if !isAdmin && d.UserId != callerUserId {
		return ErrForbidden
	}

	shelves, err := s.Repository.CustomDomainRepository.ShelfCount(id)
	if err != nil {
		return err
	}
	if shelves > 0 {
		return fmt.Errorf("%w: %d shelves are still served on %q, move or delete them first", ErrConflict, shelves, d.Name)
	}

	if err := s.Repository.CustomDomainRepository.Delete(id); err != nil {
		return err
	}
	s.Domain.publishDomainChanged(d.Id, d.UserId, "", d.Name)
	return nil
}

func (s *customDomainServiceImpl) IsServed(name string) (bool, error) {
	name = NormalizeDomain(name)
	if ValidateDomain(name) != nil {
		return false, nil
	}
	// The instance's own hosts never belong to an account.
	if _, reserved := reservedShelfDomains()[name]; reserved {
		return false, nil
	}
	if config.CustomDomainsRequireReady() {
		return s.Repository.CustomDomainRepository.ReadyNameInUse(name, "")
	}
	return s.Repository.CustomDomainRepository.NameInUse(name, "")
}

// ListService reads one page after cursor, a domain id.
func (s *customDomainServiceImpl) ListService(cursor string, limit int) ([]model.ServiceDomain, string, error) {
	domains, err := s.Repository.CustomDomainRepository.ListPage(cursor, limit+1)
	if err != nil {
		return nil, "", err
	}

	next := ""
	if len(domains) > limit {
		domains = domains[:limit]
		next = domains[limit-1].Id
	}

	items := make([]model.ServiceDomain, 0, len(domains))
	for _, d := range domains {
		items = append(items, toServiceDomain(d))
	}
	return items, next, nil
}

// maxDomainRecordsBytes is what fits into custom_domain.records.
const maxDomainRecordsBytes = 4096

// SetStatus answers ErrConflict when domainId is not the domain name (anymore), or
// when another account's domain of that name is already ready.
func (s *customDomainServiceImpl) SetStatus(name, domainId string, status model.DomainStatus) (*model.ServiceDomain, error) {
	switch status.State {
	case model.DomainStatePending, model.DomainStateReady, model.DomainStateError:
	default:
		return nil, fmt.Errorf("%w: state must be pending, ready or error", ErrInvalidInput)
	}
	if status.Records == nil {
		status.Records = []model.DomainRecord{}
	}
	encoded, err := json.Marshal(status.Records)
	if err != nil {
		return nil, err
	}
	if len(encoded) > maxDomainRecordsBytes {
		return nil, fmt.Errorf("%w: the records are larger than %d bytes", ErrInvalidInput, maxDomainRecordsBytes)
	}

	name = NormalizeDomain(name)
	gone := fmt.Errorf("%w: the domain %q does not exist with this id anymore", ErrConflict, name)
	d, err := s.Repository.CustomDomainRepository.Get(domainId)
	if err != nil {
		return nil, err
	}
	if d == nil || name == "" || d.Name != name {
		return nil, gone
	}

	if status.State == model.DomainStateReady {
		taken, err := s.Repository.CustomDomainRepository.ReadyNameInUse(name, domainId)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, fmt.Errorf("%w: another account is already ready on the domain %q", ErrConflict, name)
		}
	}

	now := time.Now().Unix()
	updated, err := s.Repository.CustomDomainRepository.SetStatus(domainId, name, status, now)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, gone
	}

	d.Status, d.UpdatedAt = &status, now
	item := toServiceDomain(*d)
	return &item, nil
}

func toServiceDomain(d model.Domain) model.ServiceDomain {
	item := model.ServiceDomain{
		Domain:    d.Name,
		DomainId:  d.Id,
		OwnerId:   d.UserId,
		CreatedAt: unixToRfc3339(createdAt(d.Id)),
		UpdatedAt: unixToRfc3339(max(d.UpdatedAt, createdAt(d.Id))),
		Status:    model.ServiceDomainStatus{Records: []model.DomainRecord{}, ObservedDomain: d.Name},
	}
	if d.Status != nil {
		item.Status.State = d.Status.State
		item.Status.Reason = d.Status.Reason
		item.Status.Message = d.Status.Message
		if d.Status.Records != nil {
			item.Status.Records = d.Status.Records
		}
	}
	return item
}

// createdAt reads the creation time out of a UUIDv7 id, 0 for any other id.
func createdAt(id string) int64 {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.Version() != 7 {
		return 0
	}
	seconds, _ := parsed.Time().UnixTime()
	return seconds
}
