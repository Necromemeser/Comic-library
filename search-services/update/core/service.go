package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
)

type Service struct {
	log           *slog.Logger
	db            DB
	xkcd          XKCD
	words         Words
	publisher     EventPublisher
	concurrency   int
	maxPhraseSize int
	updating      atomic.Bool
}

func NewService(
	log *slog.Logger, db DB, xkcd XKCD, words Words, publisher EventPublisher, concurrency int, maxPhraseSize int,
) (*Service, error) {
	if concurrency < 1 {
		return nil, fmt.Errorf("wrong concurrency specified: %d", concurrency)
	}
	return &Service{
		log:           log,
		db:            db,
		xkcd:          xkcd,
		words:         words,
		publisher:     publisher,
		concurrency:   concurrency,
		maxPhraseSize: maxPhraseSize,
	}, nil
}

func (s *Service) Update(ctx context.Context) error {
	if !s.updating.CompareAndSwap(false, true) {
		return ErrAlreadyRunning
	}

	defer s.updating.Store(false)

	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return fmt.Errorf("failed to get last id: %w", err)
	}

	// Переменная для отслеживания количества ошибок
	var failed int64

	// Количество воркеров
	workers := s.concurrency

	jobs := make(chan int, workers)
	var wg sync.WaitGroup

	// Воркеры
	for range workers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for id := range jobs {
				if ctx.Err() != nil {
					return
				}

				if err := s.processComic(ctx, id); err != nil {
					atomic.AddInt64(&failed, 1)
					s.log.Error("failed to process comic", "id", id, "error", err)
				}
			}
		}()
	}

	// Генерация задач
	for id := 1; id <= lastID; id++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case jobs <- id:
		}
	}

	close(jobs)
	wg.Wait()

	s.log.Info("Info about fetched comics", "fetchedOK", lastID-int(failed), "failed", failed)

	if err := s.publisher.PublishDBUpdated(ctx); err != nil {
		s.log.Error("failed to publish db updated event", "error", err)
	} else {
		s.log.Info("db updated event published")
	}

	if failed > 0 {
		return fmt.Errorf("update finished with errors")
	}

	return nil
}

func (s *Service) processComic(ctx context.Context, id int) error {
	// Получаем комикс
	comic, err := s.xkcd.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			s.log.Debug("skipping missing comic", "id", id)
			return nil
		}
		return fmt.Errorf("xkcd get failed: %w", err)
	}

	text := strings.Join([]string{
		comic.Title,
		comic.SafeTitle,
		comic.Transcript,
		comic.Alt,
	}, " ")

	// Пришлось добавить переменную maxPhraseSize в конфиг,
	// чтобы ограничить размеры текста
	text = limitTextSize(text, s.maxPhraseSize)

	// Нормализация
	words, err := s.words.Norm(ctx, text)
	if err != nil {
		return fmt.Errorf("words norm failed: %w", err)
	}

	// Сохранение
	err = s.db.Add(ctx, Comics{
		ID:    comic.ID,
		URL:   comic.URL,
		Words: words,
	})
	if err != nil {
		return fmt.Errorf("db add failed: %w", err)
	}

	return nil
}

func limitTextSize(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}

	runes := []rune(text)
	result := make([]rune, 0, len(runes))

	size := 0
	for _, r := range runes {
		rSize := len(string(r))
		if size+rSize > maxBytes {
			break
		}
		result = append(result, r)
		size += rSize
	}

	return string(result)
}

func (s *Service) Stats(ctx context.Context) (ServiceStats, error) {
	dbStats, err := s.db.Stats(ctx)
	if err != nil {
		s.log.Error("failed to load db stats", "error: ", err)
		return ServiceStats{}, err
	}

	comicsTotal, err := s.xkcd.LastID(ctx)

	// на 404 комикса нет, но он учитывается в параметре num в https://xkcd.com/info.0.json
	// Если не учитывать это, то значение comicsTotal не будет равно количеству комиксов в БД
	comicsTotal--
	if err != nil {
		s.log.Error("failed to load xkcd stats", "error: ", err)
		return ServiceStats{}, err
	}

	return ServiceStats{
		DBStats:     dbStats,
		ComicsTotal: comicsTotal,
	}, nil

}

func (s *Service) Status(ctx context.Context) ServiceStatus {
	if s.updating.Load() {
		return StatusRunning
	}
	return StatusIdle
}

func (s *Service) Drop(ctx context.Context) error {
	err := s.db.Drop(ctx)
	if err != nil {
		s.log.Error("failed to drop db", "error: ", err)
		return err
	}

	if err := s.publisher.PublishDBUpdated(ctx); err != nil {
		s.log.Error("failed to publish db updated event", "error", err)
	} else {
		s.log.Info("db updated event published")
	}

	return nil
}
