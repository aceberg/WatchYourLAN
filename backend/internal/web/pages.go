package web

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/models"
	"gorm.io/gorm"
)

//go:embed page.html public
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "page.html"))

type device struct {
	models.Host
	Samples []models.Host
}

type view struct {
	Title   string
	Devices []device
	Day     string
	Limit   int
	Detail  bool
	ID      string
}

func history(db *gorm.DB, mac, date string, limit int) *gorm.DB {
	q := db.Table("history").Where("MAC = ?", mac).Order("DATE DESC")
	if date == "" {
		return q.Limit(limit)
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return nil
	}
	return q.Where("DATE >= ? AND DATE < ?", date, day.AddDate(0, 0, 1).Format(time.DateOnly))
}

func pages(mux *http.ServeMux, db *gorm.DB) {
	for _, file := range []string{"favicon.png", "app.css", "app.js"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, assets, "public/"+file)
		})
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, db, view{Title: "Inventory"})
	})
	for _, path := range []string{"/history", "/history/{$}"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			limit, err := strconv.Atoi(r.URL.Query().Get("samples"))
			if err != nil || limit < 1 || limit > 210 {
				limit = 200
			}
			render(w, db, view{Title: "History", Limit: limit})
		})
	}
	mux.HandleFunc("GET /host/{id}", func(w http.ResponseWriter, r *http.Request) {
		day := r.URL.Query().Get("date")
		if day == "" {
			day = time.Now().Format(time.DateOnly)
		}
		render(w, db, view{ID: r.PathValue("id"), Title: "Device", Detail: true, Day: day})
	})
}

func render(w http.ResponseWriter, db *gorm.DB, v view) {
	q := db.Table("now")
	if v.Detail {
		q = q.Where("ID = ?", v.ID)
	}
	var hosts []models.Host
	if q.Order("ID").Find(&hosts).Error != nil {
		http.Error(w, "database error", 500)
		return
	}
	if v.Detail && len(hosts) == 0 {
		http.Error(w, "device not found", 404)
		return
	}
	for _, h := range hosts {
		d := device{Host: h}
		if v.Detail || v.Limit > 0 {
			rows := history(db, h.Mac, v.Day, v.Limit)
			if rows == nil {
				http.Error(w, "invalid date", 400)
				return
			}
			if rows.Find(&d.Samples).Error != nil {
				http.Error(w, "database error", 500)
				return
			}
		}
		v.Devices = append(v.Devices, d)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, v); err != nil {
		slog.Error("render page", "error", err)
	}
}
