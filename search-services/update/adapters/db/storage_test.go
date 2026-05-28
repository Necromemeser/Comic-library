package db

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	sqlxmock "github.com/zhashkevych/go-sqlxmock"

	"yadro.com/course/update/core"
)

func newTestDB(t *testing.T) (*DB, sqlxmock.Sqlmock) {
	db, mock, err := sqlxmock.Newx()
	require.NoError(t, err)

	return &DB{
		log:  slog.Default(),
		conn: db,
	}, mock
}

func TestDB_Add_Success(t *testing.T) {
	db, mock := newTestDB(t)

	comic := core.Comics{
		ID:    1,
		URL:   "url",
		Words: []string{"go", "test"},
	}

	mock.ExpectBegin()

	// insert comic
	mock.ExpectExec("INSERT INTO comics").
		WillReturnResult(sqlxmock.NewResult(1, 1))

	// insert keywords
	mock.ExpectExec("INSERT INTO keywords").
		WillReturnResult(sqlxmock.NewResult(1, 2))

	// select keyword ids
	rows := sqlxmock.NewRows([]string{"id", "keyword"}).
		AddRow(1, "go").
		AddRow(2, "test")

	mock.ExpectQuery("SELECT id, keyword").
		WillReturnRows(rows)

	// insert comic_keywords
	mock.ExpectExec("INSERT INTO comic_keywords").
		WillReturnResult(sqlxmock.NewResult(1, 2))

	mock.ExpectCommit()

	err := db.Add(context.Background(), comic)
	require.NoError(t, err)
}

func TestDB_Add_DeadlockRetry(t *testing.T) {
	db, mock := newTestDB(t)

	comic := core.Comics{
		ID:    1,
		URL:   "url",
		Words: []string{"go"},
	}

	// 1-я попытка → deadlock
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO comics").
		WillReturnError(errors.New("deadlock detected"))
	mock.ExpectRollback()

	// 2-я попытка → успех
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO comics").
		WillReturnResult(sqlxmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO keywords").
		WillReturnResult(sqlxmock.NewResult(1, 1))

	rows := sqlxmock.NewRows([]string{"id", "keyword"}).
		AddRow(1, "go")

	mock.ExpectQuery("SELECT id, keyword").
		WillReturnRows(rows)

	mock.ExpectExec("INSERT INTO comic_keywords").
		WillReturnResult(sqlxmock.NewResult(1, 1))

	mock.ExpectCommit()

	err := db.Add(context.Background(), comic)
	require.NoError(t, err)
}

func TestDB_Add_Error_NoRetry(t *testing.T) {
	db, mock := newTestDB(t)

	comic := core.Comics{
		ID:    1,
		URL:   "url",
		Words: []string{"go"},
	}

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO comics").
		WillReturnError(errors.New("some db error"))
	mock.ExpectRollback()

	err := db.Add(context.Background(), comic)
	require.Error(t, err)
}

func TestDB_Stats_Success(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM comic_keywords").
		WillReturnRows(sqlxmock.NewRows([]string{"count"}).AddRow(10))

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM keywords").
		WillReturnRows(sqlxmock.NewRows([]string{"count"}).AddRow(5))

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM comics").
		WillReturnRows(sqlxmock.NewRows([]string{"count"}).AddRow(3))

	stats, err := db.Stats(context.Background())

	require.NoError(t, err)
	require.Equal(t, 10, stats.WordsTotal)
	require.Equal(t, 5, stats.WordsUnique)
	require.Equal(t, 3, stats.ComicsFetched)
}

func TestDB_Stats_Error(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectQuery("SELECT COUNT").
		WillReturnError(errors.New("fail"))

	_, err := db.Stats(context.Background())

	require.Error(t, err)
}

func TestDB_IDs_Success(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"id"}).
		AddRow(1).
		AddRow(2)

	mock.ExpectQuery("SELECT id FROM comics").
		WillReturnRows(rows)

	ids, err := db.IDs(context.Background())

	require.NoError(t, err)
	require.Equal(t, []int{1, 2}, ids)
}

func TestDB_IDs_Error(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectQuery("SELECT id FROM comics").
		WillReturnError(errors.New("fail"))

	_, err := db.IDs(context.Background())

	require.Error(t, err)
}

func TestDB_Drop_Success(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectBegin()

	mock.ExpectExec("TRUNCATE TABLE").
		WillReturnResult(sqlxmock.NewResult(1, 1))

	mock.ExpectCommit()

	err := db.Drop(context.Background())

	require.NoError(t, err)
}

func TestDB_Drop_Error(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectBegin()

	mock.ExpectExec("TRUNCATE TABLE").
		WillReturnError(errors.New("fail"))

	mock.ExpectRollback()

	err := db.Drop(context.Background())

	require.Error(t, err)
}
