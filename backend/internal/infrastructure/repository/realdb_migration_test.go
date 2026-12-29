//go:build realdb

package repository

import (
	"database/sql"
	"strings"
	"testing"

	"backend/internal/config"

	"github.com/golang-migrate/migrate/v4"
	"github.com/stretchr/testify/require"
)

// Test_RealDB_Migration_DomainsMoveToTheAccount runs 0021 over data in the old shape.
func Test_RealDB_Migration_DomainsMoveToTheAccount(t *testing.T) {
	mysql := strings.EqualFold(config.String("database.engine"), "mysql")

	// A database of its own, so it can stop at version 20.
	_, driver, _, err := getConnectionInformation()
	require.NoError(t, err)
	name, user := config.String("database.name"), config.String("database.username")
	if mysql {
		config.Set("database.username", "root")
	}
	t.Cleanup(func() {
		config.Set("database.name", name)
		config.Set("database.username", user)
	})
	adminDSN, _, _, err := getConnectionInformation()
	require.NoError(t, err)
	admin, err := sql.Open(driver, adminDSN)
	require.NoError(t, err)
	defer admin.Close()
	_, err = admin.Exec("CREATE DATABASE migration_0021")
	require.NoError(t, err)

	config.Set("database.name", "migration_0021")
	dsn, _, migrateDSN, err := getConnectionInformation()
	require.NoError(t, err)
	if mysql {
		migrateDSN += "&multiStatements=true"
	}
	source, err := migrationSource(driver)
	require.NoError(t, err)
	m, err := migrate.NewWithSourceInstance("iofs", source, migrateDSN)
	require.NoError(t, err)
	defer m.Close()
	require.NoError(t, m.Migrate(20))

	db, err := sql.Open(driver, dsn)
	require.NoError(t, err)
	defer db.Close()
	exec := func(query string) {
		t.Helper()
		query, err := buildSqlStatements(query)
		require.NoError(t, err)
		_, err = db.Exec(query)
		require.NoError(t, err, query)
	}

	for _, id := range []string{"alice", "bob"} {
		exec(`INSERT INTO "user" (id, email, first_name, last_name, password, username) VALUES ('` + id + `', '` + id + `@example.com', 'a', 'b', 'x', '` + id + `')`)
	}
	shelf := func(id, owner, path, domain, state string) {
		exec(`INSERT INTO shelf (id, title, user_id, path, domain, domain_state) VALUES ('` +
			id + `', 'T', '` + owner + `', ` + path + `, ` + domain + `, '` + state + `')`)
	}
	shelf("shelf-a-pending", "alice", "NULL", "'a.example.com'", "pending")
	shelf("shelf-b-ready", "alice", "NULL", "'a.example.com'", "ready")
	shelf("shelf-c-both", "alice", "'music'", "'b.example.com'", "")
	shelf("shelf-d-other", "bob", "NULL", "'a.example.com'", "error")
	shelf("shelf-e-path", "alice", "'plain'", "NULL", "")

	require.NoError(t, m.Up())

	query := `SELECT s.id, COALESCE(s.path, ''), COALESCE(d.id, ''), COALESCE(d.name, ''), COALESCE(d.state, '')
		FROM shelf s LEFT JOIN custom_domain d ON d.id = s.domain_id ORDER BY s.id`
	rows, err := db.Query(query)
	require.NoError(t, err)
	defer rows.Close()

	type place struct{ path, domainId, domain, state string }
	got := map[string]place{}
	for rows.Next() {
		var id string
		var p place
		require.NoError(t, rows.Scan(&id, &p.path, &p.domainId, &p.domain, &p.state))
		got[strings.TrimSpace(id)] = place{p.path, strings.TrimSpace(p.domainId), p.domain, p.state}
	}
	require.NoError(t, rows.Err())

	require.Equal(t, map[string]place{
		// The ready one keeps the root and gives the domain its id and status.
		"shelf-b-ready":   {"", "shelf-b-ready", "a.example.com", "ready"},
		"shelf-a-pending": {"shelf-" + "shelf-a-pending"[len("shelf-a-pending")-12:], "shelf-b-ready", "a.example.com", "ready"},
		"shelf-c-both":    {"", "shelf-c-both", "b.example.com", ""},
		"shelf-d-other":   {"", "shelf-d-other", "a.example.com", "error"},
		"shelf-e-path":    {"plain", "", "", ""},
	}, got)
}
