package auth

import (
	"fmt"
	"net/http"
	"time"
)

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		fmt.Println("=================================")
		fmt.Println("Incoming request:", r.Method, r.URL.Path)

		authHeader := r.Header.Get("Authorization")
		if authHeader != "" && len(authHeader) > 30 {
			fmt.Println("Token prefix:", authHeader[:30])
		}

		next.ServeHTTP(w, r)

		fmt.Println("Request completed in:", time.Since(start))
		fmt.Println("=================================")
	})
}