package routes

import (
	"context"

	schedulerlogic "github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/logic"
	schedulersvc "github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/svc"
)

func RegisterSchedulers(ctx context.Context, schedulerSvcCtx *schedulersvc.ServiceContext) {
	scheduler := schedulerlogic.NewScheduler(schedulerSvcCtx)
	scheduler.CkbHourlyTransactionStats()
	scheduler.CkbDailyTransactionLeaderBoard()
	scheduler.CkbTopHolders()
	scheduler.CkbUdtIndicators()
	scheduler.BTCSyncBlock()
	scheduler.BTCSyncTransactions()
	scheduler.BTCSyncVins()
	scheduler.BTCSyncVouts()
	scheduler.BTCSyncBlockInfo()
	scheduler.BTCSyncBlockInfoLost()
	scheduler.BTCSyncTransactionsLost()
	scheduler.BTCSyncVoutsLost()
}
