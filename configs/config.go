package configs

import "fmt"

type ServerConfig struct {
	Name  string    `mapstructure:"name"`
	Host  string    `mapstructure:"host"`
	Port  int       `mapstructure:"port"`
	Db    DbConf    `mapstructure:"db"`
	Redis RedisConf `mapstructure:"redis"`
}

type DbConf struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Charset  string `mapstructure:"charset"`
}

func (c DbConf) DbSource() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=true&loc=Asia%%2fShanghai",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		c.Charset,
	)
}

type RedisConf struct {
	Pwd string `mapstructure:"pwd" json:"pwd" yaml:"pwd"`
	Url string `mapstructure:"url" json:"url" yaml:"url"`
}
