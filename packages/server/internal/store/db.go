package store

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"github.com/huntersxy/xqecz/server/internal/config"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		NamingStrategy:         schema.NamingStrategy{SingularTable: true},
		Logger:                 logger.Default.LogMode(logger.Warn),
		SkipDefaultTransaction: true,
	}
	if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
		return nil, err
	}
	if info, err := os.Stat(cfg.SQLitePath); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("SQLite path must be a regular file")
	}
	db, err := gorm.Open(sqlite.Open(cfg.SQLitePath), gormCfg)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	if err := os.Chmod(cfg.SQLitePath, 0o600); err != nil {
		return nil, err
	}
	return db, nil
}

func InitSchema(db *gorm.DB) error {
	if db.Dialector.Name() == "sqlite" {
		return nil
	}
	return db.AutoMigrate(
		&User{}, &Content{}, &Comment{}, &Claim{}, &Poll{}, &PollVote{},
		&ContentLike{}, &ContentFavorite{}, &CommentReport{}, &APIKey{},
	)
}

func SQLitePath(cfg config.Config) string { return cfg.SQLitePath }
