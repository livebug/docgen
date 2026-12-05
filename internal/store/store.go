package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"docgen/internal/docx"
)

type Entry struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	File      string       `json:"file"`
	SHA256    string       `json:"sha256"`
	CreatedAt string       `json:"createdAt"`
	Scan      *docx.Result `json:"scan"`
}

type indexFile struct {
	Templates []*Entry `json:"templates"`
}

type Store struct {
	dir     string
	files   string
	mu      sync.RWMutex
	entries []*Entry
	byID    map[string]*Entry
}

// Open 打开/创建数据目录，加载 index.json。
func Open(dir string) (*Store, error) {
	files := filepath.Join(dir, "files")
	if err := os.MkdirAll(files, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, files: files, byID: make(map[string]*Entry)}
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	var idx indexFile
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("index.json 损坏: %w", err)
	}
	for _, entry := range idx.Templates {
		if entry == nil || entry.ID == "" || entry.Scan == nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(files, entry.File)); err != nil {
			continue
		}
		s.entries = append(s.entries, entry)
		s.byID[entry.ID] = entry
	}
	return s, nil
}

func (s *Store) Dir() string { return s.dir }

// Add 保存 docx 与解析结果，返回新条目。
func (s *Store) Add(name string, data []byte, scan *docx.Result) (*Entry, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	fileName := id + ".docx"
	if err := atomicWrite(filepath.Join(s.files, fileName), data); err != nil {
		return nil, err
	}
	entry := &Entry{
		ID: id, Name: name, File: fileName,
		SHA256:    hex.EncodeToString(sum[:]),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Scan:      scan,
	}
	s.mu.Lock()
	s.entries = append([]*Entry{entry}, s.entries...)
	s.byID[id] = entry
	err = s.saveLocked()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return entry, nil
}

func (s *Store) List() []*Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

func (s *Store) Get(id string) (*Entry, []byte, error) {
	s.mu.RLock()
	entry := s.byID[id]
	s.mu.RUnlock()
	if entry == nil {
		return nil, nil, fmt.Errorf("模板不存在")
	}
	data, err := os.ReadFile(filepath.Join(s.files, entry.File))
	if err != nil {
		return nil, nil, err
	}
	return entry, data, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.byID[id]
	if entry == nil {
		return fmt.Errorf("模板不存在")
	}
	delete(s.byID, id)
	for i, item := range s.entries {
		if item.ID == id {
			s.entries = append(s.entries[:i], s.entries[i+1:]...)
			break
		}
	}
	_ = os.Remove(filepath.Join(s.files, entry.File))
	return s.saveLocked()
}

func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}

func (s *Store) saveLocked() error {
	idx := indexFile{Templates: s.entries}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(s.dir, "index.json"), data)
}

func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func newID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
