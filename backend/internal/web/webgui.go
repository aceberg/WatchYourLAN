package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/models"
	"github.com/aceberg/WatchYourLAN/internal/prometheus"
	"gorm.io/gorm"
)

//go:embed public/favicon.png public/index.html public/assets
var assets embed.FS

func Handler(db *gorm.DB, password string) http.Handler {
	mux := http.NewServeMux()
	root, _ := fs.Sub(assets, "public")
	files := http.FileServerFS(root)
	mux.Handle("GET /assets/", files)
	mux.Handle("GET /favicon.png", files)
	for _, path := range []string{"/{$}", "/history", "/history/{$}", "/host/{id}"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, root, "index.html")
		})
	}
	mux.Handle("GET /metrics", prometheus.Handler(db))
	mux.HandleFunc("GET /api/all", func(w http.ResponseWriter, r *http.Request) {
		var hosts []models.Host
		reply(w, &hosts, db.Table("now").Find(&hosts))
	})
	mux.HandleFunc("GET /api/host/{id}", func(w http.ResponseWriter, r *http.Request) {
		var h models.Host
		reply(w, &h, db.Table("now").Where("ID = ?", r.PathValue("id")).First(&h))
	})
	for _, path := range []string{"/api/history/{mac}", "/api/history/{mac}/{date}"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			q := db.Table("history").Where("MAC = ?", r.PathValue("mac")).Order("DATE DESC")
			if date := r.PathValue("date"); date != "" {
				day, err := time.Parse(time.DateOnly, date)
				if err != nil {
					http.Error(w, "invalid date", 400)
					return
				}
				q = q.Where("DATE >= ? AND DATE < ?", date, day.AddDate(0, 0, 1).Format(time.DateOnly))
			} else {
				q = q.Limit(210)
			}
			var rows []models.Host
			reply(w, &rows, q.Find(&rows))
		})
	}
	mux.HandleFunc("PATCH /api/host/{id}", func(w http.ResponseWriter, r *http.Request) {
		var edit struct {
			Name   *string
			Toggle bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&edit) != nil || edit.Toggle == (edit.Name != nil) {
			http.Error(w, "invalid edit", 400)
			return
		}
		q := db.Table("now").Where("ID = ?", r.PathValue("id"))
		if edit.Toggle {
			reply(w, "OK", q.Update("KNOWN", gorm.Expr("1 - KNOWN")))
			return
		}
		name := strings.TrimSpace(*edit.Name)
		if len(name) > 255 {
			http.Error(w, "name too long", 400)
			return
		}
		reply(w, "OK", q.Update("NAME", name))
	})
	mux.HandleFunc("DELETE /api/host/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			http.Error(w, "invalid id", 400)
			return
		}
		reply(w, "OK", db.Table("now").Delete(&models.Host{}, id))
	})
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'")
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || password == "" || subtle.ConstantTimeCompare([]byte(password), []byte(pass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="WatchYourLAN"`)
			http.Error(w, "authentication required", 401)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, value any, result *gorm.DB) {
	if result.Error == gorm.ErrRecordNotFound {
		http.Error(w, "not found", 404)
		return
	}
	if result.Error != nil {
		http.Error(w, "database error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}
