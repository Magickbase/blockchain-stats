package schedulerlogic

import (
	"encoding/json"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

func (s *Scheduler) BTCSyncBlockInfo() {
	typeName := jobtypes.ScheduleBTCSyncBlockInfo
	payload, _ := json.Marshal(struct{}{})
	task := asynq.NewTask(typeName, payload, asynq.MaxRetry(5), asynq.Queue("sync_btc"))
	cronSpec := s.schedulerSvcCtx.Config.AsynqScheduler.CronSpec.BTCSyncBlock

	entryID, err := s.schedulerSvcCtx.AsynqScheduler.Register(cronSpec, task)
	if err != nil {
		logx.Errorf("[BTCSyncBlockInfoScheduler] scheduler error, %v", err)

		return
	}

	logx.Infof("[BTCSyncBlockInfoScheduler] entry: %q", entryID)
}

func (s *Scheduler) BTCSyncBlockInfoLost() {
	typeName := jobtypes.ScheduleBTCSyncBlockInfoLost
	payload, _ := json.Marshal(struct{}{})
	task := asynq.NewTask(typeName, payload, asynq.MaxRetry(5), asynq.Queue("sync_btc"))
	cronSpec := s.schedulerSvcCtx.Config.AsynqScheduler.CronSpec.BTCSyncBlock

	entryID, err := s.schedulerSvcCtx.AsynqScheduler.Register(cronSpec, task)
	if err != nil {
		logx.Errorf("[BTCSyncBlockInfoScheduler] scheduler error, %v", err)

		return
	}

	logx.Infof("[BTCSyncBlockInfoScheduler] entry: %q", entryID)
}
