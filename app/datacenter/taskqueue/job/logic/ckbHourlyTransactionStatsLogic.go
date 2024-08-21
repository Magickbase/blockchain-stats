//nolint:dupl
package logic

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/Masterminds/squirrel"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/mr"
)

type CkbHourlyTransactionStatsProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func NewCkbHourlyTransactionStatsProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CkbHourlyTransactionStatsProcessor {
	return &CkbHourlyTransactionStatsProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}

func (p *CkbHourlyTransactionStatsProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	startTimestamp, endTimestamp, err := p.generateTimeRange(ctx)
	if err != nil {
		return err
	}

	transactionCapacities, err := p.calcTransactionCapacities(ctx, startTimestamp, endTimestamp)
	if err != nil {
		return err
	}

	var totalCapacity float64
	for _, capacity := range transactionCapacities {
		totalCapacity += capacity
	}

	hourlyTransactionStats := &model.CkbHourlyTransactionStats{
		Timestamp:           sql.NullInt64{Int64: endTimestamp, Valid: true},
		TransactionCount:    int64(len(transactionCapacities)),
		TransactionCapacity: totalCapacity,
	}

	if _, err := p.svcCtx.CkbHourlyTransactionStatsModel.Upsert(ctx, hourlyTransactionStats); err != nil {
		return err
	}

	return nil
}

func (p *CkbHourlyTransactionStatsProcessor) generateTimeRange(ctx context.Context) (int64, int64, error) {
	stats, err := p.svcCtx.CkbHourlyTransactionStatsModel.GetLatestStats(ctx)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return 0, 0, err
	}

	var startTimestamp int64

	if errors.Is(err, model.ErrNotFound) {
		genesisTimestamp, err := p.getGenesisBlockTimestamp(ctx)
		if err != nil {
			return 0, 0, err
		}
		startTimestamp = genesisTimestamp
	} else {
		now := time.Now()
		previousHour := now.Truncate(time.Hour).Add(-time.Hour)
		milliseconds := previousHour.UnixMilli()
		latestTimestamp := stats.Timestamp.Int64

		if milliseconds < latestTimestamp {
			startTimestamp = milliseconds
		} else {
			startTimestamp = latestTimestamp
		}
	}

	endTimestamp := getNextHourTimestamp(startTimestamp)

	return startTimestamp, endTimestamp, nil
}

func (p *CkbHourlyTransactionStatsProcessor) getGenesisBlockTimestamp(ctx context.Context) (int64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("timestamp").From("blocks").Where(squirrel.Eq{"number": 0}).Limit(1).ToSql()

	var timestamp int64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowCtx(ctx, &timestamp, query, args...); err != nil {
		return 0, err
	}

	return timestamp, nil
}

func (p *CkbHourlyTransactionStatsProcessor) getTransactionsByTimestamp(ctx context.Context, startTimestamp, endTimestamp int64) ([]int64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("id").From("ckb_transactions").
		Where(squirrel.GtOrEq{"block_timestamp": startTimestamp}).
		Where(squirrel.LtOrEq{"block_timestamp": endTimestamp}).
		OrderBy("id ASC").
		ToSql()

	var txIds []int64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &txIds, query, args...); err != nil {
		return nil, err
	}

	return txIds, nil
}

func (p *CkbHourlyTransactionStatsProcessor) getInputCapacities(ctx context.Context, txIds []int64) (map[int64]float64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("cell_outputs.ckb_transaction_id, SUM(cell_outputs.capacity) as sum_capacities").
		From("cell_outputs").
		InnerJoin("cell_inputs ON cell_inputs.previous_cell_output_id = cell_outputs.id").
		Where(squirrel.Eq{"cell_outputs.cell_type": 0}).
		Where(squirrel.Eq{"cell_inputs.ckb_transaction_id": txIds}).
		GroupBy("cell_outputs.ckb_transaction_id").
		ToSql()

	var results []*TransactionCapacities
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	capacities := make(map[int64]float64)
	for _, result := range results {
		capacities[result.TxID] = result.Capacities
	}

	return capacities, nil
}

func (p *CkbHourlyTransactionStatsProcessor) getOutputCapacities(ctx context.Context, txIds []int64) (map[int64]float64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("ckb_transaction_id, SUM(capacity) as sum_capacities").
		From("cell_outputs").
		Where(squirrel.Eq{"cell_type": 0}).
		Where(squirrel.Eq{"ckb_transaction_id": txIds}).
		GroupBy("ckb_transaction_id").
		ToSql()

	var results []*TransactionCapacities
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	capacities := make(map[int64]float64)
	for _, result := range results {
		capacities[result.TxID] = result.Capacities
	}

	return capacities, nil
}

func (p *CkbHourlyTransactionStatsProcessor) calcTransactionCapacities(ctx context.Context, startTimestamp, endTimestamp int64) (map[int64]float64, error) {
	txIds, err := p.getTransactionsByTimestamp(ctx, startTimestamp, endTimestamp)
	if err != nil {
		return nil, err
	}

	return mr.MapReduce(
		func(source chan<- []int64) {
			chunkSize := 100
			chunkCount := int(math.Ceil(float64(len(txIds)) / float64(chunkSize)))
			for i := 0; i < chunkCount; i++ {
				start := i * chunkSize
				end := start + chunkSize
				if end > len(txIds) {
					end = len(txIds)
				}
				source <- txIds[start:end]
			}
		},
		func(item []int64, writer mr.Writer[map[int64]float64], cancel func(error)) {
			inputCapacities, err := p.getInputCapacities(ctx, item)
			if err != nil {
				cancel(err)
			}
			outputCapacities, err := p.getOutputCapacities(ctx, item)
			if err != nil {
				cancel(err)
			}

			result := make(map[int64]float64)
			for txID, outputCapacity := range outputCapacities {
				inputCapacity := inputCapacities[txID]
				result[txID] = outputCapacity - inputCapacity
			}

			writer.Write(result)
		},
		func(pipe <-chan map[int64]float64, writer mr.Writer[map[int64]float64], cancel func(error)) {
			aggregatedResults := make(map[int64]float64)
			for result := range pipe {
				for txID, value := range result {
					aggregatedResults[txID] = value
				}
			}
			writer.Write(aggregatedResults)
		},
	)
}

func getNextHourTimestamp(ms int64) int64 {
	// Convert the millisecond timestamp to a time.Time object
	t := time.Unix(0, ms*int64(time.Millisecond))

	// Calculate the next hour time
	nextHour := t.Truncate(time.Hour).Add(time.Hour)

	// Convert the next hour time back to a millisecond timestamp
	nextHourMs := nextHour.UnixNano() / int64(time.Millisecond)

	return nextHourMs
}

type TransactionCapacities struct {
	TxID       int64   `db:"ckb_transaction_id"`
	Capacities float64 `db:"sum_capacities"`
}
