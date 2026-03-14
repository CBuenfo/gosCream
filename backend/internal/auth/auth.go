package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc"
	"github.com/golang-jwt/jwt/v4"
)

type contextKey string

const UserContextKey contextKey = "user"

func GetUserID(r *http.Request) (string, bool) {
	val := r.Context().Value(UserContextKey)
	if val == nil {
		return "", false
	}
	user, ok := val.(string)
	return user, ok
}

func AuthMiddleware(jwks *keyfunc.JWKS, auth0Domain string, audience string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "invalid authorization header", http.StatusUnauthorized)
				return
			}

			tokenString := parts[1]

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if token.Method.Alg() != jwt.SigningMethodRS256.Alg() {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return jwks.Keyfunc(token)
			})

			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "invalid claims", http.StatusUnauthorized)
				return
			}

			iss, ok := claims["iss"].(string)
			if !ok {
				http.Error(w, "invalid issuer", http.StatusUnauthorized)
				return
			}

			expectedIss := strings.TrimRight(auth0Domain, "/") + "/"
			if iss != expectedIss {
				http.Error(w, "invalid issuer", http.StatusUnauthorized)
				return
			}

			if !claims.VerifyAudience(audience, true) {
				http.Error(w, "invalid audience", http.StatusUnauthorized)
				return
			}

			if !claims.VerifyExpiresAt(time.Now().Unix(), true) {
				http.Error(w, "token expired", http.StatusUnauthorized)
				return
			}

			sub, ok := claims["sub"].(string)
			if !ok {
				http.Error(w, "missing subject claim", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, sub)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}