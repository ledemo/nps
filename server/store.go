package server

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Store 持久化存储端口映射规则
type Store struct {
	path  string
	rules map[string]*Rule
	mu    sync.RWMutex
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path:  path,
		rules: make(map[string]*Rule),
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var rules []*Rule
	if err := json.Unmarshal(data, &rules); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range rules {
		s.rules[r.ID] = r
	}
	return nil
}

func (s *Store) save() error {
	s.mu.RLock()
	list := make([]*Rule, 0, len(s.rules))
	for _, r := range s.rules {
		list = append(list, r)
	}
	s.mu.RUnlock()

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) ListRules() []*Rule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*Rule, 0, len(s.rules))
	for _, r := range s.rules {
		list = append(list, r)
	}
	// 按创建时间升序排列，保证顺序固定；老数据 CreatedAt 为零值则按 ID 兜底
	sort.Slice(list, func(i, j int) bool {
		ti, tj := list[i].CreatedAt, list[j].CreatedAt
		if ti.Equal(tj) {
			return list[i].ID < list[j].ID
		}
		return ti.Before(tj)
	})
	return list
}

func (s *Store) GetRule(id string) (*Rule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rules[id]
	return r, ok
}

func (s *Store) AddRule(r *Rule) error {
	r.ID = uuid.New().String()
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}
	s.mu.Lock()
	s.rules[r.ID] = r
	s.mu.Unlock()
	return s.save()
}

func (s *Store) UpdateRule(r *Rule) error {
	s.mu.Lock()
	s.rules[r.ID] = r
	s.mu.Unlock()
	return s.save()
}

func (s *Store) DeleteRule(id string) error {
	s.mu.Lock()
	delete(s.rules, id)
	s.mu.Unlock()
	return s.save()
}
