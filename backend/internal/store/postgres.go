package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
	"github.com/yourname/autocomplete/backend/internal/engine"
)

type PostgresStore struct {
	db *sql.DB
}

func Open(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, errors.New("database url is required")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Close() {
	s.db.Close()
}

func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS suggestions (
  text TEXT PRIMARY KEY,
  frequency INTEGER NOT NULL DEFAULT 0 CHECK (frequency >= 0),
  last_seen TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS suggestions_last_seen_idx
  ON suggestions (last_seen DESC);
`

	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("ensure suggestions schema: %w", err)
	}

	return nil
}

func (s *PostgresStore) CountSuggestions(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM suggestions`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count suggestions: %w", err)
	}
	return count, nil
}

func (s *PostgresStore) SeedFromFile(ctx context.Context, path string) (int, error) {
	suggestions, err := engine.LoadSuggestionsFromFile(path)
	if err != nil {
		return 0, err
	}

	return s.SeedSuggestions(ctx, suggestions)
}

func (s *PostgresStore) SeedSuggestions(ctx context.Context, suggestions []engine.Suggestion) (int, error) {
	normalized := normalizeSuggestions(suggestions)
	if len(normalized) == 0 {
		return 0, errors.New("no valid suggestions to seed")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin seed transaction: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO suggestions (text, frequency, last_seen)
VALUES ($1, $2, $3)
ON CONFLICT (text) DO UPDATE
SET frequency = EXCLUDED.frequency,
    last_seen = EXCLUDED.last_seen
`)
	if err != nil {
		tx.Rollback()
		return 0, fmt.Errorf("prepare seed statement: %w", err)
	}
	defer stmt.Close()

	for _, suggestion := range normalized {
		if _, err := stmt.ExecContext(
			ctx,
			suggestion.Text,
			suggestion.Frequency,
			suggestion.LastSeen,
		); err != nil {
			tx.Rollback()
			return 0, fmt.Errorf("seed suggestion %q: %w", suggestion.Text, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit seed transaction: %w", err)
	}

	return len(normalized), nil
}

func (s *PostgresStore) LoadSuggestions(ctx context.Context) ([]engine.Suggestion, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT text, frequency, last_seen
FROM suggestions
ORDER BY text ASC
`)
	if err != nil {
		return nil, fmt.Errorf("query suggestions: %w", err)
	}
	defer rows.Close()

	suggestions := make([]engine.Suggestion, 0)
	for rows.Next() {
		var suggestion engine.Suggestion
		if err := rows.Scan(&suggestion.Text, &suggestion.Frequency, &suggestion.LastSeen); err != nil {
			return nil, fmt.Errorf("scan suggestion: %w", err)
		}
		suggestions = append(suggestions, suggestion)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate suggestions: %w", err)
	}

	return suggestions, nil
}

func normalizeSuggestions(suggestions []engine.Suggestion) []engine.Suggestion {
	normalized := make([]engine.Suggestion, 0, len(suggestions))
	seen := make(map[string]struct{}, len(suggestions))

	for _, suggestion := range suggestions {
		text := strings.TrimSpace(strings.ToLower(suggestion.Text))
		if text == "" {
			continue
		}
		if _, exists := seen[text]; exists {
			continue
		}
		seen[text] = struct{}{}

		if suggestion.Frequency < 0 {
			suggestion.Frequency = 0
		}

		suggestion.Text = text
		normalized = append(normalized, suggestion)
	}

	return normalized
}
