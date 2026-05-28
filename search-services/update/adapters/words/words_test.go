package words

import (
	"context"
	"errors"
	"net"
	"testing"

	"log/slog"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/update/core"
)

type fakeWordsServer struct {
	wordspb.UnimplementedWordsServer

	normResp *wordspb.WordsReply
	normErr  error
	pingErr  error
}

func (f *fakeWordsServer) Norm(ctx context.Context, req *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if f.normErr != nil {
		return nil, f.normErr
	}
	return f.normResp, nil
}

func (f *fakeWordsServer) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.pingErr
}

func startWordsServer(t *testing.T, srv wordspb.WordsServer) *grpc.ClientConn {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	grpcServer := grpc.NewServer()
	wordspb.RegisterWordsServer(grpcServer, srv)

	go func() {
		_ = grpcServer.Serve(lis)
	}()

	conn, err := grpc.NewClient(
		lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		grpcServer.Stop()
		_ = conn.Close()
	})

	return conn
}

func TestNorm_Success(t *testing.T) {
	fake := &fakeWordsServer{
		normResp: &wordspb.WordsReply{
			Words: []string{"hello", "world"},
		},
	}

	conn := startWordsServer(t, fake)

	client := &Client{
		log:    slog.Default(),
		client: wordspb.NewWordsClient(conn),
	}

	res, err := client.Norm(context.Background(), "hello world")

	require.NoError(t, err)
	require.Equal(t, []string{"hello", "world"}, res)
}

func TestNorm_TooLarge(t *testing.T) {
	st := status.Error(codes.ResourceExhausted, "too big")

	fake := &fakeWordsServer{
		normErr: st,
	}

	conn := startWordsServer(t, fake)

	client := &Client{
		log:    slog.Default(),
		client: wordspb.NewWordsClient(conn),
	}

	res, err := client.Norm(context.Background(), "x")

	require.Nil(t, res)
	require.ErrorIs(t, err, core.ErrPhraseTooLarge)
}

func TestNorm_OtherError(t *testing.T) {
	fake := &fakeWordsServer{
		normErr: errors.New("boom"),
	}

	conn := startWordsServer(t, fake)

	client := &Client{
		log:    slog.Default(),
		client: wordspb.NewWordsClient(conn),
	}

	res, err := client.Norm(context.Background(), "x")

	require.Nil(t, res)
	require.Error(t, err)
}

func TestPing(t *testing.T) {
	fake := &fakeWordsServer{}

	conn := startWordsServer(t, fake)

	client := &Client{
		log:    slog.Default(),
		client: wordspb.NewWordsClient(conn),
	}

	err := client.Ping(context.Background())

	require.NoError(t, err)
}

type fakeWordsClient struct {
	wordspb.WordsClient
	normFunc func(ctx context.Context, in *wordspb.WordsRequest, opts ...grpc.CallOption) (*wordspb.WordsReply, error)
}

func (f *fakeWordsClient) Norm(ctx context.Context, in *wordspb.WordsRequest, opts ...grpc.CallOption) (*wordspb.WordsReply, error) {
	return f.normFunc(ctx, in, opts...)
}

func TestNorm_ResourceExhausted(t *testing.T) {
	client := Client{
		log: slog.Default(),
		client: &fakeWordsClient{
			normFunc: func(ctx context.Context, in *wordspb.WordsRequest, opts ...grpc.CallOption) (*wordspb.WordsReply, error) {
				return nil, status.Error(codes.ResourceExhausted, "too large")
			},
		},
	}

	res, err := client.Norm(context.Background(), "big phrase")

	require.ErrorIs(t, err, core.ErrPhraseTooLarge)
	require.Nil(t, res)
}
