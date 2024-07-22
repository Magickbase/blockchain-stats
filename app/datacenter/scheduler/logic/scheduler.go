package schedulerlogic

import schedulersvc "github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/svc"

type Scheduler struct {
	schedulerSvcCtx *schedulersvc.ServiceContext
}

func NewScheduler(schedulerSvcCtx *schedulersvc.ServiceContext) *Scheduler {
	return &Scheduler{
		schedulerSvcCtx: schedulerSvcCtx,
	}
}
