package routes

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/logic"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
)

func RegisterHandlers(ctx context.Context, svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.Handle(jobtypes.ScheduleCkbHourlyTransactionStats, logic.NewCkbHourlyTransactionStatsProcessor(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleCkbDailyTransactionLeaderBoard, logic.NewCkbDailyTransactionLeaderBoardProcessor(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleCkbTopHolders, logic.NewCkbTopHoldersProcessor(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleCkbUdtIndicators, logic.NewCkbUdtIndicatorsProcessor(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleBTCSyncBlock, logic.NewBTCSyncBlockProcessor(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleBTCSyncBlockInfo, logic.NewBTCSyncBlockInfo(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleBTCSyncTransactions, logic.NewBtcSyncTransactions(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleBTCSyncVins, logic.NewBTCSyncVins(svcCtx, jobSvcCtx))
	mux.Handle(jobtypes.ScheduleBTCSyncVouts, logic.NewBTCSyncVouts(svcCtx, jobSvcCtx))

	return mux
}
