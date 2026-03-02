package main

import (
	"gin-web-starter/global"
	"gin-web-starter/initialize"
	"flag"
	"fmt"
)

func init() {
	flag.StringVar(&global.WorkDir, "d", "./", "set work dir")
	flag.StringVar(&global.Env, "e", "dev", "set env")
	flag.Parse()

	global.Env = "dev"
	global.LogPath = "../logs"

	initialize.InitLogger()
	initialize.InitConfig()
	initialize.InitDB()
}

func main() {
	fmt.Println("foo test")
}
