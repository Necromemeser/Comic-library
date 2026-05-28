package search

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/api/core"
	searchpb "yadro.com/course/proto/search"
)

type Client struct {
	log    *slog.Logger
	client searchpb.SearchClient
}

func NewClient(address string, log *slog.Logger, concurrency int, rate int) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{
		client: searchpb.NewSearchClient(conn),
		log:    log,
	}, nil
}

func NewClientFromConn(conn *grpc.ClientConn, log *slog.Logger) *Client {
	return &Client{
		log:    log,
		client: searchpb.NewSearchClient(conn),
	}
}

func (c *Client) Search(ctx context.Context, phrase string, limit int32) ([]*core.Comics, int32, error) {
	req := &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  limit,
	}

	c.log.Debug("SEARCH INFO", "phrase", phrase, "limit", limit)

	resp, err := c.client.Search(ctx, req)
	if err != nil {
		c.log.Error("search rpc failed", "error", err)
		return nil, 0, err
	}

	c.log.Debug("SEARCH RESPONSE",
		"comics_len", len(resp.GetComics()),
		"total", resp.GetTotal(),
	)

	result := make([]*core.Comics, 0, len(resp.Comics))

	for _, comic := range resp.Comics {
		result = append(result, &core.Comics{
			ID:  int(comic.Id),
			URL: comic.Url,
		})
	}

	return result, resp.Total, nil
}

func (c *Client) IndexSearch(ctx context.Context, phrase string, limit int32) ([]*core.Comics, int32, error) {
	req := &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  limit,
	}

	c.log.Debug("INDEX SEARCH INFO", "phrase", phrase, "limit", limit)

	resp, err := c.client.IndexSearch(ctx, req)
	if err != nil {
		c.log.Error("index search rpc failed", "error", err)
		return nil, 0, err
	}

	c.log.Debug("INDEX SEARCH RESPONSE",
		"comics_len", len(resp.GetComics()),
		"total", resp.GetTotal(),
	)

	result := make([]*core.Comics, 0, len(resp.Comics))

	for _, comic := range resp.Comics {
		result = append(result, &core.Comics{
			ID:  int(comic.Id),
			URL: comic.Url,
		})
	}

	return result, resp.Total, nil
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	if err != nil {
		c.log.Error("search service ping failed", "error", err)
	}
	return err
}
