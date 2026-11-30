// Package session persists a conversation's history to disk as JSON so it
// can be resumed later, and lists what has been saved.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/vionarion/agent-harness/internal/provider"
)

// Session is one saved conversation.
type Session struct {
	ID        string             `json:"id"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Messages  []provider.Message `json:"messages"`
}

// New creates a Session with a fresh, time-based ID.
func New() *Session {
	now := time.Now().UTC()
	return &Session{ID: now.Format("20060102-150405.000000"), CreatedAt: now, UpdatedAt: now}
}

func filePath(dir, id string) string {
	return filepath.Join(dir, id+".json")
}

// Save writes s to dir/<id>.json, creating dir if needed, and updates
// s.UpdatedAt.
func Save(dir string, s *Session) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating session dir %s: %w", dir, err)
	}
	s.UpdatedAt = time.Now().UTC()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding session %s: %w", s.ID, err)
	}
	if err := os.WriteFile(filePath(dir, s.ID), data, 0o644); err != nil {
		return fmt.Errorf("writing session %s: %w", s.ID, err)
	}
	return nil
}

// Load reads the session with the given ID from dir.
func Load(dir, id string) (*Session, error) {
	data, err := os.ReadFile(filePath(dir, id))
	if err != nil {
		return nil, fmt.Errorf("reading session %s: %w", id, err)
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing session %s: %w", id, err)
	}
	return &s, nil
}

// Info summarizes a saved session without its full message history.
type Info struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time
	Messages  int
}

// List returns every session saved under dir, oldest first. A missing dir
// is treated as no sessions rather than an error.
func List(dir string) ([]Info, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading session dir %s: %w", dir, err)
	}

	var infos []Info
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		s, err := Load(dir, id)
		if err != nil {
			continue
		}
		infos = append(infos, Info{ID: s.ID, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt, Messages: len(s.Messages)})
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].CreatedAt.Before(infos[j].CreatedAt) })
	return infos, nil
}
