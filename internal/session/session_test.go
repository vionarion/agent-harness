package session

import (
	"testing"
	"time"

	"github.com/vionarion/agent-harness/internal/provider"
)

func newMessages() []provider.Message {
	return []provider.Message{
		{Role: provider.RoleUser, Content: []provider.Block{{Type: provider.BlockText, Text: "hi"}}},
		{Role: provider.RoleAssistant, Content: []provider.Block{{Type: provider.BlockText, Text: "hello"}}},
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := New()
	s.Messages = newMessages()

	if err := Save(dir, s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(dir, s.ID)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ID != s.ID {
		t.Errorf("ID = %q, want %q", loaded.ID, s.ID)
	}
	if len(loaded.Messages) != 2 {
		t.Fatalf("Messages = %d, want 2", len(loaded.Messages))
	}
	if loaded.Messages[0].Content[0].Text != "hi" {
		t.Errorf("first message text = %q, want %q", loaded.Messages[0].Content[0].Text, "hi")
	}
}

func TestLoad_MissingSession(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir, "does-not-exist"); err == nil {
		t.Error("expected an error loading a session that was never saved")
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()

	a := New()
	a.ID = "20260101-000000.000000"
	a.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.Messages = newMessages()
	if err := Save(dir, a); err != nil {
		t.Fatal(err)
	}

	b := New()
	b.ID = "20260102-000000.000000"
	b.CreatedAt = time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	b.Messages = newMessages()[:1]
	if err := Save(dir, b); err != nil {
		t.Fatal(err)
	}

	infos, err := List(dir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(infos) != 2 {
		t.Fatalf("len(infos) = %d, want 2", len(infos))
	}
	if infos[0].ID != a.ID || infos[1].ID != b.ID {
		t.Errorf("infos not in creation order: %+v", infos)
	}
	if infos[0].Messages != 2 || infos[1].Messages != 1 {
		t.Errorf("message counts = %d, %d, want 2, 1", infos[0].Messages, infos[1].Messages)
	}
}

func TestList_MissingDirIsNotAnError(t *testing.T) {
	infos, err := List("/nonexistent/path/for/sure")
	if err != nil {
		t.Fatalf("List on missing dir should not error: %v", err)
	}
	if infos != nil {
		t.Errorf("infos = %v, want nil", infos)
	}
}
