package initialize

import (
	"io"
	slog "log"
	"time"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"gin-web-starter/configs"
	. "gin-web-starter/global"
)

func InitDB() {
	DB = GetConnection(ServerConfig.Db)
}

// GetConnection 链接数据库
func GetConnection(dbConf configs.DbConf) (db *gorm.DB) {
	var err error
	db, err = gorm.Open(mysql.New(mysql.Config{
		DSN:                       dbConf.DbSource(),
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}), &gorm.Config{
		Logger: getGormLogger(),
	})
	if err != nil {
		Logger.Error("connect db error: ", zap.String("error ", err.Error()))
		panic(err)
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		Logger.Error("get db error: ", zap.String("error ", err.Error()))
		panic(err)
		return
	}
	// 连接池设置
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(60 * time.Second)

	Logger.Info("connect db success")
	return
}

func getGormLogger() logger.Interface {
	return logger.New(getGormLogWriter(), logger.Config{
		SlowThreshold:             200 * time.Millisecond, // 慢 SQL 阈值
		LogLevel:                  logger.Info,            // 日志级别
		IgnoreRecordNotFoundError: false,                  // 忽略ErrRecordNotFound（记录未找到）错误
		Colorful:                  false,                  // 禁用彩色打印
	})
}

// 自定义 gorm Writer
func getGormLogWriter() logger.Writer {
	var writer io.Writer
	// 自定义 Writer
	writer = &lumberjack.Logger{
		Filename:   "logs/sql.log",
		MaxSize:    20,
		MaxBackups: 30,
		MaxAge:     7,
		Compress:   true,
	}
	// 默认 writer = os.Stdout
	return slog.New(writer, "\r\n", slog.LstdFlags)
}
