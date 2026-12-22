package gdb

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/aceberg/WatchYourLAN/internal/models"
	sqlite "github.com/aceberg/gorm-sqlite"
	"gorm.io/gorm"
)

func Open(dir string) (*gorm.DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(filepath.Join(dir, "scan.db")))
	if err != nil {
		return nil, err
	}
	sql, err := db.DB()
	if err != nil {
		return nil, err
	}
	sql.SetMaxOpenConns(1)
	for _, table := range []string{"now", "history"} {
		if err := db.Table(table).AutoMigrate(&models.Host{}); err != nil {
			return nil, fmt.Errorf("migrate %s: %w", table, err)
		}
	}
	return db, db.Exec("CREATE INDEX IF NOT EXISTS history_mac_date ON history(MAC, DATE)").Error
}
