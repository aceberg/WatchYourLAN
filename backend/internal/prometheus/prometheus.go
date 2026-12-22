package prometheus

import (
	"net/http"
	"strconv"

	"github.com/aceberg/WatchYourLAN/internal/models"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

// Build from the current snapshot so renamed/deleted hosts don't leave stale series.
func Handler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var hosts []models.Host
		if db.Table("now").Find(&hosts).Error != nil {
			http.Error(w, "database unavailable", 503)
			return
		}
		up := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "watch_your_lan_up", Help: "Whether the host is up (1 for yes, 0 for no)"}, []string{"ip", "iface", "name", "mac", "known"})
		for _, h := range hosts {
			if h.Name == "" {
				h.Name = "unknown"
			}
			up.WithLabelValues(h.IP, h.Iface, h.Name, h.Mac, strconv.Itoa(h.Known)).Set(float64(h.Now))
		}
		reg := prometheus.NewRegistry()
		reg.MustRegister(up)
		promhttp.HandlerFor(reg, promhttp.HandlerOpts{}).ServeHTTP(w, r)
	}
}
