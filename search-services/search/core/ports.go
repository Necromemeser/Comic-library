package core

import (
	"context"
)

type Searcher interface {
	Search(context.Context, string, int32) ([]Comics, int32, error)
	IndexSearch(context.Context, string, int32) ([]Comics, int32, error)
}

type DB interface {
	Search(context.Context, []string, int32) ([]Comics, int32, error)
	GetAllComicKeywords(context.Context) ([]ComicKeyword, error)
	GetComicsByIDs(context.Context, []int) ([]Comics, error)
}

type Words interface {
	Norm(context.Context, string) ([]string, error)
}
