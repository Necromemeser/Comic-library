package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/core"
)

func NewServer(service core.Searcher) *Server {
	return &Server{service: service}
}

type Server struct {
	searchpb.UnimplementedSearchServer
	service core.Searcher
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return nil, nil
}

func (s *Server) Search(ctx context.Context, in *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	limit := in.GetLimit()
	if limit <= 0 {
		limit = 10
	}

	comics, total, err := s.service.Search(ctx, in.GetPhrase(), limit)
	if err != nil {
		return nil, err
	}

	resp := &searchpb.SearchResponse{
		Total:  total,
		Comics: make([]*searchpb.Comic, 0, len(comics)),
	}

	for _, c := range comics {
		resp.Comics = append(resp.Comics, &searchpb.Comic{
			Id:  int32(c.ID),
			Url: c.URL,
		})
	}

	return resp, nil
}

func (s *Server) IndexSearch(ctx context.Context, in *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	limit := in.GetLimit()
	if limit <= 0 {
		limit = 10
	}

	comics, total, err := s.service.IndexSearch(ctx, in.GetPhrase(), limit)
	if err != nil {
		return nil, err
	}

	resp := &searchpb.SearchResponse{
		Total:  total,
		Comics: make([]*searchpb.Comic, 0, len(comics)),
	}

	for _, c := range comics {
		resp.Comics = append(resp.Comics, &searchpb.Comic{
			Id:  int32(c.ID),
			Url: c.URL,
		})
	}

	return resp, nil
}
