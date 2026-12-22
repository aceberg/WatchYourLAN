package routines

import (
	"testing"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/gdb"
	"github.com/aceberg/WatchYourLAN/internal/models"
)

func TestInventory(t *testing.T) {
	db, err := gdb.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := models.Host{IP: "192.0.2.3", Mac: "00:11:22:33:44:55", Now: 1}
	now := time.Now()
	scan := func(online bool, wantNew int, lookup func(string) string) models.Host {
		t.Helper()
		found := map[string]models.Host{}
		if online {
			found[h.Mac] = h
		}
		added, err := reconcile(db, found, now, true, lookup)
		if err != nil || len(added) != wantNew {
			t.Fatal(added, err)
		}
		var got models.Host
		if err := db.Table("now").First(&got).Error; err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Minute)
		return got
	}
	scan(true, 1, func(string) string { return "" })
	got := scan(true, 0, func(string) string { return "device.local" })
	if got.Name != "device.local" {
		t.Fatal(got)
	}
	if err := db.Table("now").Where("ID = ?", got.ID).Updates(map[string]any{"NAME": "Mine", "KNOWN": 1}).Error; err != nil {
		t.Fatal(err)
	}
	if offline := scan(false, 0, nil); offline.Now != 0 || offline.Date != got.Date {
		t.Fatal(offline)
	}
	h.IP = "192.0.2.5"
	if back := scan(true, 0, nil); back.Name != "Mine" || back.Known != 1 || back.IP != h.IP || back.Now != 1 {
		t.Fatal(back)
	}
	var rows []models.Host
	if err := db.Table("history").Find(&rows).Error; err != nil || len(rows) != 4 {
		t.Fatal(rows, err)
	}
}
