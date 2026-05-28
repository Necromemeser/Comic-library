package grpc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	searchpb "yadro.com/course/proto/search"
	searchgrpc "yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/core"
	"yadro.com/course/search/core/mocks"
)

func newServer(t *testing.T) (*searchgrpc.Server, *mocks.MockSearcher) {
	ctrl := gomock.NewController(t)

	service := mocks.NewMockSearcher(ctrl)

	srv := searchgrpc.NewServer(service)

	return srv, service
}

func TestSearch_Success(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Search(ctx, "hello", int32(5)).
		Return([]core.Comics{
			{ID: 1, URL: "u1"},
			{ID: 2, URL: "u2"},
		}, int32(2), nil)

	req := &searchpb.SearchRequest{
		Phrase: "hello",
		Limit:  5,
	}

	resp, err := srv.Search(ctx, req)

	require.NoError(t, err)
	require.Equal(t, int32(2), resp.Total)
	require.Len(t, resp.Comics, 2)
	require.Equal(t, int32(1), resp.Comics[0].Id)
	require.Equal(t, "u1", resp.Comics[0].Url)
}

func TestSearch_DefaultLimit(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Search(ctx, "test", int32(10)).
		Return([]core.Comics{}, int32(0), nil)

	req := &searchpb.SearchRequest{
		Phrase: "test",
		Limit:  0,
	}

	_, err := srv.Search(ctx, req)

	require.NoError(t, err)
}

func TestSearch_Error(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Search(ctx, "fail", int32(10)).
		Return(nil, int32(0), errors.New("boom"))

	req := &searchpb.SearchRequest{
		Phrase: "fail",
		Limit:  0,
	}

	resp, err := srv.Search(ctx, req)

	require.Error(t, err)
	require.Nil(t, resp)
}

func TestIndexSearch_Success(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		IndexSearch(ctx, "x", int32(3)).
		Return([]core.Comics{
			{ID: 10, URL: "url"},
		}, int32(1), nil)

	req := &searchpb.SearchRequest{
		Phrase: "x",
		Limit:  3,
	}

	resp, err := srv.IndexSearch(ctx, req)

	require.NoError(t, err)
	require.Equal(t, int32(1), resp.Total)
	require.Len(t, resp.Comics, 1)
}

func TestIndexSearch_DefaultLimit(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		IndexSearch(ctx, "x", int32(10)).
		Return([]core.Comics{}, int32(0), nil)

	req := &searchpb.SearchRequest{
		Phrase: "x",
		Limit:  0,
	}

	_, err := srv.IndexSearch(ctx, req)

	require.NoError(t, err)
}

func TestPing(t *testing.T) {
	srv, _ := newServer(t)

	resp, err := srv.Ping(context.Background(), nil)

	require.NoError(t, err)
	require.Nil(t, resp)
}
