package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	. "gin-web-starter/global"
	"gin-web-starter/initialize"
	"gin-web-starter/middleware"
	"gin-web-starter/router"
)

func main() {
	initialize.InitLogger()
	initialize.InitConfig()
	initialize.InitDB()
	initialize.InitRedis()
	// 初始化时区
	Location, _ = time.LoadLocation("Asia/Shanghai")
	DefaultDT = time.Date(1970, 2, 1, 0, 0, 0, 0, Location)

	// 启动web服务
	engine := gin.New()
	engine.Use(
		middleware.GinZap(Logger),
		middleware.Cors())
	// 初始化路由
	router.InitRouter(engine)
	srv := &http.Server{
		Addr:    ServerConfig.Host + ":" + fmt.Sprintf("%d", ServerConfig.Port),
		Handler: engine,
	}
	Logger.Info(ServerConfig.Host + ":" + fmt.Sprintf("%d", ServerConfig.Port))
	// 监听端口并打开服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			Logger.Error("服务启动失败", zap.String("error ", err.Error()))
		}
	}()
	// 接收关闭信号
	quit := make(chan os.Signal)
	signal.Notify(quit, os.Interrupt)
	<-quit
	fmt.Println("Shutdown Server ...")
}

func init() {
	flag.StringVar(&WorkDir, "d", "./", "set work dir")
	flag.StringVar(&Env, "e", "dev", "set env")
	flag.StringVar(&LogPath, "l", "./logs", "set log path")
	flag.Parse()
}
