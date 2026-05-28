package db

import (
	"context"
	"log/slog"

	"yadro.com/course/search/core"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

func New(log *slog.Logger, address string) (*DB, error) {

	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) Search(ctx context.Context, keywords []string, limit int32) ([]core.Comics, int32, error) {
	query := `
		SELECT c.id, c.url
		FROM comics c
		JOIN comic_keywords ck ON c.id = ck.comic_id
		JOIN keywords k ON ck.keyword_id = k.id
		WHERE k.keyword = ANY($1)
		GROUP BY c.id, c.url
		ORDER BY COUNT(*) DESC
		LIMIT $2
	`

	rows, err := db.conn.QueryContext(ctx, query, pq.Array(keywords), limit)
	if err != nil {
		db.log.Error("error while querying db", "error", err)
		return nil, 0, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			db.log.Error("failed to close rows", "error", err)
		}
	}()

	var result []core.Comics

	for rows.Next() {
		var c core.Comics

		if err := rows.Scan(&c.ID, &c.URL); err != nil {
			db.log.Error("error while scanning comics", "error", err)
			return nil, 0, err
		}

		result = append(result, c)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	total := int32(len(result))

	return result, total, nil
}

func (db *DB) GetAllComicKeywords(ctx context.Context) ([]core.ComicKeyword, error) {
	query := `
		SELECT ck.comic_id, k.keyword
		FROM comic_keywords ck
		JOIN keywords k ON ck.keyword_id = k.id
	`

	rows, err := db.conn.QueryContext(ctx, query)
	if err != nil {
		db.log.Error("failed to query comic_keywords", "error", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			db.log.Error("failed to close rows", "error", err)
		}
	}()

	var result []core.ComicKeyword

	for rows.Next() {
		var ck core.ComicKeyword

		if err := rows.Scan(&ck.ComicID, &ck.Keyword); err != nil {
			db.log.Error("failed to scan comic_keyword", "error", err)
			return nil, err
		}

		result = append(result, ck)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (db *DB) GetComicsByIDs(ctx context.Context, ids []int) ([]core.Comics, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query := `
		SELECT id, url
		FROM comics
		WHERE id = ANY($1)
		ORDER BY array_position($1, id)
	`

	rows, err := db.conn.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		db.log.Error("failed to query comics by ids", "error", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			db.log.Error("failed to close rows", "error", err)
		}
	}()

	var result []core.Comics

	for rows.Next() {
		var c core.Comics

		if err := rows.Scan(&c.ID, &c.URL); err != nil {
			db.log.Error("failed to scan comic", "error", err)
			return nil, err
		}

		result = append(result, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
