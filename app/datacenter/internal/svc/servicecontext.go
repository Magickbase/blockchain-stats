package svc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	"github.com/btcsuite/btcd/rpcclient"
	"github.com/hibiken/asynq"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/zeromicro/go-zero/core/stores/postgres"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config             config.Config
	BTCClient          *rpcclient.Client
	RedisClient        *redis.Redis
	CkbExplorerSqlConn sqlx.SqlConn
	AsynqClient        *asynq.Client
	model.BtcBlocksModel
	model.BtcMinersModel
	model.BtcTransactionsModel
	model.BtcVinsModel
	model.BtcVoutsModel

	CkbHourlyTransactionStatsModel model.CkbHourlyTransactionStatsModel
	CkbUdtIndicatorsModel          model.CkbUdtIndicatorsModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	sqlConn := sqlx.NewMysql(c.DatacenterDB.DataSource)
	ckbExplorerSqlConn := postgres.New(c.CkbExplorerDB.DataSource)
	redisClient := c.Redis.NewRedis()
	btcClient, err := rpcclient.New(&rpcclient.ConnConfig{
		Proxy:        "socks5://127.0.0.1:7890",
		Host:         c.Bitcoin.Host,
		User:         c.Bitcoin.User,
		Pass:         c.Bitcoin.Pass,
		HTTPPostMode: true,
	}, nil)
	if err != nil {
		panic(err)
	}

	return &ServiceContext{
		Config:             c,
		RedisClient:        redisClient,
		BTCClient:          btcClient,
		CkbExplorerSqlConn: ckbExplorerSqlConn,
		AsynqClient:        NewAsynqClient(c),

		CkbHourlyTransactionStatsModel: model.NewCkbHourlyTransactionStatsModel(sqlConn, c.CacheRedis),
		CkbUdtIndicatorsModel:          model.NewCkbUdtIndicatorsModel(sqlConn, c.CacheRedis),
		BtcBlocksModel:                 model.NewBtcBlocksModel(sqlConn, c.CacheRedis),
		BtcMinersModel:                 model.NewBtcMinersModel(sqlConn, c.CacheRedis),
		BtcTransactionsModel:           model.NewBtcTransactionsModel(sqlConn, c.CacheRedis),
		BtcVoutsModel:                  model.NewBtcVoutsModel(sqlConn, c.CacheRedis),
		BtcVinsModel:                   model.NewBtcVinsModel(sqlConn, c.CacheRedis),
	}
}
