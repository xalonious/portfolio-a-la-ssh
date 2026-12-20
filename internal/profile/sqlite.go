package profile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/xalonious/portfolio-a-la-ssh/internal/content"
	_ "modernc.org/sqlite"
)

const busyTimeoutMilliseconds = 5000

type Logger interface {
	Printf(format string, v ...any)
}

type SQLiteRepository struct {
	databasePath string
	logger       Logger
}

func NewSQLiteRepository(databasePath string, logger Logger) SQLiteRepository {
	return SQLiteRepository{databasePath: databasePath, logger: logger}
}

func (r SQLiteRepository) Load(ctx context.Context) (content.Profile, error) {
	if err := ctx.Err(); err != nil {
		return content.Profile{}, err
	}
	if strings.TrimSpace(r.databasePath) == "" {
		return content.Profile{}, errors.New("PORTFOLIO_DATABASE_PATH is not configured")
	}

	dsn, err := readOnlyDSN(r.databasePath)
	if err != nil {
		return content.Profile{}, fmt.Errorf("build read-only SQLite DSN: %w", err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return content.Profile{}, fmt.Errorf("open profile database: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return content.Profile{}, fmt.Errorf("begin published profile snapshot: %w", err)
	}
	defer tx.Rollback()

	primary, err := queryRows(ctx, tx, r.logger, "primary stack", primaryQuery, scanPrimary)
	if err != nil {
		return content.Profile{}, err
	}
	technologies, err := queryRows(ctx, tx, r.logger, "visible technologies", technologyQuery, scanTechnology)
	if err != nil {
		return content.Profile{}, err
	}
	experiences, err := queryRows(ctx, tx, r.logger, "experiences", experienceQuery, scanExperience)
	if err != nil {
		return content.Profile{}, err
	}
	education, err := queryRows(ctx, tx, r.logger, "education", educationQuery, scanEducation)
	if err != nil {
		return content.Profile{}, err
	}
	references, err := queryRows(ctx, tx, r.logger, "experience technologies", referenceQuery, scanReference)
	if err != nil {
		return content.Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return content.Profile{}, fmt.Errorf("finish published profile snapshot: %w", err)
	}

	groups := make([]content.TechGroup, 0)
	for _, row := range technologies {
		last := len(groups) - 1
		if last < 0 || groups[last].ID != row.group.ID {
			groups = append(groups, row.group)
			last++
		}
		groups[last].Technologies = append(groups[last].Technologies, row.technology)
	}
	byExperience := make(map[string][]string, len(experiences))
	for _, ref := range references {
		byExperience[ref.experienceID] = append(byExperience[ref.experienceID], ref.name)
	}
	for i := range experiences {
		experiences[i].Technologies = byExperience[experiences[i].ID]
	}

	return content.Profile{
		PrimaryStack: primary, TechGroups: groups,
		Experiences: experiences, Education: education,
	}, nil
}

func queryRows[T any](ctx context.Context, tx *sql.Tx, logger Logger, label, query string, scan func(*sql.Rows) (T, error)) ([]T, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query published %s: %w", label, err)
	}
	defer rows.Close()

	var result []T
	skipped := 0
	for row := 1; rows.Next(); row++ {
		value, err := scan(rows)
		if err != nil {
			skipped++
			if logger != nil {
				logger.Printf("skipping malformed published %s row=%d: %v", label, row, err)
			}
			continue
		}
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read published %s: %w", label, err)
	}
	if skipped > 0 && len(result) == 0 {
		return nil, fmt.Errorf("all %d published %s rows were malformed", skipped, label)
	}
	return result, nil
}

func readOnlyDSN(databasePath string) (string, error) {
	absolutePath, err := filepath.Abs(databasePath)
	if err != nil {
		return "", err
	}
	slashPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	databaseURL := url.URL{Scheme: "file", Path: slashPath}
	query := databaseURL.Query()
	query.Set("mode", "ro")
	query.Set("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeoutMilliseconds))
	databaseURL.RawQuery = query.Encode()
	return databaseURL.String(), nil
}
