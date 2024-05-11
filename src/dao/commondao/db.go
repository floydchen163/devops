package commondao

import (
	"devops/src/common"
	"devops/src/logger"
	"fmt"
	drive "gorm.io/driver/mysql"
	"gorm.io/gorm"
	ormLog "gorm.io/gorm/logger"
	baseLog "log"
	"os"
	"sync"
	"time"
)

type DbHandler func(db *gorm.DB) *gorm.DB

func PaginateHandler(p *common.Paginate) DbHandler {
	return func(db *gorm.DB) *gorm.DB {
		offset := p.GetOffset()
		pageSize := p.PageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

var (
	sqlDB *gorm.DB
	lock  sync.Mutex
)

func GetPool() *gorm.DB {
	if sqlDB != nil {
		return sqlDB
	}
	lock.Lock()
	defer lock.Unlock()
	if sqlDB != nil {
		return sqlDB
	}
	webConfig := common.GetWebConfigInstance()
	sqlDB = getPool(webConfig.GetSqlUser(), webConfig.GetSqlPassword(), webConfig.GetSqlAddress(), webConfig.GetSqlDbName())
	return sqlDB
}

func getPool(user string, password string, address string, dbName string) *gorm.DB {
	log := logger.GetInstance()
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, address, dbName)

	ormConfigLog := ormLog.New(baseLog.New(os.Stdout, "\r\n", baseLog.LstdFlags), ormLog.Config{
		SlowThreshold:             500 * time.Millisecond,
		LogLevel:                  ormLog.Warn,
		IgnoreRecordNotFoundError: false,
		Colorful:                  true,
	})
	db, err := gorm.Open(drive.New(drive.Config{
		DSN:                       dsn,
		DefaultStringSize:         256,   // string 类型字段的默认长度
		SkipInitializeWithVersion: false, // 根据当前 MySQL 版本自动配置
	}), &gorm.Config{
		Logger: ormConfigLog,
	})
	if err != nil {
		os.Exit(1)
		log.Info(fmt.Sprintf("connection address:%s cause error:%s", address, err.Error()))
		return nil
	}

	sqlDB = db
	conf, err := db.DB()
	if err != nil {
		log.Info(fmt.Sprintf("fetch db address:%s cause error:%s", address, err.Error()))
		return nil
	}
	conf.SetConnMaxLifetime(time.Minute * 10)
	conf.SetMaxOpenConns(50)
	conf.SetMaxIdleConns(15)
	conf.Ping()
	return sqlDB
}
