//go:generate mockgen -source=analytics.go -destination=mocks/analytics.go -package=mocks

package repository

import (
	"backend/internal/infrastructure/api/model"
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type AnalyticsRepository interface {
	// DailySalt returns the salt of the day, storing candidate if there is none yet.
	DailySalt(day, candidate string) (string, error)
	Insert(event model.AnalyticsEvent) error
	// Rows returns the daily totals of the shelves since fromDay.
	Rows(shelfIds []string, fromDay string) ([]model.AnalyticsRow, error)
	// Events returns the latest single events of a shelf since fromDay, newest first.
	Events(shelfId, fromDay string, limit int) ([]model.AnalyticsEvent, error)
	// LinkTitles maps the link ids of the shelves to their titles.
	LinkTitles(shelfIds []string) (map[string]string, error)
	// Rollup adds up the events of every day before beforeDay which is not added up yet.
	Rollup(beforeDay string) error
	// Purge deletes added up events before eventsBefore, totals before totalsBefore and
	// salts before saltsBefore.
	Purge(eventsBefore, totalsBefore, saltsBefore string) error
}

type analyticsRepository struct {
	Engine *sql.DB
}

func NewAnalyticsRepository(engine *sql.DB) (AnalyticsRepository, error) {
	return &analyticsRepository{Engine: engine}, nil
}

// analyticsTotals are the daily totals of the raw events. %s is the condition on them.
var analyticsTotals = []string{
	`SELECT shelf_id, day, 'view', '', COUNT(*) FROM analytics_event WHERE kind = 'view' AND %s GROUP BY shelf_id, day`,
	`SELECT shelf_id, day, 'visitor', '', COUNT(DISTINCT session_id) FROM analytics_event WHERE kind = 'view' AND %s GROUP BY shelf_id, day`,
	`SELECT shelf_id, day, 'link', link_id, COUNT(*) FROM analytics_event WHERE kind = 'click' AND %s GROUP BY shelf_id, day, link_id`,
	// Referrers are whatever a visitor sends: only the most frequent ones of a shelf and
	// day are kept by name, so that the totals stay small.
	`SELECT shelf_id, day, 'referrer', item, SUM(total) FROM (
		SELECT shelf_id, day, CASE WHEN position <= 50 THEN referrer ELSE '` + model.AnalyticsOtherReferrers + `' END AS item, total FROM (
			SELECT shelf_id, day, referrer, COUNT(*) AS total,
				ROW_NUMBER() OVER (PARTITION BY shelf_id, day ORDER BY COUNT(*) DESC, referrer) AS position
			FROM analytics_event WHERE kind = 'view' AND %s GROUP BY shelf_id, day, referrer
		) ranked
	) named GROUP BY shelf_id, day, item`,
	`SELECT shelf_id, day, 'country', country, COUNT(*) FROM analytics_event WHERE kind = 'view' AND country <> '' AND %s GROUP BY shelf_id, day, country`,
}

func placeholders(ids []string) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", "), args
}

func (r *analyticsRepository) exec(tx *sql.Tx, statement string, args ...any) error {
	query, err := buildSqlStatements(statement)
	if err != nil {
		return err
	}
	if tx != nil {
		_, err = tx.ExecContext(context.TODO(), query, args...)
		return err
	}
	_, err = r.Engine.ExecContext(context.TODO(), query, args...)
	return err
}

func (r *analyticsRepository) query(statement string, scan func(*sql.Rows) error, args ...any) error {
	query, err := buildSqlStatements(statement)
	if err != nil {
		return err
	}
	rows, err := r.Engine.QueryContext(context.TODO(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (r *analyticsRepository) DailySalt(day, candidate string) (string, error) {
	// Fails when another request or replica was first, which is fine.
	insertErr := r.exec(nil, `INSERT INTO analytics_salt (day, salt) VALUES (?, ?)`, day, candidate)

	query, err := buildSqlStatements(`SELECT salt FROM analytics_salt WHERE day = ?`)
	if err != nil {
		return "", err
	}
	var salt string
	if err := r.Engine.QueryRowContext(context.TODO(), query, day).Scan(&salt); err != nil {
		return "", errors.Join(insertErr, err)
	}
	return salt, r.exec(nil, `DELETE FROM analytics_salt WHERE day < ?`, day)
}

func (r *analyticsRepository) Insert(e model.AnalyticsEvent) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return r.exec(nil, `INSERT INTO analytics_event (id, shelf_id, link_id, kind, session_id, referrer, country, day, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id.String(), e.ShelfId, e.LinkId, e.Kind, e.SessionId, e.Referrer, e.Country, e.Day, e.CreatedAt)
}

// rolledThrough is the last day which is added up, "" if none is.
func (r *analyticsRepository) rolledThrough() (string, error) {
	var day sql.NullString
	err := r.query(`SELECT MAX(day) FROM analytics_daily`, func(rows *sql.Rows) error { return rows.Scan(&day) })
	return day.String, err
}

func (r *analyticsRepository) Rows(shelfIds []string, fromDay string) ([]model.AnalyticsRow, error) {
	result := []model.AnalyticsRow{}
	if len(shelfIds) == 0 {
		return result, nil
	}
	rolled, err := r.rolledThrough()
	if err != nil {
		return nil, err
	}
	in, ids := placeholders(shelfIds)
	scan := func(rows *sql.Rows) error {
		var row model.AnalyticsRow
		if err := rows.Scan(&row.ShelfId, &row.Day, &row.Kind, &row.Item, &row.Total); err != nil {
			return err
		}
		result = append(result, row)
		return nil
	}

	args := append(append([]any{}, ids...), fromDay, rolled)
	if err := r.query(`SELECT shelf_id, day, kind, item, total FROM analytics_daily
		WHERE shelf_id IN (`+in+`) AND day >= ? AND day <= ?`, scan, args...); err != nil {
		return nil, err
	}
	// The days which are not added up yet, today at least.
	condition := `shelf_id IN (` + in + `) AND day >= ? AND day > ?`
	for _, total := range analyticsTotals {
		if err := r.query(strings.Replace(total, "%s", condition, 1), scan, args...); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (r *analyticsRepository) Events(shelfId, fromDay string, limit int) ([]model.AnalyticsEvent, error) {
	events := []model.AnalyticsEvent{}
	err := r.query(`SELECT shelf_id, link_id, kind, session_id, referrer, country, day, created_at FROM analytics_event
		WHERE shelf_id = ? AND day >= ? ORDER BY day DESC, created_at DESC, id DESC LIMIT ?`, func(rows *sql.Rows) error {
		var e model.AnalyticsEvent
		if err := rows.Scan(&e.ShelfId, &e.LinkId, &e.Kind, &e.SessionId, &e.Referrer, &e.Country, &e.Day, &e.CreatedAt); err != nil {
			return err
		}
		events = append(events, e)
		return nil
	}, shelfId, fromDay, limit)
	return events, err
}

func (r *analyticsRepository) LinkTitles(shelfIds []string) (map[string]string, error) {
	titles := map[string]string{}
	if len(shelfIds) == 0 {
		return titles, nil
	}
	in, ids := placeholders(shelfIds)
	err := r.query(`SELECT l.id, l.title FROM link l JOIN section s ON s.id = l.section_id WHERE s.shelf_id IN (`+in+`)`,
		func(rows *sql.Rows) error {
			var id string
			var title sql.NullString
			if err := rows.Scan(&id, &title); err != nil {
				return err
			}
			titles[id] = title.String
			return nil
		}, ids...)
	return titles, err
}

func (r *analyticsRepository) Rollup(beforeDay string) error {
	rolled, err := r.rolledThrough()
	if err != nil {
		return err
	}
	tx, err := r.Engine.BeginTx(context.TODO(), nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, total := range analyticsTotals {
		statement := `INSERT INTO analytics_daily (shelf_id, day, kind, item, total) ` +
			strings.Replace(total, "%s", `day > ? AND day < ?`, 1)
		// Another replica adding up the same days fails on the primary key.
		if err := r.exec(tx, statement, rolled, beforeDay); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *analyticsRepository) Purge(eventsBefore, totalsBefore, saltsBefore string) error {
	// Also without any visit today, so that yesterday's sessions cannot be traced.
	if err := r.exec(nil, `DELETE FROM analytics_salt WHERE day < ?`, saltsBefore); err != nil {
		return err
	}
	rolled, err := r.rolledThrough()
	if err != nil {
		return err
	}
	if err := r.exec(nil, `DELETE FROM analytics_event WHERE day < ? AND day <= ?`, eventsBefore, rolled); err != nil {
		return err
	}
	return r.exec(nil, `DELETE FROM analytics_daily WHERE day < ?`, totalsBefore)
}
