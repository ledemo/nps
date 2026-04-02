package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

// SMSConfig 短信服务配置
type SMSConfig struct {
	APIURL string
	Token  string
}

type authHandler struct {
	sessions *sessionStore
	codes    *codeStore
	sms      SMSConfig
}

func newAuthHandler(sms SMSConfig) *authHandler {
	return &authHandler{
		sessions: newSessionStore(),
		codes:    newCodeStore(),
		sms:      sms,
	}
}

// POST /api/auth/send-code   {"phone":"13800138000"}
func (a *authHandler) sendCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求格式错误", http.StatusBadRequest)
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if !phoneRegex.MatchString(req.Phone) {
		http.Error(w, "手机号格式不正确", http.StatusBadRequest)
		return
	}

	code := fmt.Sprintf("%06d", rand.New(rand.NewSource(time.Now().UnixNano())).Intn(1000000))
	a.codes.set(req.Phone, code)

	if err := a.sendSMS(req.Phone, code); err != nil {
		log.Printf("[Auth] 短信发送失败: %v", err)
		http.Error(w, "短信发送失败，请稍后重试", http.StatusInternalServerError)
		return
	}

	log.Printf("[Auth] 已向 %s 发送验证码", maskPhone(req.Phone))
	writeJSON(w, map[string]string{"message": "验证码已发送"})
}

// POST /api/auth/login   {"phone":"13800138000","code":"123456"}
func (a *authHandler) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求格式错误", http.StatusBadRequest)
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	req.Code = strings.TrimSpace(req.Code)

	if !a.codes.verify(req.Phone, req.Code) {
		http.Error(w, "验证码错误或已过期", http.StatusUnauthorized)
		return
	}

	token := a.sessions.create()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieKey,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	log.Printf("[Auth] 用户 %s 登录成功", maskPhone(req.Phone))
	writeJSON(w, map[string]string{"message": "登录成功"})
}

// POST /api/auth/logout
func (a *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieKey); err == nil {
		a.sessions.delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   sessionCookieKey,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	writeJSON(w, map[string]string{"message": "已退出登录"})
}

// authMiddleware 验证 session，未登录返回 401
func (a *authHandler) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieKey)
		if err != nil || !a.sessions.valid(cookie.Value) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "未登录"}) //nolint:errcheck
			return
		}
		next(w, r)
	}
}

// sendSMS 调用短信 API
func (a *authHandler) sendSMS(phone, code string) error {
	body, _ := json.Marshal(map[string]string{
		"tel":  phone,
		"code": code,
	})
	req, err := http.NewRequest(http.MethodPost, a.sms.APIURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("token", a.sms.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("SMS API 返回错误状态码: %d", resp.StatusCode)
	}
	return nil
}

func maskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}
