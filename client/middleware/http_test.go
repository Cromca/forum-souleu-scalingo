package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccessLogContainsStatusAndDurationOnly(t *testing.T) {
	old := log.Writer()
	t.Cleanup(func() { log.SetOutput(old) })
	var entries bytes.Buffer
	log.SetOutput(&entries)
	req := httptest.NewRequest("POST", "/login?password=query-value", strings.NewReader("password=form-value"))
	req.Header.Set("Authorization", "Bearer private-token")
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "private-cookie"})
	AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})).ServeHTTP(httptest.NewRecorder(), req)
	line := entries.String()
	for _, want := range []string{`method="POST"`, `path="/login"`, "status=303", "duration="} {
		if !strings.Contains(line, want) {
			t.Errorf("log missing %s", want)
		}
	}
	for _, secret := range []string{"query-value", "form-value", "private-token", "private-cookie"} {
		if strings.Contains(line, secret) {
			t.Fatal("log included private request data")
		}
	}
}
