package initialize

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"

	. "gin-web-starter/global"
)

func GetEnvInfo(env string) bool {
	viper.AutomaticEnv()
	return viper.GetBool(env)
}

func InitConfig() {
	configFileName := fmt.Sprintf("%s/configs/%s.yaml",
		strings.TrimRight(WorkDir, "/"), strings.Trim(Env, "/"))

	v := viper.New()
	v.SetConfigFile(configFileName)
	if err := v.ReadInConfig(); err != nil {
		panic(err)
	}

	if err := v.Unmarshal(ServerConfig); err != nil {
		panic(err)
	}
}
