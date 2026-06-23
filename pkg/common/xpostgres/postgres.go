package xpostgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"ping_chat/pkg/common/xlog"
	"ping_chat/pkg/conf"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	ERR_DB_INSTANCE_IS_EMPTY = errors.New("database instance is empty")
)

const (
	TransactionTimeout5s  = 5 * time.Second
	TransactionTimeout10s = 10 * time.Second
	TransactionTimeout30s = 30 * time.Second
	TransactionTimeout60s = 60 * time.Second
)

var (
	cli *PostgresClient
)

type PostgresClient struct {
	db        *gorm.DB
	readDB    *gorm.DB
	writeDB   *gorm.DB
	cfg       *conf.Postgres
	connected bool
}

func NewPostgresClient(cfg *conf.Postgres) *PostgresClient {
	var (
		err error
	)
	cli = &PostgresClient{cfg: cfg}
	if cfg == nil {
		return cli
	}

	cli.db, err = ConnectDB(cfg)
	cli.connected = err == nil

	// read_host/write_host 是可选配置；未配置时统一退回主连接。
	if cfg.ReadHost != "" {
		cli.readDB, _ = connectDB(cfg, cfg.ReadHost)
	}
	if cfg.WriteHost != "" {
		cli.writeDB, _ = connectDB(cfg, cfg.WriteHost)
	}
	return cli
}

func GetDB() *gorm.DB {
	if cli == nil || cli.cfg == nil {
		return nil
	}
	if cli.db == nil {
		var (
			err error
		)
		cli.db, err = ConnectDB(cli.cfg)
		cli.connected = err == nil
	}
	return cli.db
}

func GetReadDB() *gorm.DB {
	if cli == nil {
		return nil
	}
	if cli.readDB != nil {
		return cli.readDB
	}
	return GetDB()
}

func GetWriteDB() *gorm.DB {
	if cli == nil {
		return nil
	}
	if cli.writeDB != nil {
		return cli.writeDB
	}
	return GetDB()
}

func GetTX() *gorm.DB {
	db := GetWriteDB()
	if db == nil {
		return nil
	}
	return db.Begin()
}

// Transaction 统一使用写库开启事务。
func Transaction(handle func(tx *gorm.DB) (err error)) (err error) {
	var (
		db   *gorm.DB
		terr error
	)
	db = GetWriteDB()
	if db == nil {
		err = ERR_DB_INSTANCE_IS_EMPTY
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), TransactionTimeout5s)
	defer cancel()

	tx := db.WithContext(ctx).Begin(&sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	err = handle(tx)
	if err != nil {
		terr = tx.Rollback().Error
		if terr != nil {
			xlog.Error(terr.Error())
		}
		return
	}
	err = tx.Commit().Error
	return
}

func ConnectDB(cfg *conf.Postgres) (db *gorm.DB, err error) {
	if cfg == nil {
		err = ERR_DB_INSTANCE_IS_EMPTY
		return
	}
	return connectDB(cfg, cfg.Host)
}

func connectDB(cfg *conf.Postgres, host string) (db *gorm.DB, err error) {
	var (
		opts  *gorm.Config
		sqlDB *sql.DB
	)
	fillDefault(cfg)
	if host == "" {
		host = cfg.Host
	}

	opts = &gorm.Config{
		SkipDefaultTransaction: false,
		PrepareStmt:            false,
		Logger:                 newGormLogger(cfg),
	}

	db, err = gorm.Open(postgres.Open(dsn(cfg, host)), opts)
	if err != nil {
		xlog.Error(err.Error())
		return
	}

	sqlDB, err = db.DB()
	if err != nil {
		xlog.Error(err.Error())
		return
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetime) * time.Millisecond)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.MaxIdleTime) * time.Millisecond)
	return
}

func dsn(cfg *conf.Postgres, host string) string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		host,
		cfg.Username,
		cfg.Password,
		dbName(cfg),
		cfg.Port,
		cfg.SSLMode,
		cfg.TimeZone)
}

func newGormLogger(cfg *conf.Postgres) logger.Interface {
	if cfg.LogLevel == 0 {
		cfg.LogLevel = 4
	}
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.LogLevel(cfg.LogLevel),
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
}

func fillDefault(cfg *conf.Postgres) {
	if cfg.Port == "" {
		cfg.Port = "5432"
	}
	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}
	if cfg.TimeZone == "" {
		cfg.TimeZone = "Asia/Shanghai"
	}
}

func dbName(cfg *conf.Postgres) string {
	if cfg.Database != "" {
		return cfg.Database
	}
	return cfg.Db
}

func GetDbName(db *gorm.DB) string {
	var dbName string
	config, err := db.DB()
	if err != nil {
		fmt.Println("Failed to get database configuration:", err)
		return ""
	}
	err = config.QueryRow("SELECT current_database()").Scan(&dbName)
	if err != nil {
		fmt.Println("Failed to get database name:", err)
		return ""
	}
	return dbName
}

func Connected() bool {
	if cli == nil {
		return false
	}
	return cli.connected
}
