package jobsvc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/config"
	"github.com/hibiken/asynq"
)

type ServiceContext struct {
	AsynqServer *asynq.Server
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		AsynqServer: newAsynqServer(c),
	}
}
