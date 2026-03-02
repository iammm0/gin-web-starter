package initialize

import (
	"gin-web-starter/global"
	"code.sohuno.com/scaffold/scr"
)

func InitRedis() {
	var err error
	global.Redis, err = scr.NewRedisClient(&scr.RedisConf{
		Pwd:        global.ServerConfig.Redis.Pwd,
		PantherUrl: global.ServerConfig.Redis.Url,
	})
	if err != nil {
		panic(err)
	}
}
