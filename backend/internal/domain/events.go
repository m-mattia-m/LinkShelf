package domain

import "time"

// Event types published through EventPublisher.
const (
	// EventDomainChanged: a domain was added to or removed from an account, also when the account was deleted.
	EventDomainChanged = "domain.changed"
)

// EventPublisher sends best-effort notifications to external services. A receiver
// must never depend on them, the API is the truth.
type EventPublisher interface {
	Publish(eventType string, data any)
}

// domainChangedData is the payload of EventDomainChanged: ids and domains only.
type domainChangedData struct {
	DomainId       string `json:"domain_id"`
	OwnerId        string `json:"owner_id"`
	Domain         string `json:"domain"`
	PreviousDomain string `json:"previous_domain"`
}

func (s *Service) publish(eventType string, data any) {
	if s != nil && s.Events != nil {
		s.Events.Publish(eventType, data)
	}
}

func (s *Service) publishDomainChanged(domainId, ownerId, domain, previous string) {
	if domain == previous {
		return
	}
	s.publish(EventDomainChanged, domainChangedData{DomainId: domainId, OwnerId: ownerId, Domain: domain, PreviousDomain: previous})
}

func unixToRfc3339(seconds int64) string {
	return time.Unix(seconds, 0).UTC().Format(time.RFC3339)
}
