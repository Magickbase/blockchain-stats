package svc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model/ckbexplorer"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config          config.Config
	RedisClient     *redis.Redis
	CkbExplorerConf config.CkbExplorerConf

	CkbHourlyTransactionStatsModel model.CkbHourlyTransactionStatsModel
	CkbTransactionsModel           ckbexplorer.CkbTransactionsModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	sqlConn := sqlx.NewMysql(c.DatacenterDB.DataSource)
	explorerSqlConn := sqlx.NewSqlConn("postgres", c.CkbExplorerConf.DataSource)
	redisClient := c.Redis.NewRedis()

	return &ServiceContext{
		Config:          c,
		RedisClient:     redisClient,
		CkbExplorerConf: c.CkbExplorerConf,

		CkbHourlyTransactionStatsModel: model.NewCkbHourlyTransactionStatsModel(sqlConn, c.CacheRedis),
		CkbTransactionsModel:           ckbexplorer.NewCkbTransactionsModel(explorerSqlConn),
	}
}
