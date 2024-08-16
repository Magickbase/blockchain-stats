//nolint:dupl
package logic

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"github.com/hibiken/asynq"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"time"
)

type CkbUdtIndicatorsProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func NewCkbUdtIndicatorsProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CkbUdtIndicatorsProcessor {
	return &CkbUdtIndicatorsProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}

func (p *CkbUdtIndicatorsProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var payload jobtypes.CkbUdtIndicatorsPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return errors.Wrapf(err, "CkbUdtIndicatorsPayload err: %v, payload: %+v", err, t.Payload())
	}

	if payload == (jobtypes.CkbUdtIndicatorsPayload{}) {
		if udts, err := p.getPublishedUdts(ctx); err != nil {
			return err
		} else {
			for _, udt := range udts {
				if err := p.generateExecutorTask(ctx, udt); err != nil {
					return err
				}
			}
		}
	} else {
		if err := p.calcIndicators(ctx, payload); err != nil {
			return err
		}
	}

	return nil
}

func (p *CkbUdtIndicatorsProcessor) getPublishedUdts(ctx context.Context) ([]udt, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("id, type_hash").From("udts").
		Where(squirrel.Eq{"published": true}).
		Where(squirrel.Eq{"udt_type": utils.UdtTypeFilterForIndicators()}).
		ToSql()

	var udts []udt
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &udts, query, args...); err != nil {
		return nil, err
	}

	return udts, nil
}

func (p *CkbUdtIndicatorsProcessor) generateExecutorTask(ctx context.Context, udt udt) error {
	typeName := jobtypes.ScheduleCkbUdtIndicators
	payload, _ := json.Marshal(jobtypes.CkbUdtIndicatorsPayload{Id: udt.Id, TypeHash: udt.TypeHash})
	taskId := fmt.Sprintf("%s:%s", typeName, udt.TypeHash)
	task := asynq.NewTask(typeName, payload, asynq.MaxRetry(1), asynq.TaskID(taskId))
	_, err := p.svcCtx.AsynqClient.EnqueueContext(ctx, task, asynq.Queue("ckb_stats"))
	if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		logx.Errorf("[CkbUdtIndicatorsProcessor] task enqueue err: %v", err)
		return err
	}

	return nil
}

func (p *CkbUdtIndicatorsProcessor) calcIndicators(ctx context.Context, payload jobtypes.CkbUdtIndicatorsPayload) error {
	indicator, err := p.svcCtx.CkbUdtIndicatorsModel.GetLatestIndicator(ctx, payload.Id)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}

	var ms int64 = 0
	if err == nil {
		ms = indicator.Timestamp.Int64
	}

	timeRange := generateUdtIndicatorsTimeRange(ms)
	if len(timeRange) == 1 {
		return nil
	}

	for i := 0; i < len(timeRange)-1; i++ {
		startTimestamp, endTimestamp := timeRange[i], timeRange[i+1]
		logx.Infof("[CkbUdtIndicatorsProcessor] typeHash: %s, startTimestamp: %v, endTimestamp: %v", payload.TypeHash, startTimestamp, endTimestamp)

		indicators := &model.CkbUdtIndicators{UdtId: payload.Id, Timestamp: sql.NullInt64{Int64: endTimestamp, Valid: true}}

		if err := p.calcTransactionIndicators(ctx, payload, startTimestamp, endTimestamp, indicators); err != nil {
			return err
		}

		if err := p.calculateHolderIndicators(ctx, payload, endTimestamp, indicators); err != nil {
			return err
		}

		if _, err := p.svcCtx.CkbUdtIndicatorsModel.Upsert(ctx, indicators); err != nil {
			return err
		}
	}

	return nil
}

func generateUdtIndicatorsTimeRange(ms int64) []int64 {
	now := time.Now().UTC()
	var timeRange []int64

	endOfDayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(-time.Hour * 24)
	var startDayUTC time.Time

	if ms == 0 {
		startDayUTC = endOfDayUTC.AddDate(-1, 0, 0)
	} else {
		startDayUTC = time.UnixMilli(ms).UTC()
	}

	for endOfDayUTC.After(startDayUTC) || endOfDayUTC.Equal(startDayUTC) {
		timeRange = append(timeRange, endOfDayUTC.UnixMilli())
		endOfDayUTC = endOfDayUTC.AddDate(0, 0, -1)
	}

	for i, j := 0, len(timeRange)-1; i < j; i, j = i+1, j-1 {
		timeRange[i], timeRange[j] = timeRange[j], timeRange[i]
	}

	return timeRange
}

type (
	udt struct {
		Id       int64  `json:"id"`
		TypeHash string `json:"type_hash"`
	}

	udtCellOutput struct {
		AddressId int64   `json:"cell_outputs_address_id"`
		UdtAmount float64 `json:"sum_cell_outputs_udt_amount"`
	}

	transactionUdtAmounts struct {
		TxID       int64   `db:"ckb_transaction_id"`
		UdtAmounts float64 `db:"sum_udt_amounts"`
	}

	holdersPercentageDistribution struct {
		Top100 float64 `json:"top100"`
		Top50  float64 `json:"top50"`
		Top20  float64 `json:"top20"`
		Top10  float64 `json:"top10"`
	}
)
