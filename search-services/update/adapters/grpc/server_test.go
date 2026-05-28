package grpc_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	updatepb "yadro.com/course/proto/update"
	updategrpc "yadro.com/course/update/adapters/grpc"
	"yadro.com/course/update/core"
	"yadro.com/course/update/core/mocks"
)

func newServer(t *testing.T) (*updategrpc.Server, *mocks.MockUpdater) {
	ctrl := gomock.NewController(t)

	service := mocks.NewMockUpdater(ctrl)

	srv := updategrpc.NewServer(service)

	return srv, service
}

func TestStatus_Running(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Status(ctx).
		Return(core.StatusRunning)

	resp, err := srv.Status(ctx, &emptypb.Empty{})

	require.NoError(t, err)
	require.Equal(t, updatepb.Status_STATUS_RUNNING, resp.Status)
}

func TestStatus_Idle(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Status(ctx).
		Return(core.ServiceStatus("unknown"))

	resp, err := srv.Status(ctx, &emptypb.Empty{})

	require.NoError(t, err)
	require.Equal(t, updatepb.Status_STATUS_IDLE, resp.Status)
}

func TestUpdate_Success(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Update(ctx).
		Return(nil)

	resp, err := srv.Update(ctx, &emptypb.Empty{})

	require.NoError(t, err)
	require.IsType(t, &emptypb.Empty{}, resp)
}

func TestUpdate_AlreadyRunning(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Update(ctx).
		Return(core.ErrAlreadyRunning)

	resp, err := srv.Update(ctx, &emptypb.Empty{})

	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestUpdate_InternalError(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Update(ctx).
		Return(errors.New("boom"))

	resp, err := srv.Update(ctx, &emptypb.Empty{})

	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}

func TestStats_Success(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Stats(gomock.Any()).
		Return(core.ServiceStats{
			DBStats: core.DBStats{
				WordsTotal:    10,
				WordsUnique:   5,
				ComicsFetched: 3,
			},
			ComicsTotal: 100,
		}, nil)

	resp, err := srv.Stats(ctx, &emptypb.Empty{})

	require.NoError(t, err)
	require.Equal(t, int64(10), resp.WordsTotal)
	require.Equal(t, int64(5), resp.WordsUnique)
	require.Equal(t, int64(3), resp.ComicsFetched)
	require.Equal(t, int64(100), resp.ComicsTotal)
}

func TestStats_Error(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Stats(ctx).
		Return(core.ServiceStats{}, errors.New("db fail"))

	resp, err := srv.Stats(ctx, &emptypb.Empty{})

	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}

func TestDrop_Success(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Drop(ctx).
		Return(nil)

	resp, err := srv.Drop(ctx, &emptypb.Empty{})

	require.NoError(t, err)
	require.IsType(t, &emptypb.Empty{}, resp)
}

func TestDrop_Error(t *testing.T) {
	srv, service := newServer(t)
	ctx := context.Background()

	service.EXPECT().
		Drop(ctx).
		Return(errors.New("fail"))

	resp, err := srv.Drop(ctx, &emptypb.Empty{})

	require.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.Internal, st.Code())
}
