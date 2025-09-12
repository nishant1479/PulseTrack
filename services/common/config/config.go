package config

import (
	"github.com/spf13/viper"
)

func Load(service string) *viper.Viper {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./services/" + service + "/internal/config")

	if err := v.ReadInConfig(); err != nil {
		panic(err)
	}
	return v
}
