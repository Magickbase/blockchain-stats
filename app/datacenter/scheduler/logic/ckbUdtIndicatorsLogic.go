package schedulerlogic

import (
	"encoding/json"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

func (s *Scheduler) CkbUdtIndicators() {
	typeName := jobtypes.ScheduleCkbUdtIndicators
	payload, _ := json.Marshal(jobtypes.CkbUdtIndicatorsPayload{})
	task := asynq.NewTask(typeName, payload, asynq.MaxRetry(0), asynq.Queue("ckb_stats"))
	cronSpec := s.schedulerSvcCtx.Config.AsynqScheduler.CronSpec.CkbUdtIndicators

	entryID, err := s.schedulerSvcCtx.AsynqScheduler.Register(cronSpec, task)
	if err != nil {
		logx.Errorf("[CkbUdtIndicatorsScheduler] scheduler error, %v", err)

		return
	}

	logx.Infof("[CkbUdtIndicatorsScheduler] entry: %q", entryID)
}
