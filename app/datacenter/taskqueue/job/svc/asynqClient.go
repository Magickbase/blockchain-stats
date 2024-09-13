package jobsvc

import (
	tc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/config"
	"github.com/hibiken/asynq"
)

func newAsynqClient(c tc.Config) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
	})
}
