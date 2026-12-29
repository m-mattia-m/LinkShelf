//go:generate mockgen -source=shelf.go -destination=mocks/shelf_repository.go -package=mocks

package repository

import (
	"backend/internal/infrastructure/api/model"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type ShelfRepository interface {
	List() ([]model.Shelf, error)
	ListByUserId(userId string) ([]model.Shelf, error)
	Get(id string) (*model.Shelf, error)
	GetByPath(path string) (*model.Shelf, error)
	// GetByDomain resolves the shelf under path on a domain, "" for its root. With
	// readyOnly only while the domain's state is ready.
	GetByDomain(domain, path string, readyOnly bool) (*model.Shelf, error)
	// GetByUsernameAndPath resolves /<username>/<path>.
	GetByUsernameAndPath(username, path string) (*model.Shelf, error)
	// PathInUse reports whether another shelf has this path (case-insensitive).
	PathInUse(path, exceptShelfId string) (bool, error)
	PathInUseByUser(userId, path, exceptShelfId string) (bool, error)
	// PathInUseOnDomain reports whether another shelf has this path on the domain, "" is its root.
	PathInUseOnDomain(domainId, path, exceptShelfId string) (bool, error)
	// ListPathCollisions returns shelves sharing a path.
	ListPathCollisions() ([]PathCollision, error)
	CountByUserId(userId string) (int, error)
	Create(s *model.Shelf) (string, error)
	Update(s *model.Shelf) error
	Delete(s *model.Shelf) error
	// SetImage stores the storage key of a shelf's image, "" removes it.
	SetImage(shelfId string, kind ImageKind, key string) error
}

// PathCollision is one shelf out of a group sharing the same path.
type PathCollision struct {
	Path     string
	ShelfId  string
	UserId   string
	Username string
}

// shelfSelect is the shared SELECT for shelf reads, including the owner's username
// and the domain the shelf is served on.
const shelfSelect = `
		SELECT s.id, s.title, s.path, s.domain_id, COALESCE(d.name, ''), s.description, s.theme_id, s.icon, s.user_id, u.username, s.created_user_based_paths, s.no_index, s.footer_enabled, s.footer_custom_text,
			s.social_links, s.social_in_header, s.social_in_footer, s.favicon_file, s.logo_file,
			COALESCE(d.state, ''), COALESCE(d.reason, ''), COALESCE(d.message, ''), COALESCE(d.records, '')
		FROM shelf s
		JOIN "user" u ON u.id = s.user_id
		LEFT JOIN custom_domain d ON d.id = s.domain_id
`

type shelfRepository struct {
	Engine *sql.DB
	Table  string
}

func NewShelfRepository(engine *sql.DB, table string) (ShelfRepository, error) {
	return &shelfRepository{
		Engine: engine,
		Table:  table,
	}, nil
}

// nullIfEmpty stores "" as NULL so UNIQUE allows many unset values.
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// scanShelf reads a shelf row, mapping NULLs to "".
func scanShelf(scan func(dest ...any) error) (model.Shelf, error) {
	var (
		shelf    model.Shelf
		path     sql.NullString
		domainId sql.NullString
		themeId  sql.NullString
		username sql.NullString
		records  string
		state    string
		reason   string
		message  string
		social   string
	)

	err := scan(
		&shelf.Id,
		&shelf.Title,
		&path,
		&domainId,
		&shelf.Domain,
		&shelf.Description,
		&themeId,
		&shelf.Icon,
		&shelf.UserId,
		&username,
		&shelf.CreatedWithUserBasedPaths,
		&shelf.NoIndex,
		&shelf.FooterEnabled,
		&shelf.FooterCustomText,
		&social,
		&shelf.SocialInHeader,
		&shelf.SocialInFooter,
		&shelf.FaviconFile,
		&shelf.LogoFile,
		&state,
		&reason,
		&message,
		&records,
	)
	if err != nil {
		return model.Shelf{}, err
	}

	shelf.DomainStatus = domainStatus(state, reason, message, records)

	shelf.SocialLinks = map[string]string{}
	if social != "" {
		// A damaged value only costs the icons, never the shelf.
		_ = json.Unmarshal([]byte(social), &shelf.SocialLinks)
	}
	shelf.FaviconUrl = fileUrl(shelf.FaviconFile)
	shelf.LogoUrl = fileUrl(shelf.LogoFile)
	shelf.Path = path.String
	shelf.DomainId = domainId.String
	shelf.ThemeId = themeId.String
	shelf.Username = username.String
	return shelf, nil
}

// FilesPath is the API path uploaded images are served under.
const FilesPath = "/v1/files/"

func fileUrl(key string) string {
	if key == "" {
		return ""
	}
	return FilesPath + key
}

// encodeSocialLinks returns "" when there are none.
func encodeSocialLinks(links map[string]string) (string, error) {
	if len(links) == 0 {
		return "", nil
	}
	encoded, err := json.Marshal(links)
	return string(encoded), err
}

// ImageKind is a shelf column holding an uploaded image.
type ImageKind string

const (
	ImageFavicon ImageKind = "favicon"
	ImageLogo    ImageKind = "logo"
)

// SetImage stores the storage key of a shelf's image, "" removes it.
func (r *shelfRepository) SetImage(shelfId string, kind ImageKind, key string) error {
	// The column name can't be a parameter, so only known ones are used.
	var statement string
	switch kind {
	case ImageFavicon:
		statement = `UPDATE shelf SET favicon_file = ? WHERE id = ?`
	case ImageLogo:
		statement = `UPDATE shelf SET logo_file = ? WHERE id = ?`
	default:
		return fmt.Errorf("unknown image kind %q", kind)
	}

	query, err := buildSqlStatements(statement)
	if err != nil {
		return err
	}
	_, err = r.Engine.ExecContext(context.TODO(), query, key, shelfId)
	return err
}

func (r *shelfRepository) List() ([]model.Shelf, error) {
	query, err := buildSqlStatements(shelfSelect)
	if err != nil {
		return nil, err
	}

	rows, err := r.Engine.QueryContext(context.TODO(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shelves := make([]model.Shelf, 0)

	for rows.Next() {
		shelf, err := scanShelf(rows.Scan)
		if err != nil {
			return nil, err
		}

		shelves = append(shelves, shelf)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return shelves, nil
}

func (r *shelfRepository) ListByUserId(userId string) ([]model.Shelf, error) {
	query, err := buildSqlStatements(shelfSelect + `WHERE s.user_id = ?`)
	if err != nil {
		return nil, err
	}

	rows, err := r.Engine.QueryContext(context.TODO(), query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	shelves := make([]model.Shelf, 0)

	for rows.Next() {
		shelf, err := scanShelf(rows.Scan)
		if err != nil {
			return nil, err
		}

		shelves = append(shelves, shelf)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return shelves, nil
}

func (r *shelfRepository) Get(id string) (*model.Shelf, error) {
	query, err := buildSqlStatements(shelfSelect + `WHERE s.id = ?`)
	if err != nil {
		return nil, err
	}

	row := r.Engine.QueryRowContext(context.TODO(), query, id)
	shelf, err := scanShelf(row.Scan)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &shelf, nil
}

func (r *shelfRepository) GetByPath(path string) (*model.Shelf, error) {
	query, err := buildSqlStatements(shelfSelect + `WHERE LOWER(s.path) = LOWER(?) AND s.domain_id IS NULL`)
	if err != nil {
		return nil, err
	}

	row := r.Engine.QueryRowContext(context.TODO(), query, path)
	shelf, err := scanShelf(row.Scan)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &shelf, nil
}

func (r *shelfRepository) GetByDomain(domain, path string, readyOnly bool) (*model.Shelf, error) {
	statement := shelfSelect + `WHERE d.name = ? AND LOWER(COALESCE(s.path, '')) = LOWER(?)`
	if readyOnly {
		statement += ` AND d.state = 'ready'`
	}
	query, err := buildSqlStatements(statement)
	if err != nil {
		return nil, err
	}

	row := r.Engine.QueryRowContext(context.TODO(), query, domain, path)
	shelf, err := scanShelf(row.Scan)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &shelf, nil
}

func (r *shelfRepository) GetByUsernameAndPath(username, path string) (*model.Shelf, error) {
	query, err := buildSqlStatements(shelfSelect + `WHERE u.username = ? AND LOWER(s.path) = LOWER(?) AND s.domain_id IS NULL`)
	if err != nil {
		return nil, err
	}

	row := r.Engine.QueryRowContext(context.TODO(), query, username, path)
	shelf, err := scanShelf(row.Scan)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &shelf, nil
}

func (r *shelfRepository) PathInUse(path, exceptShelfId string) (bool, error) {
	query, err := buildSqlStatements(`
		SELECT COUNT(*)
		FROM shelf
		WHERE LOWER(path) = LOWER(?) AND id <> ? AND domain_id IS NULL
	`)
	if err != nil {
		return false, err
	}

	var count int
	if err := r.Engine.QueryRowContext(context.TODO(), query, path, exceptShelfId).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *shelfRepository) PathInUseByUser(userId, path, exceptShelfId string) (bool, error) {
	query, err := buildSqlStatements(`
		SELECT COUNT(*)
		FROM shelf
		WHERE user_id = ? AND LOWER(path) = LOWER(?) AND id <> ? AND domain_id IS NULL
	`)
	if err != nil {
		return false, err
	}

	var count int
	if err := r.Engine.QueryRowContext(context.TODO(), query, userId, path, exceptShelfId).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *shelfRepository) PathInUseOnDomain(domainId, path, exceptShelfId string) (bool, error) {
	query, err := buildSqlStatements(`
		SELECT COUNT(*)
		FROM shelf
		WHERE domain_id = ? AND LOWER(COALESCE(path, '')) = LOWER(?) AND id <> ?
	`)
	if err != nil {
		return false, err
	}

	var count int
	if err := r.Engine.QueryRowContext(context.TODO(), query, domainId, path, exceptShelfId).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *shelfRepository) ListPathCollisions() ([]PathCollision, error) {
	query, err := buildSqlStatements(`
		SELECT s.path, s.id, s.user_id, u.username
		FROM shelf s
		JOIN "user" u ON u.id = s.user_id
		JOIN (
			SELECT LOWER(path) AS lower_path
			FROM shelf
			WHERE path IS NOT NULL AND domain_id IS NULL
			GROUP BY lower_path
			HAVING COUNT(*) > 1
		) dup ON dup.lower_path = LOWER(s.path) AND s.domain_id IS NULL
		ORDER BY dup.lower_path, s.id
	`)
	if err != nil {
		return nil, err
	}

	rows, err := r.Engine.QueryContext(context.TODO(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	collisions := make([]PathCollision, 0)
	for rows.Next() {
		var c PathCollision
		var username sql.NullString
		if err := rows.Scan(&c.Path, &c.ShelfId, &c.UserId, &username); err != nil {
			return nil, err
		}
		c.Username = username.String
		collisions = append(collisions, c)
	}

	return collisions, rows.Err()
}

func (r *shelfRepository) Create(s *model.Shelf) (string, error) {
	query, err := buildSqlStatements(`
		INSERT INTO shelf (id, title, path, domain_id, description, theme_id, icon, user_id, created_user_based_paths, no_index, footer_enabled, footer_custom_text, social_links, social_in_header, social_in_footer)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return "", err
	}

	generatedShelfId, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	s.Id = generatedShelfId.String()

	social, err := encodeSocialLinks(s.SocialLinks)
	if err != nil {
		return "", err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		s.Id,
		s.Title,
		nullIfEmpty(s.Path),
		nullIfEmpty(s.DomainId),
		s.Description,
		nullIfEmpty(s.ThemeId),
		s.Icon,
		s.UserId,
		s.CreatedWithUserBasedPaths,
		s.NoIndex,
		s.FooterEnabled,
		s.FooterCustomText,
		social,
		s.SocialInHeader,
		s.SocialInFooter,
	)
	if err != nil {
		return "", err
	}

	return s.Id, nil
}

func (r *shelfRepository) Update(s *model.Shelf) error {
	query, err := buildSqlStatements(`
		UPDATE shelf
		SET title = ?,
			path = ?,
			domain_id = ?,
			description = ?,
			theme_id = ?,
			icon = ?,
			no_index = ?,
			footer_enabled = ?,
			footer_custom_text = ?,
			social_links = ?,
			social_in_header = ?,
			social_in_footer = ?
		WHERE id = ?
	`)
	if err != nil {
		return err
	}

	social, err := encodeSocialLinks(s.SocialLinks)
	if err != nil {
		return err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		s.Title,
		nullIfEmpty(s.Path),
		nullIfEmpty(s.DomainId),
		s.Description,
		nullIfEmpty(s.ThemeId),
		s.Icon,
		s.NoIndex,
		s.FooterEnabled,
		s.FooterCustomText,
		social,
		s.SocialInHeader,
		s.SocialInFooter,
		s.Id,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *shelfRepository) Delete(s *model.Shelf) error {
	query, err := buildSqlStatements(`
		DELETE FROM shelf
		WHERE id = ?
	`)
	if err != nil {
		return err
	}

	_, err = r.Engine.ExecContext(
		context.TODO(),
		query,
		s.Id,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *shelfRepository) CountByUserId(userId string) (int, error) {
	query, err := buildSqlStatements(`
		SELECT COUNT(*)
		FROM shelf
		WHERE user_id = ?
	`)
	if err != nil {
		return 0, err
	}

	var count int
	err = r.Engine.QueryRowContext(context.TODO(), query, userId).Scan(&count)
	return count, err
}
