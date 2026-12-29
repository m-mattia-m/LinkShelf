//go:generate mockgen -source=link.go -destination=mocks/link_repository.go -package=mocks

package repository

import (
	"backend/internal/infrastructure/api/model"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type LinkRepository interface {
	ListByShelfId(id string) ([]model.Link, error)
	Get(id string) (*model.Link, error)
	Create(l *model.Link) (string, error)
	Update(l *model.Link) error
	Delete(l *model.Link) error
	// UpdateOrder sets the order of a single link.
	UpdateOrder(id string, order int) error
}

type linkRepository struct {
	Engine *sql.DB
	Table  string
}

func NewLinkRepository(engine *sql.DB, table string) (LinkRepository, error) {
	return &linkRepository{
		Engine: engine,
		Table:  table,
	}, nil
}

func scanLink(scan func(dest ...any) error) (model.Link, error) {
	var (
		link   model.Link
		spacer string
	)
	err := scan(
		&link.Id,
		&link.Title,
		&link.Link,
		&link.Icon,
		&link.Color,
		&link.SectionId,
		&link.Order,
		&link.Type,
		&link.Content,
		&spacer,
	)
	if err != nil {
		return model.Link{}, err
	}
	// The column is CHAR(7), which Postgres pads: an unset color would read as seven spaces.
	link.Color = strings.TrimSpace(link.Color)
	if spacer != "" {
		// A damaged value only costs the spacer's look, never the list.
		_ = json.Unmarshal([]byte(spacer), &link.Spacer)
	}
	return link, nil
}

// linkType is the type to store, a plain link unless one is set.
func linkType(l *model.Link) string {
	if l.Type == "" {
		return model.LinkTypeLink
	}
	return l.Type
}

// encodeSpacer returns "" for an item without spacer settings.
func encodeSpacer(spacer *model.Spacer) (string, error) {
	if spacer == nil {
		return "", nil
	}
	encoded, err := json.Marshal(spacer)
	return string(encoded), err
}

func (r *linkRepository) ListByShelfId(id string) ([]model.Link, error) {
	query, err := buildSqlStatements(`
		SELECT l.id, l.title, l.link, l.icon, l.color, l.section_id, l."order", l.type, l.content, l.spacer_config
		FROM link l
		JOIN section s ON l.section_id = s.id
		WHERE s.shelf_id = ?
		ORDER BY l."order", l.id;
	`)
	if err != nil {
		return nil, err
	}

	rows, err := r.Engine.QueryContext(context.TODO(), query, id)
	if err != nil {
		return nil, err
	}

	links := make([]model.Link, 0)
	for rows.Next() {
		link, err := scanLink(rows.Scan)
		if err != nil {
			return nil, err
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

func (r *linkRepository) Get(id string) (*model.Link, error) {
	query, err := buildSqlStatements(`
		SELECT id, title, link, icon, color, section_id, "order", type, content, spacer_config
		FROM link
		WHERE id = ?
		LIMIT 1
	`)
	if err != nil {
		return nil, err
	}

	row := r.Engine.QueryRowContext(context.TODO(), query, id)

	link, err := scanLink(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &link, nil
}

func (r *linkRepository) Create(l *model.Link) (string, error) {
	query, err := buildSqlStatements(`
		INSERT INTO link (id, title, link, icon, color, type, content, spacer_config, section_id, "order")
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, (SELECT COALESCE(MAX(o."order"), -1) + 1 FROM link o WHERE o.section_id = ?))
	`)
	if err != nil {
		return "", err
	}

	generatedLinkId, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	l.Id = generatedLinkId.String()

	spacer, err := encodeSpacer(l.Spacer)
	if err != nil {
		return "", err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		l.Id,
		l.Title,
		l.Link,
		l.Icon,
		l.Color,
		linkType(l),
		l.Content,
		spacer,
		l.SectionId,
		l.SectionId,
	)
	if err != nil {
		return "", err
	}

	return l.Id, nil
}

func (r *linkRepository) Update(l *model.Link) error {
	query, err := buildSqlStatements(`
		UPDATE link
		SET title = ?,
			link = ?,
			icon = ?,
			color = ?,
			type = ?,
			content = ?,
			spacer_config = ?
		WHERE id = ?
	`)
	if err != nil {
		return err
	}

	spacer, err := encodeSpacer(l.Spacer)
	if err != nil {
		return err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		l.Title,
		l.Link,
		l.Icon,
		l.Color,
		linkType(l),
		l.Content,
		spacer,
		l.Id,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *linkRepository) Delete(l *model.Link) error {
	query, err := buildSqlStatements(`
		DELETE FROM link
		WHERE id = ?
	`)
	if err != nil {
		return err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		l.Id,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *linkRepository) UpdateOrder(id string, order int) error {
	query, err := buildSqlStatements(`
		UPDATE link
		SET "order" = ?
		WHERE id = ?
	`)
	if err != nil {
		return err
	}

	res, err := r.Engine.ExecContext(
		context.TODO(),
		query,
		order,
		id,
	)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
