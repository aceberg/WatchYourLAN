package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aceberg/WatchYourLAN/internal/gdb"
	"github.com/aceberg/WatchYourLAN/internal/models"
)

func TestPages(t *testing.T) {
	db, err := gdb.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := models.Host{ID: 1, Name: "<script>test</script>", IP: "192.0.2.5", Mac: "02:00:00:00:00:05", Date: "2026-01-02 12:00:00", Now: 1}
	for _, table := range []string{"now", "history"} {
		if err := db.Table(table).Create(&h).Error; err != nil {
			t.Fatal(err)
		}
	}
	h.ID = 2
	h.Date = "2026-01-03 12:00:00"
	if err := db.Table("history").Create(&h).Error; err != nil {
		t.Fatal(err)
	}
	handler := Handler(db, "test-password")
	for _, tc := range []struct {
		path   string
		status int
		want   string
	}{
		{"/", 200, "&lt;script&gt;test&lt;/script&gt;"},
		{"/history?samples=1", 200, h.Date},
		{"/history/", 200, "2026-01-02 12:00:00"},
		{"/host/1?date=2026-01-03", 200, h.Date},
		{"/host/1?date=bad", 400, "invalid date"},
		{"/host/99", 404, "device not found"},
		{"/app.js", 200, "/api/host/"},
		{"/app.css", 200, "color-scheme"},
		{"/api/history/" + h.Mac + "/2026-01-03", 200, h.Date},
		{"/api/history/" + h.Mac + "/bad", 400, "invalid date"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := httptest.NewRequest("GET", tc.path, nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != 401 {
				t.Fatalf("unauthenticated status %d", w.Code)
			}
			r.SetBasicAuth("admin", "test-password")
			w = httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			body := w.Body.String()
			if w.Code != tc.status || !strings.Contains(body, tc.want) {
				t.Fatalf("status %d, expected %d with %q", w.Code, tc.status, tc.want)
			}
			if strings.Contains(body, h.Name) || strings.Contains(w.Header().Get("Content-Security-Policy"), "unsafe-inline") {
				t.Fatal("unsafe content")
			}
			if tc.path == "/history?samples=1" && strings.Count(body, `class="sample `) != 1 {
				t.Fatal("sample limit ignored")
			}
		})
	}
}
