package schedulerlogic

import (
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

func (s *Scheduler) CkbDailyTransactionLeaderBoard() {
	typeName := jobtypes.ScheduleCkbDailyTransactionLeaderBoard
	task := asynq.NewTask(typeName, nil, asynq.MaxRetry(0), asynq.Queue("ckb_stats"))
	cronSpec := s.schedulerSvcCtx.Config.AsynqScheduler.CronSpec.CkbDailyTransactionLeaderBoard

	entryID, err := s.schedulerSvcCtx.AsynqScheduler.Register(cronSpec, task)
	if err != nil {
		logx.Errorf("[CkbDailyTransactionLeaderBoardScheduler] scheduler error, %v", err)

		return
	}

	logx.Infof("[CkbDailyTransactionLeaderBoardScheduler] entry: %q", entryID)
}
