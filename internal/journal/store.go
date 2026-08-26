package journal

import (
    "bufio"
    "encoding/json"
    "os"
    "path/filepath"
    "sync"
    "github.com/wyw14/cry-141/internal/model"
)

type Store struct { mu sync.Mutex; path string; events []model.Event; snapshot model.Snapshot }

func NewStore(path string) *Store { return &Store{path: path, snapshot: model.NormalizeSnapshot(model.Snapshot{})} }

func (s *Store) Append(event model.Event) error {
    s.mu.Lock(); defer s.mu.Unlock()
    s.events = append(s.events, event)
    if s.path == "" { return nil }
    if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil { return err }
    f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); if err != nil { return err }
    defer f.Close(); return json.NewEncoder(f).Encode(event)
}

func (s *Store) Events() []model.Event { s.mu.Lock(); defer s.mu.Unlock(); out := make([]model.Event, len(s.events)); copy(out, s.events); return out }

func (s *Store) Snapshot() model.Snapshot { s.mu.Lock(); defer s.mu.Unlock(); return model.NormalizeSnapshot(s.snapshot) }

func (s *Store) SaveSnapshot(snapshot model.Snapshot) error {
    s.mu.Lock(); defer s.mu.Unlock(); snapshot = model.NormalizeSnapshot(snapshot); s.snapshot = snapshot
    if s.path == "" { return nil }
    target := filepath.Join(filepath.Dir(s.path), "snapshot.json"); temp := target + ".tmp"
    if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil { return err }
    data, err := json.Marshal(snapshot); if err != nil { return err }
    if err = os.WriteFile(temp, data, 0644); err != nil { return err }
    return os.Rename(temp, target)
}

func LoadEvents(path string) ([]model.Event, error) {
    f, err := os.Open(path); if os.IsNotExist(err) { return nil, nil }; if err != nil { return nil, err }; defer f.Close()
    var out []model.Event; scanner := bufio.NewScanner(f)
    for scanner.Scan() { var event model.Event; if err := json.Unmarshal(scanner.Bytes(), &event); err != nil { return nil, err }; out = append(out, event) }
    return out, scanner.Err()
}
