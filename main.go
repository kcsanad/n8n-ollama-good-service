package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
)

func unstableService(ctx context.Context) (string, error) {
	if rand.Intn(2) == 0 {
		return "", fmt.Errorf("external failure")
	}
	return "success", nil
}

func main() {
	rand.Seed(time.Now().UnixNano())

	breaker := circuitbreaker.NewBuilder[string]().
		WithFailureThreshold(3).
		WithDelay(5 * time.Second).
		Build()

	executor := failsafe.With(breaker)

	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		result, err := executor.Get(func() (string, error) {
			return unstableService(r.Context())
		})

		if err != nil {
			http.Error(w, "Service unavailable: "+err.Error(),
				http.StatusServiceUnavailable)
			return
		}

		w.Write([]byte(result))
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		state := breaker.State()

		response := fmt.Sprintf(`{
  "status": "UP",
  "circuit_breaker_state": "%s"
}`, state)

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(response))
	})

	log.Println("Good service running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
