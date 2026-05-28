package search_test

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

	"yadro.com/course/api/adapters/search"
	searchpb "yadro.com/course/proto/search"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func init() {
	lis = bufconn.Listen(bufSize)
}

type fakeSearchServer struct {
	searchpb.UnimplementedSearchServer

	searchResp      *searchpb.SearchResponse
	indexSearchResp *searchpb.SearchResponse
	err             error
}

func (f *fakeSearchServer) Search(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.searchResp, nil
}

func (f *fakeSearchServer) IndexSearch(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.indexSearchResp, nil
}

func (f *fakeSearchServer) Ping(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &emptypb.Empty{}, nil
}

func startServer(t *testing.T, f *fakeSearchServer) *grpc.ClientConn {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	server := grpc.NewServer()
	searchpb.RegisterSearchServer(server, f)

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

func TestClient_Search_Success(t *testing.T) {
	fake := &fakeSearchServer{
		searchResp: &searchpb.SearchResponse{
			Comics: []*searchpb.Comic{
				{Id: 1, Url: "url1"},
				{Id: 2, Url: "url2"},
			},
			Total: 2,
		},
	}

	conn := startServer(t, fake)

	client := search.NewClientFromConn(conn, slog.Default()) // см. ниже fix

	res, total, err := client.Search(context.Background(), "test", 10)

	require.NoError(t, err)
	require.Equal(t, int32(2), total)
	require.Len(t, res, 2)
	require.Equal(t, 1, res[0].ID)
	require.Equal(t, "url1", res[0].URL)
}

func TestClient_IndexSearch_Success(t *testing.T) {
	fake := &fakeSearchServer{
		indexSearchResp: &searchpb.SearchResponse{
			Comics: []*searchpb.Comic{
				{Id: 10, Url: "a"},
			},
			Total: 1,
		},
	}

	conn := startServer(t, fake)

	client := search.NewClientFromConn(conn, slog.Default())

	res, total, err := client.IndexSearch(context.Background(), "test", 10)

	require.NoError(t, err)
	require.Equal(t, int32(1), total)
	require.Len(t, res, 1)
}

func TestClient_Ping_Error(t *testing.T) {
	fake := &fakeSearchServer{
		err: status.Error(codes.Canceled, "client closed"),
	}

	conn := startServer(t, fake)

	client := search.NewClientFromConn(conn, slog.Default())

	err := client.Ping(context.Background())

	require.Error(t, err)
}
