package config

import (
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Config struct {
	service.ServiceConf

	SentryConf SentryConf

	Host  string `json:",default=0.0.0.0"` //nolint:staticcheck
	Port  int
	Redis redis.RedisConf

	AsynqScheduler AsynqScheduler
}

type SentryConf struct {
	Dsn string
}
