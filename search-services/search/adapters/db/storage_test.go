package db

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	sqlxmock "github.com/zhashkevych/go-sqlxmock"
)

func newTestDB(t *testing.T) (*DB, sqlxmock.Sqlmock) {
	db, mock, err := sqlxmock.Newx()
	require.NoError(t, err)

	return &DB{
		log:  slog.Default(),
		conn: db,
	}, mock
}

func TestDB_Search_Success(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"id", "url"}).
		AddRow(1, "u1").
		AddRow(2, "u2")

	mock.ExpectQuery("SELECT c.id, c.url").
		WillReturnRows(rows)

	res, total, err := db.Search(context.Background(), []string{"go"}, 10)

	require.NoError(t, err)
	require.Equal(t, int32(2), total)
	require.Len(t, res, 2)
	require.Equal(t, 1, res[0].ID)
	require.Equal(t, "u1", res[0].URL)
}

func TestDB_Search_QueryError(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectQuery("SELECT c.id, c.url").
		WillReturnError(errors.New("db fail"))

	res, total, err := db.Search(context.Background(), []string{"go"}, 10)

	require.Error(t, err)
	require.Nil(t, res)
	require.Equal(t, int32(0), total)
}

func TestDB_Search_ScanError(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"id", "url"}).
		AddRow("bad", "u1") // id должен быть int

	mock.ExpectQuery("SELECT c.id, c.url").
		WillReturnRows(rows)

	res, total, err := db.Search(context.Background(), []string{"go"}, 10)

	require.Error(t, err)
	require.Nil(t, res)
	require.Equal(t, int32(0), total)
}

func TestDB_GetAllComicKeywords_Success(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"comic_id", "keyword"}).
		AddRow(1, "go").
		AddRow(2, "test")

	mock.ExpectQuery("SELECT ck.comic_id").
		WillReturnRows(rows)

	res, err := db.GetAllComicKeywords(context.Background())

	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Equal(t, 1, res[0].ComicID)
	require.Equal(t, "go", res[0].Keyword)
}

func TestDB_GetAllComicKeywords_ScanError(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"comic_id", "keyword"}).
		AddRow("bad", "go")

	mock.ExpectQuery("SELECT ck.comic_id").
		WillReturnRows(rows)

	res, err := db.GetAllComicKeywords(context.Background())

	require.Error(t, err)
	require.Nil(t, res)
}

func TestDB_GetComicsByIDs_Success(t *testing.T) {
	db, mock := newTestDB(t)

	rows := sqlxmock.NewRows([]string{"id", "url"}).
		AddRow(1, "u1").
		AddRow(2, "u2")

	mock.ExpectQuery("SELECT id, url").
		WillReturnRows(rows)

	res, err := db.GetComicsByIDs(context.Background(), []int{1, 2})

	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Equal(t, 1, res[0].ID)
}

func TestDB_GetComicsByIDs_Empty(t *testing.T) {
	db, _ := newTestDB(t)

	res, err := db.GetComicsByIDs(context.Background(), []int{})

	require.NoError(t, err)
	require.Nil(t, res)
}

func TestDB_GetComicsByIDs_QueryError(t *testing.T) {
	db, mock := newTestDB(t)

	mock.ExpectQuery("SELECT id, url").
		WillReturnError(errors.New("fail"))

	res, err := db.GetComicsByIDs(context.Background(), []int{1})

	require.Error(t, err)
	require.Nil(t, res)
}
