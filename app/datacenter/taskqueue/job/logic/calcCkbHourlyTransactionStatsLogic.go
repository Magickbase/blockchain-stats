//nolint:dupl
package logic

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/hibiken/asynq"
)

type CalcCkbHourlyTransactionStatsProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func (p *CalcCkbHourlyTransactionStatsProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	_, err := p.svcCtx.CkbHourlyTransactionStatsModel.GetLatestTransactionStats(ctx)

	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}

	return nil
}

func NewCalcCkbHourlyTransactionStatsProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CalcCkbHourlyTransactionStatsProcessor {
	return &CalcCkbHourlyTransactionStatsProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}
