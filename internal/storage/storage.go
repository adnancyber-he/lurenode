package storage

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/example/gohoneypot/internal/model"
)

type Store struct {
	path string
	mu   sync.Mutex
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	return &Store{path: path}, f.Close()
}

func (s *Store) Close() error { return nil }

func (s *Store) Store(ctx context.Context, e model.Event) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

func (s *Store) Events(ctx context.Context, limit int) ([]model.Event, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	f, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var events []model.Event
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var event model.Event
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			continue
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(events) > limit {
		events = events[len(events)-limit:]
	}
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events, nil
}

func (s *Store) Stats(ctx context.Context) (map[string]any, error) {
	events, err := s.Events(ctx, 1000)
	if err != nil {
		return nil, err
	}
	services := map[string]int{}
	sessions := map[string]struct{}{}
	for _, event := range events {
		services[event.Service]++
		if event.SessionID != "" {
			sessions[event.SessionID] = struct{}{}
		}
	}
	return map[string]any{"total_events": len(events), "total_sessions": len(sessions), "services": services}, nil
}

func (s *Store) JSONEvents(ctx context.Context, limit int) ([]byte, error) {
	events, err := s.Events(ctx, limit)
	if err != nil {
		return nil, err
	}
	return json.Marshal(events)
}
