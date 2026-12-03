// Package repo owns database access. Business logic lives in the service
// package; repositories only build and execute queries.
package repo

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	gormlogger "gorm.io/gorm/logger"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/web"
)

// Store wraps the GORM handle shared by all repositories.
type Store struct {
	DB *gorm.DB
}

// Open creates the MySQL connection pool.
func Open(cfg *config.Config, loc *time.Location) (*Store, error) {
	db, err := openDatabase(cfg, loc, false)
	if err != nil {
		return nil, err
	}
	return &Store{DB: db}, nil
}

// OpenMigration opens a connection that allows multi-statement SQL, used by
// the -migrate flag only.
func OpenMigration(cfg *config.Config, loc *time.Location) (*gorm.DB, error) {
	return openDatabase(cfg, loc, true)
}

func openDatabase(cfg *config.Config, loc *time.Location, multiStatements bool) (*gorm.DB, error) {
	dsnCfg := mysqldriver.Config{
		User:                 cfg.Database.Username,
		Passwd:               cfg.Database.Password,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%d", cfg.Database.Host, cfg.Database.Port),
		DBName:               cfg.Database.Name,
		ParseTime:            true,
		Loc:                  loc,
		AllowNativePasswords: true,
		MultiStatements:      multiStatements,
		Params: map[string]string{
			"charset":   cfg.Database.Charset,
			"collation": "utf8mb4_unicode_ci",
			// Force the session timezone so TIMESTAMP values are always
			// interpreted as Asia/Shanghai regardless of the MySQL host TZ.
			"time_zone": "'+08:00'",
		},
	}
	gormLog := gormlogger.New(log.New(os.Stdout, "", log.LstdFlags), gormlogger.Config{
		SlowThreshold:             time.Second,
		LogLevel:                  gormlogger.Warn,
		IgnoreRecordNotFoundError: true,
		Colorful:                  false,
	})
	db, err := gorm.Open(gormmysql.Open(dsnCfg.FormatDSN()), &gorm.Config{
		Logger:                                   gormLog,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	return db, nil
}

func (s *Store) Close() error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// AutoMigrate creates/updates the schema for development environments.
func (s *Store) AutoMigrate(models ...any) error {
	return s.DB.AutoMigrate(models...)
}

// ListPage executes a count query and a paginated fetch.
func ListPage[T any](base *gorm.DB, p *web.BaseParam, defaults ...web.OrderItem) ([]T, int64, error) {
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []T
	orders := web.OrdersFromParam(p)
	if len(orders) == 0 && len(defaults) == 0 {
		// Every paged business list defaults to newest first. Callers can still
		// override this with an explicit sort parameter or their own defaults.
		defaults = []web.OrderItem{{Column: "create_time", Desc: true}}
	}
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, orders, defaults...)
	q = web.Paginate(q, p)
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListPageOrdered executes a paginated query with pre-qualified orders.
func ListPageOrdered[T any](base *gorm.DB, p *web.BaseParam, orders []web.OrderItem, defaults ...web.OrderItem) ([]T, int64, error) {
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []T
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, orders, defaults...)
	q = web.Paginate(q, p)
	if err := q.Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListAllOrdered executes a non-paginated query with pre-qualified orders.
func ListAllOrdered[T any](base *gorm.DB, orders []web.OrderItem, defaults ...web.OrderItem) ([]T, error) {
	var list []T
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, orders, defaults...)
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListAll executes an ordered, non-paginated query.
func ListAll[T any](base *gorm.DB, p *web.BaseParam, defaults ...web.OrderItem) ([]T, error) {
	var list []T
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, web.OrdersFromParam(p), defaults...)
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// Exists reports whether a query returns at least one row.
func Exists(db *gorm.DB) (bool, error) {
	var count int64
	if err := db.Session(&gorm.Session{}).Limit(1).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// SoftDelete marks rows as deleted (logic delete) by primary key.
func SoftDelete(db *gorm.DB, model any, pkColumn string, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	return db.Model(model).Where(pkColumn+" IN ?", ids).Update("deleted", 1).Error
}

// SoftDeleteWhere marks rows matching the query as deleted.
func SoftDeleteWhere(db *gorm.DB, model any, query *gorm.DB) error {
	var ids []int
	if err := query.Session(&gorm.Session{}).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	return db.Model(model).Where("id IN ?", ids).Update("deleted", 1).Error
}

// IsDuplicateKey reports whether err is a MySQL duplicate entry error.
func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1062
	}
	return false
}

// IsNoRows reports whether err is sql.ErrNoRows.
func IsNoRows(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows)
}

// LogSQLError logs database errors without aborting control flow.
func LogSQLError(message string, err error) {
	if err != nil {
		slog.Error(message, "error", err)
	}
}

// Transaction runs fn inside a database transaction.
func (s *Store) Transaction(fn func(tx *gorm.DB) error) error {
	return s.DB.Transaction(fn)
}

var clauseLockingUpdate = clause.Locking{Strength: "UPDATE"}

// ForUpdate locks the selected row(s) until the transaction commits.
func ForUpdate(db *gorm.DB) *gorm.DB {
	return db.Clauses(clauseLockingUpdate)
}
