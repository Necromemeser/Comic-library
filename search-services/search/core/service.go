package core

import (
	"context"
	"log/slog"
	"sort"
	"sync/atomic"
)

type Service struct {
	log           *slog.Logger
	db            DB
	words         Words
	maxPhraseSize int

	index atomic.Value
}

func (s *Service) Search(ctx context.Context, phrase string, limit int32) ([]Comics, int32, error) {
	// LOG
	s.log.Debug("Starting search", "phrase", phrase, "limit", limit)

	// Нормализация
	normedPhrase, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("Error while normalizing search phrase", "error", err)
		return nil, 0, err
	}

	// LOG
	s.log.Debug("After normalizing", "normed phrase", normedPhrase)

	// Поиск
	comics, total, err := s.db.Search(ctx, normedPhrase, limit)
	if err != nil {
		s.log.Error("Error while searching comics", "error", err)
		return nil, 0, err
	}

	s.log.Debug("After searching", "comics", comics, "total", total)

	return comics, total, nil
}

func (s *Service) IndexSearch(ctx context.Context, phrase string, limit int32) ([]Comics, int32, error) {
	s.log.Debug("Starting INDEX search", "phrase", phrase, "limit", limit)

	// Нормализация
	normedPhrase, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("Error while normalizing search phrase", "error", err)
		return nil, 0, err
	}

	s.log.Debug("After normalizing", "normed phrase", normedPhrase)

	// Достаём индекс
	raw := s.index.Load()
	if raw == nil {
		s.log.Warn("index is empty")
		return nil, 0, nil
	}

	index := raw.(map[string]map[int]struct{})

	// Считаем релевантность
	score := make(map[int]int)

	for _, word := range normedPhrase {
		if ids, ok := index[word]; ok {
			for id := range ids {
				score[id]++
			}
		}
	}

	// Сортировка
	type pair struct {
		id    int
		score int
	}

	var pairs []pair
	for id, sc := range score {
		pairs = append(pairs, pair{id: id, score: sc})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].score > pairs[j].score
	})

	// Limit
	if int(limit) < len(pairs) {
		pairs = pairs[:limit]
	}

	// Достаём комиксы из БД
	ids := make([]int, 0, len(pairs))
	for _, p := range pairs {
		ids = append(ids, p.id)
	}

	comics, err := s.db.GetComicsByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	total := int32(len(score))

	s.log.Debug("After index search", "comics", comics, "total", total)

	return comics, total, nil
}

func (s *Service) BuildIndex(ctx context.Context) error {
	rows, err := s.db.GetAllComicKeywords(ctx)
	if err != nil {
		return err
	}

	newIndex := make(map[string]map[int]struct{})

	for _, row := range rows {
		if newIndex[row.Keyword] == nil {
			newIndex[row.Keyword] = make(map[int]struct{})
		}
		newIndex[row.Keyword][row.ComicID] = struct{}{}
	}

	s.index.Store(newIndex)
	return nil
}

func NewService(
	log *slog.Logger, db DB, words Words, maxPhraseSize int,
) (*Service, error) {
	return &Service{
		log:           log,
		db:            db,
		words:         words,
		maxPhraseSize: maxPhraseSize,
	}, nil
}

func (s *Service) SetIndexForTest(idx map[string]map[int]struct{}) {
	s.index.Store(idx)
}

func (s *Service) GetIndexForTest() map[string]map[int]struct{} {
	raw := s.index.Load()
	if raw == nil {
		return nil
	}
	return raw.(map[string]map[int]struct{})
}
