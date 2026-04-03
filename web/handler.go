package web

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"github.com/ledemo/nps/server"
	"strings"
)

type Handler struct {
	manager *server.Manager
	store   *server.Store
	proxy   *server.ProxyServer
	auth    *authHandler
	mux     *http.ServeMux
}

func NewHandler(m *server.Manager, s *server.Store, p *server.ProxyServer, sms SMSConfig) *Handler {
	h := &Handler{
		manager: m,
		store:   s,
		proxy:   p,
		auth:    newAuthHandler(sms),
		mux:     http.NewServeMux(),
	}
	h.registerRoutes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) registerRoutes() {
	// 认证接口（无需登录）
	h.mux.HandleFunc("/api/auth/send-code", h.auth.sendCode)
	h.mux.HandleFunc("/api/auth/login", h.auth.login)
	h.mux.HandleFunc("/api/auth/logout", h.auth.logout)

	// 需要登录的业务接口
	h.mux.HandleFunc("/api/clients", h.auth.authMiddleware(h.handleClients))
	h.mux.HandleFunc("/api/rules", h.auth.authMiddleware(h.handleRules))
	h.mux.HandleFunc("/api/rules/", h.auth.authMiddleware(h.handleRuleByID))

	h.mux.HandleFunc("/", h.handleStatic)
}

// GET /api/clients
func (h *Handler) handleClients(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	clients := h.manager.ListClients()
	writeJSON(w, clients)
}

// GET /api/rules        — 列出所有规则（含状态）
// POST /api/rules       — 新增规则
func (h *Handler) handleRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rules := h.store.ListRules()
		type ruleView struct {
			*server.Rule
			Listening    bool `json:"listening"`
			ClientOnline bool `json:"client_online"`
		}
		views := make([]ruleView, 0, len(rules))
		for _, rule := range rules {
			client, ok := h.manager.GetClient(rule.ClientID)
			clientOnline := ok && client.Online
			views = append(views, ruleView{
				Rule:         rule,
				Listening:    h.proxy.IsRunning(rule.ID),
				ClientOnline: clientOnline,
			})
		}
		writeJSON(w, views)

	case http.MethodPost:
		var rule server.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			http.Error(w, "请求体解析失败: "+err.Error(), http.StatusBadRequest)
			return
		}
		if rule.ClientID == "" || rule.TargetAddr == "" || rule.PublicPort <= 0 {
			http.Error(w, "client_id、target_addr、public_port 不能为空", http.StatusBadRequest)
			return
		}
		if err := h.store.AddRule(&rule); err != nil {
			http.Error(w, "保存规则失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// 立即启动监听
		if err := h.proxy.StartRule(&rule); err != nil {
			log.Printf("[Web] 启动规则失败: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, rule)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// DELETE /api/rules/{id}   — 删除规则
// PUT    /api/rules/{id}   — 更新规则
func (h *Handler) handleRuleByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/rules/")
	if id == "" {
		http.Error(w, "缺少规则 ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if _, ok := h.store.GetRule(id); !ok {
			http.Error(w, "规则不存在", http.StatusNotFound)
			return
		}
		h.proxy.StopRule(id)
		if err := h.store.DeleteRule(id); err != nil {
			http.Error(w, "删除失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPut:
		var rule server.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			http.Error(w, "请求体解析失败: "+err.Error(), http.StatusBadRequest)
			return
		}
		rule.ID = id
		if err := h.store.UpdateRule(&rule); err != nil {
			http.Error(w, "更新失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		h.proxy.StopRule(id)
		if err := h.proxy.StartRule(&rule); err != nil {
			log.Printf("[Web] 重启规则失败: %v", err)
		}
		writeJSON(w, rule)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/", "/index.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	case "/login", "/login.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, loginHTML)
	default:
		http.NotFound(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}
