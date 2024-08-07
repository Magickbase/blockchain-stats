//nolint:dupl
package logic

import (
	"context"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/Masterminds/squirrel"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/mr"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"strconv"
	"time"
)

type CkbDailyTransactionLeaderBoardProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func NewCkbDailyTransactionLeaderBoardProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *CkbDailyTransactionLeaderBoardProcessor {
	return &CkbDailyTransactionLeaderBoardProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}

func (p *CkbDailyTransactionLeaderBoardProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	rds := p.svcCtx.RedisClient

	// Delete leaderboard caches
	flushCaches(rds, utils.LeaderBoardScoreKey)
	flushCaches(rds, fmt.Sprintf(utils.LeaderBoardAddressKeyPrefix+"*"))

	timeRange := generateLeaderBoardTimeRange()
	for i := 0; i < len(timeRange)-1; i++ {
		startTimestamp, endTimestamp := timeRange[i], timeRange[i+1]
		logx.Infof("[CkbDailyTransactionLeaderBoardProcessor] startTimestamp: %v, endTimestamp: %v", startTimestamp, endTimestamp)

		if err := mr.Finish(func() (err error) {
			err = p.processInputCapacities(ctx, rds, startTimestamp, endTimestamp)

			return
		}, func() (err error) {
			err = p.processOutputCapacities(ctx, rds, startTimestamp, endTimestamp)

			return
		}); err != nil {
			return err
		}
	}

	newTimestamp := timeRange[len(timeRange)-1]
	if err := rds.Set(utils.LeaderBoardTimestampKey, strconv.FormatInt(newTimestamp, 10)); err != nil {
		return err
	}

	return nil
}

func (p *CkbDailyTransactionLeaderBoardProcessor) processInputCapacities(ctx context.Context, rds *redis.Redis, startTimestamp, endTimestamp int64) error {
	inputCapacities, err := p.getInputCapacities(ctx, startTimestamp, endTimestamp)
	if err != nil {
		return err
	}

	for _, input := range inputCapacities {
		if err := updateCapacityIncrement(rds, input.AddressId, input.Capacities, 0); err != nil {
			return err
		}
	}

	return nil
}

func (p *CkbDailyTransactionLeaderBoardProcessor) getInputCapacities(ctx context.Context, startTimestamp, endTimestamp int64) ([]AddressCapacities, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	clause := "LEFT OUTER JOIN cell_outputs ON cell_outputs.id = cell_inputs.previous_cell_output_id"
	query, args, _ := psql.Select("SUM(cell_outputs.capacity) AS sum_cell_outputs_capacity, cell_outputs.address_id AS cell_outputs_address_id").
		From("cell_inputs").
		JoinClause(clause).
		Where(squirrel.GtOrEq{"cell_outputs.block_timestamp": startTimestamp}).
		Where(squirrel.Lt{"cell_outputs.block_timestamp": endTimestamp}).
		GroupBy("cell_outputs_address_id").
		OrderBy("sum_cell_outputs_capacity DESC").
		ToSql()

	var results []AddressCapacities
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func (p *CkbDailyTransactionLeaderBoardProcessor) processOutputCapacities(ctx context.Context, rds *redis.Redis, startTimestamp, endTimestamp int64) error {
	inputCapacities, err := p.getOutputCapacities(ctx, startTimestamp, endTimestamp)
	if err != nil {
		return err
	}

	for _, output := range inputCapacities {
		if err := updateCapacityIncrement(rds, output.AddressId, 0, output.Capacities); err != nil {
			return err
		}
	}

	return nil
}

func (p *CkbDailyTransactionLeaderBoardProcessor) getOutputCapacities(ctx context.Context, startTimestamp, endTimestamp int64) ([]AddressCapacities, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("SUM(capacity) AS sum_cell_outputs_capacity, address_id AS cell_outputs_address_id").
		From("cell_outputs").
		Where(squirrel.GtOrEq{"cell_outputs.block_timestamp": startTimestamp}).
		Where(squirrel.Lt{"cell_outputs.block_timestamp": endTimestamp}).
		GroupBy("cell_outputs_address_id").
		ToSql()

	var results []AddressCapacities
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func generateLeaderBoardTimeRange() []int64 {
	now := time.Now().UTC()
	var timeRange []int64

	truncatedNow := now.Truncate(time.Hour)

	for i := 0; i <= 24; i++ {
		timeRange = append(timeRange, truncatedNow.UnixMilli())
		truncatedNow = truncatedNow.Add(-time.Hour)
	}

	for i, j := 0, len(timeRange)-1; i < j; i, j = i+1, j-1 {
		timeRange[i], timeRange[j] = timeRange[j], timeRange[i]
	}

	return timeRange
}

func updateCapacityIncrement(rds *redis.Redis, addressID int64, inputIncrement, outputIncrement float64) error {
	addressKey := fmt.Sprintf(utils.LeaderBoardAddressKeyPrefix+"%v", addressID)

	if _, err := rds.HincrbyFloat(addressKey, "input_capacities", inputIncrement); err != nil {
		return err
	}
	if _, err := rds.HincrbyFloat(addressKey, "output_capacities", outputIncrement); err != nil {
		return err
	}

	inputCapacitiesStr, _ := rds.Hget(addressKey, "input_capacities")
	inputCapacity, _ := strconv.ParseFloat(inputCapacitiesStr, 64)
	outputCapacitiesStr, _ := rds.Hget(addressKey, "output_capacities")
	outputCapacities, _ := strconv.ParseFloat(outputCapacitiesStr, 64)
	score := inputCapacity - outputCapacities

	if _, err := rds.ZaddFloat(utils.LeaderBoardScoreKey, score, strconv.FormatInt(addressID, 10)); err != nil {
		return err
	}

	return nil
}

func flushCaches(rds *redis.Redis, pattern string) {
	keys, _ := rds.Keys(pattern)
	//nolint:errcheck
	rds.Del(keys...)
}

type AddressCapacities struct {
	AddressId  int64   `db:"cell_outputs_address_id"`
	Capacities float64 `db:"sum_cell_outputs_capacity"`
}
