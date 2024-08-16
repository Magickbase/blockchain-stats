package svc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/hibiken/asynq"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/zeromicro/go-zero/core/stores/postgres"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config             config.Config
	RedisClient        *redis.Redis
	CkbExplorerSqlConn sqlx.SqlConn
	AsynqClient        *asynq.Client

	CkbHourlyTransactionStatsModel model.CkbHourlyTransactionStatsModel
	CkbUdtIndicatorsModel          model.CkbUdtIndicatorsModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	sqlConn := sqlx.NewMysql(c.DatacenterDB.DataSource)
	ckbExplorerSqlConn := postgres.New(c.CkbExplorerDB.DataSource)
	redisClient := c.Redis.NewRedis()

	return &ServiceContext{
		Config:             c,
		RedisClient:        redisClient,
		CkbExplorerSqlConn: ckbExplorerSqlConn,
		AsynqClient:        NewAsynqClient(c),

		CkbHourlyTransactionStatsModel: model.NewCkbHourlyTransactionStatsModel(sqlConn, c.CacheRedis),
		CkbUdtIndicatorsModel:          model.NewCkbUdtIndicatorsModel(sqlConn, c.CacheRedis),
	}
}
