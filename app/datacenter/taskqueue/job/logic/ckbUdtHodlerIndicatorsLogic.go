//nolint:dupl
package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/fx"
	"github.com/zeromicro/go-zero/core/mr"
	"math"
	"strconv"
)

func (p *CkbUdtIndicatorsProcessor) calculateHolderIndicators(ctx context.Context, payload jobtypes.CkbUdtIndicatorsPayload, timestamp int64, indicators *model.CkbUdtIndicators) error {
	txIds, err := p.getUdtTransactionIdsByTimestamp(ctx, payload.Id, timestamp)
	if err != nil {
		return err
	}

	results, err := mr.MapReduce(
		func(source chan<- []int64) {
			chunkSize := 1000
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
		func(item []int64, writer mr.Writer[[]udtCellOutput], cancel func(error)) {
			if result, err := p.getUdtCellOutputs(ctx, payload.TypeHash, timestamp, item); err != nil {
				cancel(err)
			} else {
				writer.Write(result)
			}
		},
		func(pipe <-chan []udtCellOutput, writer mr.Writer[map[int64]float64], cancel func(error)) {
			aggregatedResults := make(map[int64]float64)
			for result := range pipe {
				for _, cellOutput := range result {
					aggregatedResults[cellOutput.AddressId] += cellOutput.UdtAmount
				}
			}

			writer.Write(aggregatedResults)
		},
	)

	if err != nil {
		return err
	}

	var aggregatedCellOutputs []udtCellOutput
	for addressId, udtAmount := range results {
		aggregatedCellOutputs = append(aggregatedCellOutputs, udtCellOutput{
			AddressId: addressId,
			UdtAmount: udtAmount,
		})
	}

	totalUdtAmount := p.calculateTotalUdtAmount(aggregatedCellOutputs)
	indicators.HoldersCount = int64(len(aggregatedCellOutputs))

	percentageDistribution := p.calculatePercentageDistribution(aggregatedCellOutputs, totalUdtAmount)
	jsonData, _ := json.Marshal(percentageDistribution)
	indicators.HoldersPercentageDistribution = string(jsonData)

	return nil
}

func (p *CkbUdtIndicatorsProcessor) getUdtTransactionIdsByTimestamp(ctx context.Context, udtId int64, timestamp int64) ([]int64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	clause := "INNER JOIN udt_transactions ON ckb_transactions.id = udt_transactions.ckb_transaction_id"
	query, args, _ := psql.Select("ckb_transactions.id").
		From("ckb_transactions").
		JoinClause(clause).
		Where(squirrel.Eq{"udt_transactions.udt_id": udtId}).
		Where(squirrel.LtOrEq{"ckb_transactions.block_timestamp": timestamp}).
		ToSql()

	var txnIds []int64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &txnIds, query, args...); err != nil {
		return nil, err
	}

	return txnIds, nil
}

func (p *CkbUdtIndicatorsProcessor) getUdtCellOutputs(ctx context.Context, udtTypeHash string, timestamp int64, txIds []int64) ([]udtCellOutput, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("cell_outputs.address_id as cell_outputs_address_id", "SUM(cell_outputs.udt_amount) as sum_cell_outputs_udt_amount").
		From("cell_outputs").
		Where(squirrel.LtOrEq{"cell_outputs.block_timestamp": timestamp}).
		Where(squirrel.Eq{"cell_outputs.type_hash": udtTypeHash}).
		Where(squirrel.Gt{"cell_outputs.udt_amount": 0}).
		Where(squirrel.Eq{"cell_outputs.ckb_transaction_id": txIds}).
		Where(
			squirrel.Or{
				squirrel.Eq{"status": 0},
				squirrel.And{
					squirrel.Eq{"status": 1},
					squirrel.GtOrEq{"consumed_block_timestamp": timestamp},
				},
			},
		).
		GroupBy("cell_outputs_address_id").
		OrderBy("sum_cell_outputs_udt_amount DESC").ToSql()

	var results []udtCellOutput
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	return results, nil
}

func (p *CkbUdtIndicatorsProcessor) calculateTotalUdtAmount(cellOutputs []udtCellOutput) float64 {
	totalUdtAmount := float64(0)
	for _, cellOutput := range cellOutputs {
		totalUdtAmount += cellOutput.UdtAmount
	}
	return totalUdtAmount
}

func (p *CkbUdtIndicatorsProcessor) calculatePercentageDistribution(cellOutputs []udtCellOutput, totalUdtAmount float64) holdersPercentageDistribution {
	if totalUdtAmount == 0 {
		return holdersPercentageDistribution{}
	}

	var sortedCellOutputs []udtCellOutput
	fx.From(func(source chan<- interface{}) {
		for _, cellOutput := range cellOutputs {
			source <- cellOutput
		}
	}).Sort(func(a, b interface{}) bool {
		return a.(udtCellOutput).UdtAmount > b.(udtCellOutput).UdtAmount
	}).ForEach(func(item interface{}) {
		sortedCellOutputs = append(sortedCellOutputs, item.(udtCellOutput))
	})

	return holdersPercentageDistribution{
		Top100: p.calculatePercentage(sortedCellOutputs[:min(100, len(sortedCellOutputs))], totalUdtAmount),
		Top50:  p.calculatePercentage(sortedCellOutputs[:min(50, len(sortedCellOutputs))], totalUdtAmount),
		Top20:  p.calculatePercentage(sortedCellOutputs[:min(20, len(sortedCellOutputs))], totalUdtAmount),
		Top10:  p.calculatePercentage(sortedCellOutputs[:min(10, len(sortedCellOutputs))], totalUdtAmount),
	}
}

func (p *CkbUdtIndicatorsProcessor) calculatePercentage(cellOutputs []udtCellOutput, totalUdtAmount float64) float64 {
	udtAmount := float64(0)
	for _, cellOutput := range cellOutputs {
		udtAmount += cellOutput.UdtAmount
	}

	percentage := udtAmount / totalUdtAmount
	formattedPercentage, _ := strconv.ParseFloat(fmt.Sprintf("%.8f", percentage), 64)

	return formattedPercentage
}
