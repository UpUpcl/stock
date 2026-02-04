package repository

import (
	"context"
	"daily/stock/internal/config"
	"daily/stock/internal/models"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Repository 数据访问层
type Repository struct {
	db *gorm.DB
}

// New 创建新的Repository实例
func New(cfg *config.DatabaseConfig) (*Repository, error) {
	dsn := cfg.DSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 设置连接池
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	return &Repository{db: db}, nil
}

// GetDB 获取数据库连接
func (r *Repository) GetDB() *gorm.DB {
	return r.db
}

// AutoMigrate 自动迁移数据库表结构
func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(
		&models.User{},
		&models.Fund{},
		&models.FundHistoryNav{},
		&models.Transaction{},
		&models.Position{},
	)
}

// Close 关闭数据库连接
func (r *Repository) Close() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// WithContext 返回带context的DB
func (r *Repository) WithContext(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx)
}

// Transaction 执行事务
func (r *Repository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}
