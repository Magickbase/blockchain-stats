package jobsvc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/config"
	"github.com/hibiken/asynq"
)

func newAsynqServer(c config.Config) *asynq.Server {
	return asynq.NewServer(asynq.RedisClientOpt{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
	}, asynq.Config{
		Concurrency: 20,
		Queues: map[string]int{
			"sync_btc":  4,
			"ckb_stats": 4,
			"default":   3,
			"low":       1,
		},
	})
}
