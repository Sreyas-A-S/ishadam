package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const SessionCookieName = "ishadam_admin_session"

// SecurityHeaders adds standard HTTP security headers to all responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Next()
	}
}

// RequireAuth verifies the signed session cookie and redirects to login if invalid.
func RequireAuth(adminPath, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookieName)
		if err != nil || !VerifySessionToken(token, secret) {
			c.Redirect(http.StatusSeeOther, adminPath+"/login")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CreateSessionToken generates an HMAC-SHA256 signed token with an expiration timestamp.
func CreateSessionToken(username, secret string, ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("%s|%d", username, exp)
	mac := sign(payload, secret)
	return payload + "|" + mac
}

// VerifySessionToken validates the token signature and expiration.
func VerifySessionToken(token, secret string) bool {
	parts := strings.Split(token, "|")
	if len(parts) != 3 {
		return false
	}
	payload := parts[0] + "|" + parts[1]
	expected := sign(payload, secret)
	if subtle.ConstantTimeCompare([]byte(parts[2]), []byte(expected)) != 1 {
		return false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	return true
}

func sign(payload, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

// BruteForceLimiter tracks failed login attempts per IP.
type BruteForceLimiter struct {
	mu          sync.Mutex
	attempts    map[string]*attemptInfo
	maxAttempts int
	lockout     time.Duration
}

type attemptInfo struct {
	count       int
	lockedUntil time.Time
}

func NewBruteForceLimiter(maxAttempts int, lockout time.Duration) *BruteForceLimiter {
	return &BruteForceLimiter{
		attempts:    make(map[string]*attemptInfo),
		maxAttempts: maxAttempts,
		lockout:     lockout,
	}
}

func (b *BruteForceLimiter) IsBlocked(ip string) (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	info, ok := b.attempts[ip]
	if !ok {
		return false, 0
	}
	if time.Now().Before(info.lockedUntil) {
		return true, time.Until(info.lockedUntil)
	}
	if !info.lockedUntil.IsZero() && time.Now().After(info.lockedUntil) {
		delete(b.attempts, ip)
	}
	return false, 0
}

func (b *BruteForceLimiter) RecordFailure(ip string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	info, ok := b.attempts[ip]
	if !ok {
		info = &attemptInfo{}
		b.attempts[ip] = info
	}
	info.count++
	if info.count >= b.maxAttempts {
		info.lockedUntil = time.Now().Add(b.lockout)
	}
}

func (b *BruteForceLimiter) Reset(ip string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.attempts, ip)
}

// CaptchaStore manages short-lived math captchas in memory.
type CaptchaStore struct {
	mu    sync.Mutex
	items map[string]captchaEntry
}

type captchaEntry struct {
	question  string
	answer    int
	expiresAt time.Time
}

func NewCaptchaStore() *CaptchaStore {
	return &CaptchaStore{items: make(map[string]captchaEntry)}
}

func (s *CaptchaStore) Generate() (id string, question string) {
	a := randInt(2, 15)
	b := randInt(2, 15)
	id = randomHex(12)
	question = fmt.Sprintf("%d + %d = ?", a, b)

	s.mu.Lock()
	s.items[id] = captchaEntry{
		question:  question,
		answer:    a + b,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
	s.mu.Unlock()

	return id, question
}

func (s *CaptchaStore) GetQuestion(id string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.items[id]
	if !ok || time.Now().After(entry.expiresAt) {
		return "", false
	}
	return entry.question, true
}

func (s *CaptchaStore) Verify(id, input string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.items[id]
	delete(s.items, id) // one-time use
	if !ok || time.Now().After(entry.expiresAt) {
		return false
	}
	val, err := strconv.Atoi(strings.TrimSpace(input))
	return err == nil && val == entry.answer
}

func randInt(min, max int) int {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		return min
	}
	return int(n.Int64()) + min
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
