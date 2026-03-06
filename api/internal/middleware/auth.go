package middleware

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"

	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
)

// TokenProvider abstracts how the admin token is resolved.
// It first tries the K8s Secret; if that fails it falls back to the
// static token from config.
type TokenProvider struct {
	k8sClient  *k8s.Client
	namespace  string
	secretName string
	secretKey  string
	fallback   string
}

// NewTokenProvider creates a TokenProvider.
func NewTokenProvider(k8sClient *k8s.Client, namespace, secretName, secretKey, fallbackToken string) *TokenProvider {
	return &TokenProvider{
		k8sClient:  k8sClient,
		namespace:  namespace,
		secretName: secretName,
		secretKey:  secretKey,
		fallback:   fallbackToken,
	}
}

// Token returns the current admin token.
// It reads from the K8s Secret on every call so that rotated tokens
// take effect without restart. Falls back to the static token.
func (tp *TokenProvider) Token(ctx context.Context) string {
	if tp.k8sClient != nil {
		val, err := tp.k8sClient.ReadSecret(ctx, tp.namespace, tp.secretName, tp.secretKey)
		if err == nil && val != "" {
			return val
		}
		slog.Debug("could not read admin token from secret, using fallback", "error", err)
	}
	return tp.fallback
}

// Auth returns middleware that validates a Bearer token on every request.
// Requests to paths listed in skipPaths bypass authentication.
func Auth(tp *TokenProvider, skipPaths ...string) func(http.Handler) http.Handler {
	skip := make(map[string]struct{}, len(skipPaths))
	for _, p := range skipPaths {
		skip[p] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := skip[r.URL.Path]; ok {
				next.ServeHTTP(w, r)
				return
			}

			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, `{"error":"missing or invalid authorization header"}`, http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(header, "Bearer ")
			expected := tp.Token(r.Context())

			if expected == "" {
				slog.Warn("admin token is not configured; rejecting request")
				http.Error(w, `{"error":"server authentication not configured"}`, http.StatusInternalServerError)
				return
			}

			if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
