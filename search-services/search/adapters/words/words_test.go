package words_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/search/adapters/words"
	"yadro.com/course/search/core"
)

const bufSize = 1024 * 1024

type fakeWordsServer struct {
	wordspb.UnimplementedWordsServer

	wordsResp []string
	err       error
}

func (f *fakeWordsServer) Norm(ctx context.Context, req *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if f.err != nil {
		return nil, f.err
	}

	return &wordspb.WordsReply{
		Words: f.wordsResp,
	}, nil
}

func (f *fakeWordsServer) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func startServer(t *testing.T, srv wordspb.WordsServer) (*grpc.ClientConn, *grpc.Server) {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	s := grpc.NewServer()
	wordspb.RegisterWordsServer(s, srv)

	go func() {
		_ = s.Serve(lis)
	}()

	conn, err := grpc.NewClient(
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		s.Stop()
		_ = conn.Close()
	})

	return conn, s
}

func TestNorm_Success(t *testing.T) {
	server := &fakeWordsServer{
		wordsResp: []string{"a", "b"},
	}

	conn, _ := startServer(t, server)

	client := words.NewClientFromConn(conn, nil)

	res, err := client.Norm(context.Background(), "hello")

	require.NoError(t, err)
	require.Equal(t, []string{"a", "b"}, res)
}

func TestNorm_PhraseTooLarge(t *testing.T) {
	server := &fakeWordsServer{
		err: status.Error(codes.ResourceExhausted, "too big"),
	}

	conn, _ := startServer(t, server)

	client := words.NewClientFromConn(conn, nil)

	res, err := client.Norm(context.Background(), "x")

	require.Nil(t, res)
	require.ErrorIs(t, err, core.ErrPhraseTooLarge)
}

func TestNorm_GrpcError(t *testing.T) {
	server := &fakeWordsServer{
		err: errors.New("boom"),
	}

	conn, _ := startServer(t, server)

	client := words.NewClientFromConn(conn, nil)

	res, err := client.Norm(context.Background(), "x")

	require.Nil(t, res)
	require.Error(t, err)
}

func TestPing_Success(t *testing.T) {
	server := &fakeWordsServer{}

	conn, _ := startServer(t, server)

	client := words.NewClientFromConn(conn, nil)

	err := client.Ping(context.Background())

	require.NoError(t, err)
}
