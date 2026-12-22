package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aceberg/WatchYourLAN/internal/gdb"
	"github.com/aceberg/WatchYourLAN/internal/models"
)

func TestAccess(t *testing.T) {
	db, err := gdb.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Table("now").Create(&models.Host{ID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	const secret = "not-for-the-browser"
	handler := Handler(db, secret)
	for _, tc := range []struct {
		method, path string
		auth         bool
		status       int
	}{
		{"GET", "/", false, 401}, {"GET", "/api/all", false, 401}, {"GET", "/metrics", false, 401},
		{"GET", "/api/config", true, 404}, {"GET", "/api/host/del/1", true, 404},
		{"GET", "/api/all", true, 200}, {"GET", "/metrics", true, 200},
		{"PATCH", "/api/host/1", false, 401}, {"PATCH", "/api/host/1", true, 200},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"name":"office/a"}`))
		if tc.auth {
			req.SetBasicAuth("admin", secret)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status || strings.Contains(w.Body.String(), secret) {
			t.Fatalf("%+v: %d", tc, w.Code)
		}
	}
	req := httptest.NewRequest("DELETE", "/api/host/1", nil)
	req.SetBasicAuth("admin", secret)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	var h models.Host
	if db.Table("now").First(&h).Error != nil || h.Name != "office/a" {
		t.Fatal(h)
	}
}
