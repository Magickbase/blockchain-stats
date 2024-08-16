//nolint:dupl
package logic

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/model"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/Masterminds/squirrel"
	"github.com/zeromicro/go-zero/core/mr"
	"math"
)

func (p *CkbUdtIndicatorsProcessor) calcTransactionIndicators(ctx context.Context, payload jobtypes.CkbUdtIndicatorsPayload, startTimestamp, endTimestamp int64, indicators *model.CkbUdtIndicators) error {
	txIds, err := p.getTransactionIdsByTimestamp(ctx, payload.Id, startTimestamp, endTimestamp)
	if err != nil {
		return err
	}

	results, err := mr.MapReduce(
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
			inputUdtAmounts, err := p.getInputUdtAmounts(ctx, payload.TypeHash, item)
			if err != nil {
				cancel(err)
			}
			outputUdtAmounts, err := p.getOutputUdtAmounts(ctx, payload.TypeHash, item)
			if err != nil {
				cancel(err)
			}

			result := make(map[int64]float64)
			for txID, outputUdtAmount := range outputUdtAmounts {
				inputUdtAmount := inputUdtAmounts[txID]
				result[txID] = outputUdtAmount - inputUdtAmount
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

	if err != nil {
		return err
	}

	indicators.TransactionsCount = int64(len(results))
	for _, udtAmount := range results {
		indicators.TransactionsUdtAmount += udtAmount
	}

	return nil
}

func (p *CkbUdtIndicatorsProcessor) getTransactionIdsByTimestamp(ctx context.Context, udtId int64, startTimestamp, endTimestamp int64) ([]int64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	clause := "INNER JOIN udt_transactions ON ckb_transactions.id = udt_transactions.ckb_transaction_id"
	query, args, _ := psql.Select("ckb_transactions.id").
		From("ckb_transactions").
		JoinClause(clause).
		Where(squirrel.Eq{"udt_transactions.udt_id": udtId}).
		Where(squirrel.GtOrEq{"ckb_transactions.block_timestamp": startTimestamp}).
		Where(squirrel.Lt{"ckb_transactions.block_timestamp": endTimestamp}).
		ToSql()

	var txnIds []int64
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &txnIds, query, args...); err != nil {
		return nil, err
	}

	return txnIds, nil
}

func (p *CkbUdtIndicatorsProcessor) getInputUdtAmounts(ctx context.Context, typeHash string, txIds []int64) (map[int64]float64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("cell_outputs.ckb_transaction_id, SUM(cell_outputs.udt_amount) as sum_udt_amounts").
		From("cell_outputs").
		InnerJoin("cell_inputs ON cell_inputs.previous_cell_output_id = cell_outputs.id").
		Where(squirrel.Eq{"cell_outputs.type_hash": typeHash}).
		Where(squirrel.Eq{"cell_inputs.ckb_transaction_id": txIds}).
		GroupBy("cell_outputs.ckb_transaction_id").
		ToSql()

	var results []*transactionUdtAmounts
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	udtAmounts := make(map[int64]float64)
	for _, result := range results {
		udtAmounts[result.TxID] = result.UdtAmounts
	}

	return udtAmounts, nil
}

func (p *CkbUdtIndicatorsProcessor) getOutputUdtAmounts(ctx context.Context, typeHash string, txIds []int64) (map[int64]float64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	query, args, _ := psql.Select("ckb_transaction_id, SUM(udt_amount) as sum_udt_amounts").
		From("cell_outputs").
		Where(squirrel.Eq{"cell_outputs.type_hash": typeHash}).
		Where(squirrel.Eq{"ckb_transaction_id": txIds}).
		GroupBy("ckb_transaction_id").
		ToSql()

	var results []*transactionUdtAmounts
	if err := p.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &results, query, args...); err != nil {
		return nil, err
	}

	udtAmounts := make(map[int64]float64)
	for _, result := range results {
		udtAmounts[result.TxID] = result.UdtAmounts
	}

	return udtAmounts, nil
}
