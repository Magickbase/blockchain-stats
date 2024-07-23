package config

import (
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Config struct {
	service.ServiceConf

	CkbExplorerDB struct {
		DataSource string
	}

	Host  string `json:",default=0.0.0.0"` //nolint:staticcheck
	Port  int
	Redis redis.RedisConf

	SentryConf SentryConf
}

type SentryConf struct {
	Dsn string
}
