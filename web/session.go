package web

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

const (
	sessionTTL     = 24 * time.Hour
	codeTTL        = 5 * time.Minute
	sessionCookieKey = "nps_session"
)

// sessionStore 管理登录会话
type sessionStore struct {
	mu       sync.RWMutex
	sessions map[string]time.Time // token -> expireAt
}

func newSessionStore() *sessionStore {
	s := &sessionStore{sessions: make(map[string]time.Time)}
	go s.gc()
	return s
}

func (s *sessionStore) create() string {
	b := make([]byte, 16)
	rand.Read(b) //nolint:errcheck
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.sessions[token] = time.Now().Add(sessionTTL)
	s.mu.Unlock()
	return token
}

func (s *sessionStore) valid(token string) bool {
	s.mu.RLock()
	exp, ok := s.sessions[token]
	s.mu.RUnlock()
	return ok && time.Now().Before(exp)
}

func (s *sessionStore) delete(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (s *sessionStore) gc() {
	for range time.Tick(10 * time.Minute) {
		now := time.Now()
		s.mu.Lock()
		for t, exp := range s.sessions {
			if now.After(exp) {
				delete(s.sessions, t)
			}
		}
		s.mu.Unlock()
	}
}

// codeStore 管理手机验证码
type codeStore struct {
	mu    sync.Mutex
	codes map[string]codeEntry // phone -> entry
}

type codeEntry struct {
	code     string
	expireAt time.Time
	attempts int
}

func newCodeStore() *codeStore {
	return &codeStore{codes: make(map[string]codeEntry)}
}

func (c *codeStore) set(phone, code string) {
	c.mu.Lock()
	c.codes[phone] = codeEntry{code: code, expireAt: time.Now().Add(codeTTL)}
	c.mu.Unlock()
}

// verify 验证后删除，防止重放；最多尝试 5 次
func (c *codeStore) verify(phone, code string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.codes[phone]
	if !ok || time.Now().After(entry.expireAt) {
		return false
	}
	entry.attempts++
	if entry.attempts >= 5 {
		delete(c.codes, phone)
		return false
	}
	c.codes[phone] = entry
	if entry.code != code {
		return false
	}
	delete(c.codes, phone)
	return true
}
