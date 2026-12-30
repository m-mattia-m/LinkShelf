//go:generate mockgen -source=custom_domain.go -destination=mocks/custom_domain_repository.go -package=mocks

package repository

import (
	"backend/internal/infrastructure/api/model"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type CustomDomainRepository interface {
	List() ([]model.Domain, error)
	ListByUserId(userId string) ([]model.Domain, error)
	// ListPage returns the domains ordered by id, starting after afterId, at most limit.
	ListPage(afterId string, limit int) ([]model.Domain, error)
	Get(id string) (*model.Domain, error)
	Create(d *model.Domain) (string, error)
	Delete(id string) error
	UserHasName(userId, name string) (bool, error)
	// NameInUse reports whether a domain other than exceptId has this name.
	NameInUse(name, exceptId string) (bool, error)
	// ReadyNameInUse is NameInUse, counting only domains whose state is ready.
	ReadyNameInUse(name, exceptId string) (bool, error)
	// SetStatus stores the status of a domain. It reports false when there is no
	// domain with this id and name.
	SetStatus(id, name string, status model.DomainStatus, now int64) (bool, error)
	// ShelfCount is the number of shelves served on a domain.
	ShelfCount(id string) (int, error)
}

const customDomainSelect = `
		SELECT d.id, d.name, d.user_id, d.state, d.reason, d.message, d.records, d.updated_at
		FROM custom_domain d
`

type customDomainRepository struct {
	Engine *sql.DB
}

func NewCustomDomainRepository(engine *sql.DB) (CustomDomainRepository, error) {
	return &customDomainRepository{Engine: engine}, nil
}

// domainStatus is nil while nothing was reported.
func domainStatus(state, reason, message, records string) *model.DomainStatus {
	if state == "" {
		return nil
	}
	status := &model.DomainStatus{State: state, Reason: reason, Message: message, Records: []model.DomainRecord{}}
	if records != "" {
		// A damaged value only costs the records, never the domain or shelf.
		_ = json.Unmarshal([]byte(records), &status.Records)
	}
	return status
}

func scanDomain(scan func(dest ...any) error) (model.Domain, error) {
	var (
		d                               model.Domain
		state, reason, message, records string
	)
	if err := scan(&d.Id, &d.Name, &d.UserId, &state, &reason, &message, &records, &d.UpdatedAt); err != nil {
		return model.Domain{}, err
	}
	d.Status = domainStatus(state, reason, message, records)
	return d, nil
}

func (r *customDomainRepository) query(statement string, args ...any) ([]model.Domain, error) {
	query, err := buildSqlStatements(statement)
	if err != nil {
		return nil, err
	}
	rows, err := r.Engine.QueryContext(context.TODO(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	domains := make([]model.Domain, 0)
	for rows.Next() {
		d, err := scanDomain(rows.Scan)
		if err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (r *customDomainRepository) List() ([]model.Domain, error) {
	return r.query(customDomainSelect + `ORDER BY d.name`)
}

func (r *customDomainRepository) ListByUserId(userId string) ([]model.Domain, error) {
	return r.query(customDomainSelect+`WHERE d.user_id = ? ORDER BY d.name`, userId)
}

func (r *customDomainRepository) ListPage(afterId string, limit int) ([]model.Domain, error) {
	return r.query(customDomainSelect+`WHERE d.id > ? ORDER BY d.id LIMIT ?`, afterId, limit)
}

func (r *customDomainRepository) Get(id string) (*model.Domain, error) {
	query, err := buildSqlStatements(customDomainSelect + `WHERE d.id = ?`)
	if err != nil {
		return nil, err
	}
	d, err := scanDomain(r.Engine.QueryRowContext(context.TODO(), query, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *customDomainRepository) Create(d *model.Domain) (string, error) {
	query, err := buildSqlStatements(`INSERT INTO custom_domain (id, user_id, name, updated_at) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return "", err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	d.Id = id.String()
	d.UpdatedAt = time.Now().Unix()

	if _, err := r.Engine.ExecContext(context.TODO(), query, d.Id, d.UserId, d.Name, d.UpdatedAt); err != nil {
		return "", err
	}
	return d.Id, nil
}

func (r *customDomainRepository) Delete(id string) error {
	query, err := buildSqlStatements(`DELETE FROM custom_domain WHERE id = ?`)
	if err != nil {
		return err
	}
	_, err = r.Engine.ExecContext(context.TODO(), query, id)
	return err
}

func (r *customDomainRepository) count(statement string, args ...any) (int, error) {
	query, err := buildSqlStatements(statement)
	if err != nil {
		return 0, err
	}
	var count int
	err = r.Engine.QueryRowContext(context.TODO(), query, args...).Scan(&count)
	return count, err
}

func (r *customDomainRepository) UserHasName(userId, name string) (bool, error) {
	count, err := r.count(`SELECT COUNT(*) FROM custom_domain WHERE user_id = ? AND name = ?`, userId, name)
	return count > 0, err
}

func (r *customDomainRepository) NameInUse(name, exceptId string) (bool, error) {
	count, err := r.count(`SELECT COUNT(*) FROM custom_domain WHERE name = ? AND id <> ?`, name, exceptId)
	return count > 0, err
}

func (r *customDomainRepository) ReadyNameInUse(name, exceptId string) (bool, error) {
	count, err := r.count(`SELECT COUNT(*) FROM custom_domain WHERE name = ? AND state = 'ready' AND id <> ?`, name, exceptId)
	return count > 0, err
}

func (r *customDomainRepository) ShelfCount(id string) (int, error) {
	return r.count(`SELECT COUNT(*) FROM shelf WHERE domain_id = ?`, id)
}

func (r *customDomainRepository) SetStatus(id, name string, status model.DomainStatus, now int64) (bool, error) {
	query, err := buildSqlStatements(`
		UPDATE custom_domain
		SET state = ?, reason = ?, message = ?, records = ?, updated_at = ?
		WHERE id = ? AND name = ?
	`)
	if err != nil {
		return false, err
	}
	records, err := json.Marshal(status.Records)
	if err != nil {
		return false, err
	}
	result, err := r.Engine.ExecContext(context.TODO(), query,
		status.State, status.Reason, status.Message, string(records), now, id, name)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
