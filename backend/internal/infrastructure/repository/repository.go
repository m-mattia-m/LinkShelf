package repository

import (
	"backend/internal/config"
	"backend/migrations"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"go.uber.org/zap"
)

type Repository struct {
	UserRepository             UserRepository
	ShelfRepository            ShelfRepository
	CustomDomainRepository     CustomDomainRepository
	SectionRepository          SectionRepository
	LinkRepository             LinkRepository
	ThemeRepository            ThemeRepository
	SettingRepository          SettingRepository
	StatisticRepository        StatisticRepository
	AnalyticsRepository        AnalyticsRepository
	RefreshTokenRepository     RefreshTokenRepository
	OidcStateRepository        OidcStateRepository
	EmailActionTokenRepository EmailActionTokenRepository
}

func NewRepository() (*Repository, error) {
	sqlDSN, driver, migrateDSN, err := getConnectionInformation()
	if err != nil {
		return nil, err
	}

	// Debug log with masked password
	safePassword := "***"
	password := config.String("database.password")
	zap.L().Debug("SQL DSN: " + strings.Replace(sqlDSN, password, safePassword, -1))
	zap.L().Debug("Migration DSN: " + strings.Replace(migrateDSN, password, safePassword, -1))

	db, err := connectToDatabase(sqlDSN, driver)
	if err != nil {
		return nil, err
	}

	if err := runMigrations(migrateDSN, driver); err != nil {
		return nil, err
	}

	userRepo, err := NewUserRepository(db, "user")
	if err != nil {
		return nil, err
	}

	shelfRepo, err := NewShelfRepository(db, "shelf")
	if err != nil {
		return nil, err
	}

	sectionRepo, err := NewSectionRepository(db, "section")
	if err != nil {
		return nil, err
	}

	linkRepo, err := NewLinkRepository(db, "link")
	if err != nil {
		return nil, err
	}

	themeRepo, err := NewThemeRepository(db, "theme")
	if err != nil {
		return nil, err
	}

	settingRepo, err := NewSettingRepository(db, "setting")
	if err != nil {
		return nil, err
	}

	customDomainRepo, err := NewCustomDomainRepository(db)
	if err != nil {
		return nil, err
	}

	analyticsRepo, err := NewAnalyticsRepository(db)
	if err != nil {
		return nil, err
	}

	statisticRepo, err := NewStatisticRepository(db)
	if err != nil {
		return nil, err
	}

	refreshTokenRepo, err := NewRefreshTokenRepository(db, "refresh_token")
	if err != nil {
		return nil, err
	}

	oidcStateRepo, err := NewOidcStateRepository(db, "oidc_state")
	if err != nil {
		return nil, err
	}

	emailActionTokenRepo, err := NewEmailActionTokenRepository(db, "email_action_token")
	if err != nil {
		return nil, err
	}

	return &Repository{
		UserRepository:             userRepo,
		ShelfRepository:            shelfRepo,
		CustomDomainRepository:     customDomainRepo,
		SectionRepository:          sectionRepo,
		LinkRepository:             linkRepo,
		ThemeRepository:            themeRepo,
		SettingRepository:          settingRepo,
		StatisticRepository:        statisticRepo,
		AnalyticsRepository:        analyticsRepo,
		RefreshTokenRepository:     refreshTokenRepo,
		OidcStateRepository:        oidcStateRepo,
		EmailActionTokenRepository: emailActionTokenRepo,
	}, nil
}

func connectToDatabase(dsn, driver string) (*sql.DB, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}

	// Validate connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	zap.L().Info("Database connected", zap.String("driver", driver))
	return db, nil
}

// migrationSource returns the migrations for the driver ("pgx" or "mysql").
func migrationSource(driver string) (source.Driver, error) {
	switch driver {
	case "pgx":
		return iofs.New(migrations.PostgresFS, "postgres")
	case "mysql":
		return iofs.New(migrations.MysqlFS, "mysql")
	default:
		return nil, fmt.Errorf("no migrations available for driver %q", driver)
	}
}

func runMigrations(migrateDSN, driver string) error {
	zap.L().Info("Applying DB migrations...", zap.String("driver", driver))

	source, err := migrationSource(driver)
	if err != nil {
		return fmt.Errorf("migration source failed: %w", err)
	}

	m, err := migrate.NewWithSourceInstance(
		"iofs",
		source,
		migrateDSN,
	)
	if err != nil {
		return fmt.Errorf("migration setup failed: %w", err)
	}

	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		zap.L().Info("No new migrations")
		return nil
	}
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	zap.L().Info("Migrations applied successfully")
	return nil
}

func getConnectionInformation() (sqlDSN, driver, migrateDSN string, err error) {
	engine := strings.ToLower(config.String("database.engine"))

	host := config.String("database.host")
	port := config.String("database.port")
	dbname := config.String("database.name")
	username := config.String("database.username")
	password := config.String("database.password")
	params := config.String("database.params")

	switch engine {
	case "postgres":
		driver = "pgx"

		// database/sql DSN (no scheme); params are space-separated key=value pairs.
		sqlDSN = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s %s",
			host, port, username, password, dbname, params,
		)

		// Migrate DB URL DSN
		migrateDSN = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?%s",
			username, password, host, port, dbname, params,
		)
	case "mysql":
		driver = "mysql"

		// database/sql DSN (no scheme); needs parseTime=true to scan DATETIME into time.Time.
		sqlDSN = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s",
			username, password, host, port, dbname, params)

		migrateDSN = fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?%s",
			username, password, host, port, dbname, params)
	default:
		zap.L().Error("Unsupported DB engine", zap.String("engine", engine))
		os.Exit(1)
	}

	sqlDSN = strings.TrimSpace(strings.TrimSuffix(sqlDSN, "?"))
	migrateDSN = strings.TrimSuffix(migrateDSN, "?")

	return sqlDSN, driver, migrateDSN, nil
}

// pgQuotedIdentifiers are rewritten to backticks for MySQL.
var pgQuotedIdentifiers = strings.NewReplacer(`"user"`, "`user`", `"order"`, "`order`")

func buildSqlStatements(query string) (string, error) {
	_, driver, _, err := getConnectionInformation()
	if err != nil {
		return "", err
	}

	if driver != "pgx" {
		return pgQuotedIdentifiers.Replace(query), nil
	}

	next := 1
	res := make([]rune, 0, len(query))

	for _, r := range query {
		if r == '?' {
			res = append(res, []rune(fmt.Sprintf("$%d", next))...)
			next++
		} else {
			res = append(res, r)
		}
	}
	return string(res), nil
}
