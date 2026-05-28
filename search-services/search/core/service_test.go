package core_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/search/core"
	"yadro.com/course/search/core/mocks"
)

func newService(t *testing.T) (*core.Service, *mocks.MockDB, *mocks.MockWords) {
	ctrl := gomock.NewController(t)

	mockDB := mocks.NewMockDB(ctrl)
	mockWords := mocks.NewMockWords(ctrl)

	service, err := core.NewService(
		slog.Default(),
		mockDB,
		mockWords,
		1000,
	)
	require.NoError(t, err)

	return service, mockDB, mockWords
}

func TestSearch_Success(t *testing.T) {
	s, db, words := newService(t)
	ctx := context.Background()

	phrase := "hello world"
	norm := []string{"hello", "world"}
	limit := int32(10)

	expectedComics := []core.Comics{
		{ID: 1},
	}

	words.EXPECT().
		Norm(ctx, phrase).
		Return(norm, nil)

	db.EXPECT().
		Search(ctx, norm, limit).
		Return(expectedComics, int32(1), nil)

	comics, total, err := s.Search(ctx, phrase, limit)

	require.NoError(t, err)
	require.Equal(t, int32(1), total)
	require.Equal(t, expectedComics, comics)
}

func TestSearch_NormError(t *testing.T) {
	s, _, words := newService(t)
	ctx := context.Background()

	words.EXPECT().
		Norm(ctx, gomock.Any()).
		Return(nil, assertErr())

	_, _, err := s.Search(ctx, "test", 10)

	require.Error(t, err)
}

func TestSearch_DBError(t *testing.T) {
	s, db, words := newService(t)
	ctx := context.Background()

	norm := []string{"test"}

	words.EXPECT().
		Norm(ctx, gomock.Any()).
		Return(norm, nil)

	db.EXPECT().
		Search(ctx, norm, int32(10)).
		Return(nil, int32(0), assertErr())

	_, _, err := s.Search(ctx, "test", 10)

	require.Error(t, err)
}

func TestIndexSearch_EmptyIndex(t *testing.T) {
	s, _, words := newService(t)
	ctx := context.Background()

	words.EXPECT().
		Norm(ctx, gomock.Any()).
		Return([]string{"test"}, nil)

	comics, total, err := s.IndexSearch(ctx, "test", 10)

	require.NoError(t, err)
	require.Nil(t, comics)
	require.Equal(t, int32(0), total)
}

func TestIndexSearch_Success(t *testing.T) {
	s, db, words := newService(t)
	ctx := context.Background()

	index := map[string]map[int]struct{}{
		"hello": {1: {}, 2: {}},
		"world": {2: {}, 3: {}},
	}

	s.SetIndexForTest(index)

	words.EXPECT().
		Norm(ctx, "hello world").
		Return([]string{"hello", "world"}, nil)

	db.EXPECT().
		GetComicsByIDs(ctx, gomock.Any()).
		Return([]core.Comics{
			{ID: 2},
			{ID: 1},
		}, nil)

	comics, total, err := s.IndexSearch(ctx, "hello world", 2)

	require.NoError(t, err)
	require.Equal(t, int32(3), total)
	require.Len(t, comics, 2)
}

func TestBuildIndex_Success(t *testing.T) {
	s, db, _ := newService(t)
	ctx := context.Background()

	rows := []core.ComicKeyword{
		{Keyword: "a", ComicID: 1},
		{Keyword: "a", ComicID: 2},
		{Keyword: "b", ComicID: 2},
	}

	db.EXPECT().
		GetAllComicKeywords(ctx).
		Return(rows, nil)

	err := s.BuildIndex(ctx)
	require.NoError(t, err)

	index := s.GetIndexForTest()
	require.NotNil(t, index)

	require.Contains(t, index["a"], 1)
	require.Contains(t, index["a"], 2)
	require.Contains(t, index["b"], 2)
}

func assertErr() error {
	return errors.New("test error")
}
