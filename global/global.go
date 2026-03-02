package global

import (
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"gin-web-starter/configs"
)

var (
	ServerConfig = &configs.ServerConfig{}
	WorkDir      string
	Env          string
	LogPath      string
	Logger       *zap.Logger
	DB           *gorm.DB
	Redis        redis.UniversalClient
	Location     *time.Location
	DefaultDT    time.Time
)

func IsProd() bool {
	return Env == "prod"
}
