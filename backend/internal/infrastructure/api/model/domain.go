package model

// Domain is a domain of an account. Shelves of its owner can be served on it: one
// on its root and any number under a path.
type Domain struct {
	Id     string `json:"id" bson:"id"`
	Name   string `json:"name" bson:"name" example:"profile.example.com"`
	UserId string `json:"userId" bson:"userId"`
	// Status is nil until an external controller reported one.
	Status *DomainStatus `json:"status,omitempty" bson:"status" doc:"What an external controller reported about the domain, if one is set up."`
	// UpdatedAt is the unix time of the creation or the last status write.
	UpdatedAt int64 `json:"-" bson:"-"`
}

type DomainBase struct {
	Name string `json:"name" bson:"name" required:"true" doc:"A fully qualified domain name with an optional port, for example profile.example.com. Stored trimmed and lowercased, without a trailing dot or slash and without :80 or :443."`
}

type DomainRequestBody struct {
	Body DomainBase `json:"body" bson:"body"`
}

type DomainRequestFilter struct {
	DomainId string `path:"domainId"`
}

type DomainResponse struct {
	Body Domain `json:"body" bson:"body"`
}

type DomainListResponse struct {
	Body []Domain `json:"body" bson:"body"`
}

// ServedDomain tells the frontend that the host it is reached on is a domain of an account.
type ServedDomain struct {
	Domain string `json:"domain" bson:"domain"`
}

type ServedDomainResponse struct {
	Body ServedDomain `json:"body" bson:"body"`
}
