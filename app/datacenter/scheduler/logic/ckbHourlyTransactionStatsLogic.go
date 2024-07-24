package schedulerlogic

import (
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

func (s *Scheduler) CkbHourlyTransactionStats() {
	typeName := jobtypes.ScheduleCkbHourlyTransactionStats
	task := asynq.NewTask(typeName, nil, asynq.MaxRetry(0), asynq.Queue("ckb_stats"))
	cronSpec := s.schedulerSvcCtx.Config.AsynqScheduler.CronSpec.CkbHourlyTransactionStats

	entryID, err := s.schedulerSvcCtx.AsynqScheduler.Register(cronSpec, task)
	if err != nil {
		logx.Errorf("[CkbHourlyTransactionStatsScheduler] scheduler error, %v", err)

		return
	}

	logx.Infof("[CkbHourlyTransactionStatsScheduler] entry: %q", entryID)
}
