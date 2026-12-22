package routines

import (
	"log/slog"
	"sync"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/arp"
	"github.com/aceberg/WatchYourLAN/internal/check"
	"github.com/aceberg/WatchYourLAN/internal/conf"
	"github.com/aceberg/WatchYourLAN/internal/models"
	"github.com/aceberg/WatchYourLAN/internal/notify"
	"gorm.io/gorm"
)

func Run(db *gorm.DB, c conf.Config) {
	var nextRetry, nextTrim time.Time
	for {
		now := time.Now()
		if err := scan(db, c, now, now.After(nextRetry)); err != nil {
			slog.Error("scan failed; inventory unchanged", "error", err)
		} else if now.After(nextRetry) {
			nextRetry = now.Add(15 * time.Minute)
		}
		if now.After(nextTrim) {
			result := db.Table("history").Where("DATE < ?", now.Add(-c.Retention).Format(time.DateTime)).Delete(&models.Host{})
			if result.Error != nil {
				slog.Error("history trim failed", "error", result.Error)
			}
			nextTrim = now.Add(time.Hour)
		}
		time.Sleep(time.Until(now.Add(c.Interval)))
	}
}

func scan(db *gorm.DB, c conf.Config, now time.Time, retry bool) error {
	found, err := arp.Scan(c.Interfaces)
	if err != nil {
		return err
	}
	added, err := reconcile(db, found, now, retry, check.DNS)
	if err != nil {
		return err
	}
	slog.Info("scan complete", "online", len(found), "new", len(added))
	if c.SMTPHost != "" {
		for _, h := range added {
			if notify.Unknown(c, h) != nil {
				slog.Error("new-device email failed", "mac", h.Mac)
			}
		}
	}
	return nil
}

// Resolve outside the transaction. Don't block the UI on a sleeping device.
func reconcile(db *gorm.DB, found map[string]models.Host, now time.Time, retry bool, lookup func(string) string) ([]models.Host, error) {
	var hosts []models.Host
	if err := db.Table("now").Find(&hosts).Error; err != nil {
		return nil, err
	}
	known := make(map[string]models.Host, len(hosts))
	for _, h := range hosts {
		known[h.Mac] = h
	}
	var added []models.Host
	var wg sync.WaitGroup
	results := make(chan models.Host, len(found))
	slots := make(chan struct{}, 8)
	for mac, h := range found {
		old, exists := known[mac]
		if exists && (old.Name != "" || !retry) {
			continue
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			h.Name = lookup(h.IP)
			h.DNS = h.Name
			results <- h
		})
	}
	wg.Wait()
	close(results)
	for h := range results {
		found[h.Mac] = h
	}
	stamp := now.Format(time.DateTime)
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, h := range hosts {
			seen, online := found[h.Mac]
			h.Now = 0
			if online {
				h.Now, h.IP, h.Iface, h.Date = 1, seen.IP, seen.Iface, stamp
				if seen.Name != "" {
					// An edit made during lookup must win over discovery.
					if err := tx.Table("now").Where("ID = ? AND NAME = ''", h.ID).Updates(map[string]any{"NAME": seen.Name, "DNS": seen.DNS}).Error; err != nil {
						return err
					}
				}
			}
			if err := tx.Table("now").Where("ID = ?", h.ID).Select("Now", "IP", "Iface", "Date").Updates(&h).Error; err != nil {
				return err
			}
		}
		for mac, h := range found {
			if _, exists := known[mac]; exists {
				continue
			}
			h.Date = stamp
			if err := tx.Table("now").Create(&h).Error; err != nil {
				return err
			}
			added = append(added, h)
		}
		return tx.Exec("INSERT INTO history (NAME,DNS,IFACE,IP,MAC,HW,DATE,KNOWN,NOW) SELECT NAME,DNS,IFACE,IP,MAC,HW,?,KNOWN,NOW FROM now", stamp).Error
	})
	return added, err
}
