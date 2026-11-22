package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type pingFunc func(context.Context) error

func (f pingFunc) PingContext(ctx context.Context) error { return f(ctx) }

func TestHealthReportsDependencyWithoutLeakingErrors(t *testing.T) {
	for _, available := range []bool{true, false} {
		pinger := pingFunc(func(ctx context.Context) error {
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > 2*time.Second {
				t.Fatal("database health probe has no short deadline")
			}
			if !available {
				return errors.New("private-host password=do-not-disclose")
			}
			return nil
		})
		response := httptest.NewRecorder()
		HealthHandler(pinger).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
		wantStatus := http.StatusOK
		if !available {
			wantStatus = http.StatusServiceUnavailable
		}
		if response.Code != wantStatus || response.Header().Get("Content-Type") != "application/json" {
			t.Fatal("incorrect health response")
		}
		var body map[string]string
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if available && body["status"] != "ok" {
			t.Fatal("healthy database not reported")
		}
		if strings.Contains(response.Body.String(), "password") || strings.Contains(response.Body.String(), "private-host") {
			t.Fatal("database error leaked in health endpoint")
		}
	}
}
