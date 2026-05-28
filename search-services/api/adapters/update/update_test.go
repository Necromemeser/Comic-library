package update_test

import (
	"context"
	"net"
	"testing"

	"log/slog"

	"github.com/stretchr/testify/require"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	"yadro.com/course/api/adapters/update"
	"yadro.com/course/api/core"
	updatepb "yadro.com/course/proto/update"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func init() {
	lis = bufconn.Listen(bufSize)
}

type fakeUpdateServer struct {
	updatepb.UnimplementedUpdateServer

	pingErr   error
	statusErr error
	statsErr  error
	updateErr error
	dropErr   error

	statusResp *updatepb.StatusReply
	statsResp  *updatepb.StatsReply
}

func (f *fakeUpdateServer) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.pingErr
}

func (f *fakeUpdateServer) Status(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatusReply, error) {
	if f.statusErr != nil {
		return nil, f.statusErr
	}
	return f.statusResp, nil
}

func (f *fakeUpdateServer) Stats(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatsReply, error) {
	if f.statsErr != nil {
		return nil, f.statsErr
	}
	return f.statsResp, nil
}

func (f *fakeUpdateServer) Update(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.updateErr
}

func (f *fakeUpdateServer) Drop(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.dropErr
}

func startServer(t *testing.T, f *fakeUpdateServer) *grpc.ClientConn {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	server := grpc.NewServer()
	updatepb.RegisterUpdateServer(server, f)

	go func() {
		_ = server.Serve(lis)
	}()

	t.Cleanup(func() {
		server.Stop()
	})

	conn, err := grpc.NewClient(
		"passthrough://bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})

	return conn
}

func newClient(t *testing.T, f *fakeUpdateServer) *update.Client {
	conn := startServer(t, f)
	return update.NewClientFromConn(conn, slog.Default())
}

func TestPing(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{})

	err := client.Ping(context.Background())
	require.NoError(t, err)
}

func TestStatus_Idle(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{
		statusResp: &updatepb.StatusReply{
			Status: updatepb.Status_STATUS_IDLE,
		},
	})

	st, err := client.Status(context.Background())

	require.NoError(t, err)
	require.Equal(t, core.StatusUpdateIdle, st)
}

func TestStatus_Running(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{
		statusResp: &updatepb.StatusReply{
			Status: updatepb.Status_STATUS_RUNNING,
		},
	})

	st, err := client.Status(context.Background())

	require.NoError(t, err)
	require.Equal(t, core.StatusUpdateRunning, st)
}

func TestStatus_Unknown(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{
		statusResp: &updatepb.StatusReply{
			Status: -1,
		},
	})

	_, err := client.Status(context.Background())
	require.Error(t, err)
}

func TestStats(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{
		statsResp: &updatepb.StatsReply{
			WordsTotal:    10,
			WordsUnique:   5,
			ComicsFetched: 7,
			ComicsTotal:   20,
		},
	})

	stats, err := client.Stats(context.Background())

	require.NoError(t, err)
	require.Equal(t, 10, stats.WordsTotal)
	require.Equal(t, 5, stats.WordsUnique)
	require.Equal(t, 7, stats.ComicsFetched)
	require.Equal(t, 20, stats.ComicsTotal)
}

func TestUpdate_FailedPrecondition(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{
		updateErr: status.Error(codes.FailedPrecondition, "already running"),
	})

	err := client.Update(context.Background())

	require.ErrorIs(t, err, core.ErrUpdateAccepted)
}

func TestDrop(t *testing.T) {
	client := newClient(t, &fakeUpdateServer{})

	err := client.Drop(context.Background())

	require.NoError(t, err)
}
