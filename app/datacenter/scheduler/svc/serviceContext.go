package schedulersvc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/config"
	"github.com/hibiken/asynq"
)

type ServiceContext struct {
	Config         config.Config
	AsynqScheduler *asynq.Scheduler
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:         c,
		AsynqScheduler: newAsynqScheduler(c),
	}
}
