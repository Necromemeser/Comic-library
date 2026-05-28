package core_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/update/core"
	"yadro.com/course/update/core/mocks"
)

func newService(t *testing.T) (*core.Service, *mocks.MockDB, *mocks.MockXKCD, *mocks.MockWords, *mocks.MockEventPublisher) {
	ctrl := gomock.NewController(t)

	db := mocks.NewMockDB(ctrl)
	xkcd := mocks.NewMockXKCD(ctrl)
	words := mocks.NewMockWords(ctrl)
	pub := mocks.NewMockEventPublisher(ctrl)

	s, err := core.NewService(
		slog.Default(),
		db,
		xkcd,
		words,
		pub,
		2,
		1000,
	)
	require.NoError(t, err)

	return s, db, xkcd, words, pub
}

func TestUpdate_Success(t *testing.T) {
	s, db, xkcd, words, pub := newService(t)
	ctx := context.Background()

	xkcd.EXPECT().
		LastID(ctx).
		Return(2, nil)

	xkcd.EXPECT().
		Get(ctx, 1).
		Return(core.XKCDInfo{}, nil)

	xkcd.EXPECT().
		Get(ctx, 2).
		Return(core.XKCDInfo{}, nil)

	words.EXPECT().
		Norm(gomock.Any(), gomock.Any()).
		Return([]string{"a"}, nil).
		Times(2)

	db.EXPECT().
		Add(gomock.Any(), gomock.Any()).
		Return(nil).
		Times(2)

	pub.EXPECT().
		PublishDBUpdated(ctx).
		Return(nil)

	err := s.Update(ctx)
	require.NoError(t, err)
}

func TestUpdate_PublisherError(t *testing.T) {
	s, db, xkcd, words, pub := newService(t)
	ctx := context.Background()

	xkcd.EXPECT().
		LastID(ctx).
		Return(1, nil)

	xkcd.EXPECT().
		Get(ctx, 1).
		Return(core.XKCDInfo{}, nil)

	words.EXPECT().
		Norm(gomock.Any(), gomock.Any()).
		Return([]string{"a"}, nil)

	db.EXPECT().
		Add(gomock.Any(), gomock.Any()).
		Return(nil)

	pub.EXPECT().
		PublishDBUpdated(ctx).
		Return(errors.New("nats down"))

	err := s.Update(ctx)
	require.NoError(t, err)
}

func TestUpdate_LastIDError(t *testing.T) {
	s, _, xkcd, _, _ := newService(t)
	ctx := context.Background()

	xkcd.EXPECT().
		LastID(ctx).
		Return(0, errors.New("fail"))

	err := s.Update(ctx)
	require.Error(t, err)
}

func TestDrop_Success(t *testing.T) {
	s, db, _, _, pub := newService(t)
	ctx := context.Background()

	db.EXPECT().
		Drop(ctx).
		Return(nil)

	pub.EXPECT().
		PublishDBUpdated(ctx).
		Return(nil)

	err := s.Drop(ctx)
	require.NoError(t, err)
}

func TestDrop_DBError(t *testing.T) {
	s, db, _, _, _ := newService(t)
	ctx := context.Background()

	db.EXPECT().
		Drop(ctx).
		Return(errors.New("db error"))

	err := s.Drop(ctx)
	require.Error(t, err)
}

func TestStats_Success(t *testing.T) {
	s, db, xkcd, _, _ := newService(t)
	ctx := context.Background()

	db.EXPECT().
		Stats(ctx).
		Return(core.DBStats{
			WordsTotal:    10,
			WordsUnique:   5,
			ComicsFetched: 3,
		}, nil)

	xkcd.EXPECT().
		LastID(ctx).
		Return(100, nil)

	stats, err := s.Stats(ctx)

	require.NoError(t, err)
	require.Equal(t, 99, stats.ComicsTotal)
	require.Equal(t, 10, stats.WordsTotal)
	require.Equal(t, 5, stats.WordsUnique)
	require.Equal(t, 3, stats.ComicsFetched)
}

func TestStats_DBError(t *testing.T) {
	s, db, _, _, _ := newService(t)
	ctx := context.Background()

	db.EXPECT().
		Stats(ctx).
		Return(core.DBStats{}, errors.New("db fail"))

	_, err := s.Stats(ctx)

	require.Error(t, err)
}

func TestStats_XKCD_Error(t *testing.T) {
	s, db, xkcd, _, _ := newService(t)
	ctx := context.Background()

	db.EXPECT().
		Stats(ctx).
		Return(core.DBStats{
			WordsTotal:  1,
			WordsUnique: 1,
		}, nil)

	xkcd.EXPECT().
		LastID(ctx).
		Return(0, errors.New("xkcd fail"))

	_, err := s.Stats(ctx)

	require.Error(t, err)
}
