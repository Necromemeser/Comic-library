package db

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"yadro.com/course/update/core"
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

func isDeadlock(err error) bool {
	return strings.Contains(err.Error(), "deadlock detected")
}

func (db *DB) Add(ctx context.Context, comic core.Comics) (err error) {
	const maxRetries = 5

	for attempt := 0; attempt < maxRetries; attempt++ {

		err = db.addTx(ctx, comic)
		if err == nil {
			return nil
		}

		if isDeadlock(err) {
			db.log.Warn("deadlock detected, retrying", "attempt", attempt+1)
			time.Sleep(time.Millisecond * time.Duration(50*attempt))
			continue
		}

		return err
	}

	return fmt.Errorf("failed after retries: %w", err)
}

func (db *DB) addTx(ctx context.Context, comic core.Comics) (err error) {
	sort.Strings(comic.Words)

	tx, err := db.conn.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// вставка комикса
	res, err := tx.ExecContext(ctx, `
		INSERT INTO comics (id, url)
		VALUES ($1, $2)
		ON CONFLICT (id) DO NOTHING
	`, comic.ID, comic.URL)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return tx.Commit()
	}

	// BULK INSERT keywords - ключевики
	query := `INSERT INTO keywords (keyword) VALUES `
	args := []interface{}{}
	for i, w := range comic.Words {
		query += fmt.Sprintf("($%d),", i+1)
		args = append(args, w)
	}
	query = strings.TrimSuffix(query, ",") + `
		ON CONFLICT (keyword) DO NOTHING`

	_, err = tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	// получить ID всех слов
	query = `SELECT id, keyword FROM keywords WHERE keyword = ANY($1)`
	rowsKw, err := tx.QueryxContext(ctx, query, pq.Array(comic.Words))
	if err != nil {
		return err
	}
	defer func() {
		_ = rowsKw.Close()
	}()

	keywordIDs := make([]int, 0)

	for rowsKw.Next() {
		var id int
		var word string
		if err := rowsKw.Scan(&id, &word); err != nil {
			return err
		}
		keywordIDs = append(keywordIDs, id)
	}

	// BULK INSERT связей
	query = `INSERT INTO comic_keywords (comic_id, keyword_id) VALUES `
	args = []interface{}{}

	for i, id := range keywordIDs {
		query += fmt.Sprintf("($1, $%d),", i+2)
		args = append(args, id)
	}

	query = strings.TrimSuffix(query, ",") + `
		ON CONFLICT DO NOTHING`

	args = append([]interface{}{comic.ID}, args...)

	_, err = tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (db *DB) Stats(ctx context.Context) (core.DBStats, error) {
	db.log.Debug("starting Stats")

	var wordsTotal int
	var wordsUnique int
	var comicsFetched int

	// WordsTotal
	err := db.conn.GetContext(ctx, &wordsTotal, `
		SELECT COUNT(*) FROM comic_keywords
	`)
	if err != nil {
		db.log.Error("failed to get wordsTotal", "error", err)
		return core.DBStats{}, err
	}
	db.log.Debug("got wordsTotal", "value", wordsTotal)

	// WordsUnique
	err = db.conn.GetContext(ctx, &wordsUnique, `
		SELECT COUNT(*) FROM keywords
	`)
	if err != nil {
		db.log.Error("failed to get wordsUnique", "error", err)
		return core.DBStats{}, err
	}
	db.log.Debug("got wordsUnique", "value", wordsUnique)

	// ComicsFetched
	err = db.conn.GetContext(ctx, &comicsFetched, `
		SELECT COUNT(*) FROM comics
	`)
	if err != nil {
		db.log.Error("failed to get comicsFetched", "error", err)
		return core.DBStats{}, err
	}
	db.log.Debug("got comicsFetched", "value", comicsFetched)

	db.log.Info("stats collected",
		"words_total", wordsTotal,
		"words_unique", wordsUnique,
		"comics_fetched", comicsFetched,
	)

	return core.DBStats{
		WordsTotal:    wordsTotal,
		WordsUnique:   wordsUnique,
		ComicsFetched: comicsFetched,
	}, nil
}

func (db *DB) IDs(ctx context.Context) ([]int, error) {
	db.log.Debug("getting all comic IDs")

	var ids []int

	err := db.conn.SelectContext(ctx, &ids, `SELECT id FROM comics`)
	if err != nil {
		db.log.Error("failed to get comic IDs", "error", err)
		return nil, err
	}

	db.log.Debug("comic IDs retrieved", "count", len(ids))

	return ids, nil
}

// Метод назван drop, но по тестам как будто бы ожидается truncate
func (db *DB) Drop(ctx context.Context) error {
	db.log.Info("starting Drop")

	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		db.log.Error("failed to begin transaction", "error", err)
		return err
	}

	defer func() {
		if err != nil {
			db.log.Warn("rolling back transaction", "error", err)
			_ = tx.Rollback()
		}
	}()

	db.log.Debug("dropping comic_keywords table")
	_, err = tx.ExecContext(ctx, `
    	TRUNCATE TABLE comics, keywords, comic_keywords CASCADE
	`)
	if err != nil {
		db.log.Error("failed to drop db", "error", err)
		return err
	}

	err = tx.Commit()
	if err != nil {
		db.log.Error("failed to commit transaction", "error", err)
		return err
	}

	db.log.Info("drop completed successfully")
	return nil
}
