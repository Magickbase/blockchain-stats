//nolint:dupl
package logic

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/hibiken/asynq"
	//nolint:gomodguard
)

type CalcCkbHourlyTransactionStatsProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func (p *CalcCkbHourlyTransactionStatsProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	return nil
}

func NewCalcCkbHourlyTransactionStatsProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CalcCkbHourlyTransactionStatsProcessor {
	return &CalcCkbHourlyTransactionStatsProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}
