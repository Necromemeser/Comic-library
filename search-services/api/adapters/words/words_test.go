package words_test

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

	"yadro.com/course/api/adapters/words"
	"yadro.com/course/api/core"
	wordspb "yadro.com/course/proto/words"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func init() {
	lis = bufconn.Listen(bufSize)
}

type fakeWordsServer struct {
	wordspb.UnimplementedWordsServer

	normErr error
	pingErr error
}

func (f *fakeWordsServer) Norm(ctx context.Context, req *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if f.normErr != nil {
		return nil, f.normErr
	}

	return &wordspb.WordsReply{
		Words: []string{"a", "b"},
	}, nil
}

func (f *fakeWordsServer) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.pingErr
}

func startServer(t *testing.T, f *fakeWordsServer) *grpc.ClientConn {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	server := grpc.NewServer()
	wordspb.RegisterWordsServer(server, f)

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

func newClient(t *testing.T, f *fakeWordsServer) *words.Client {
	conn := startServer(t, f)
	return words.NewClientFromConn(conn, slog.Default())
}

func TestNorm_Success(t *testing.T) {
	client := newClient(t, &fakeWordsServer{})

	res, err := client.Norm(context.Background(), "hello world")

	require.NoError(t, err)
	require.Equal(t, []string{"a", "b"}, res)
}

func TestPing(t *testing.T) {
	client := newClient(t, &fakeWordsServer{})

	err := client.Ping(context.Background())

	require.NoError(t, err)
}

func TestNorm_PhraseTooLarge(t *testing.T) {
	client := newClient(t, &fakeWordsServer{
		normErr: status.Error(codes.ResourceExhausted, "too big"),
	})

	_, err := client.Norm(context.Background(), "x")

	require.ErrorIs(t, err, core.ErrPhraseTooLarge)
}

func TestNorm_GenericError(t *testing.T) {
	client := newClient(t, &fakeWordsServer{
		normErr: status.Error(codes.Internal, "boom"),
	})

	_, err := client.Norm(context.Background(), "x")

	require.Error(t, err)
	require.NotErrorIs(t, err, core.ErrPhraseTooLarge)
}

func TestNorm_ResourceExhausted_ErrorMapping(t *testing.T) {
	client := newClient(t, &fakeWordsServer{
		normErr: status.Error(codes.ResourceExhausted, "too large input"),
	})

	_, err := client.Norm(context.Background(), "test phrase")

	require.Error(t, err)
	require.ErrorIs(t, err, core.ErrPhraseTooLarge)
}
