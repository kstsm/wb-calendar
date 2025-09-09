package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLogger_WithDelay(t *testing.T) {
	var logBuf bytes.Buffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(nil)

	called := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		time.Sleep(50 * time.Millisecond) // имитация работы обработчика
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	handler := Logger(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/test-delay", nil)
	w := httptest.NewRecorder()

	start := time.Now()
	handler.ServeHTTP(w, req)
	elapsed := time.Since(start)

	if !called {
		t.Errorf("expected next handler to be called")
	}

	if w.Result().StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Result().StatusCode)
	}

	logOutput := logBuf.String()
	if !strings.Contains(logOutput, "GET /test-delay") {
		t.Errorf("expected log to contain method and path, got: %s", logOutput)
	}

	if !strings.Contains(logOutput, "ms") {
		t.Errorf("expected log to contain duration, got: %s", logOutput)
	}

	if elapsed < 50*time.Millisecond {
		t.Errorf("expected handler to take at least 50ms, got %v", elapsed)
	}
}
