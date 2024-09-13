package logic

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/redis"
	"github.com/btcsuite/btcd/btcjson"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/Masterminds/squirrel"
	"github.com/hibiken/asynq"
)

// type

type ConsumedBitcoinOutput struct {
	Txid string
	Vout BTCOutpoint
}

type BTCOutpoint struct {
	Txid  string
	Index uint32
}

type Outpoint struct {
	TxHash string
	Index  int64
}

type BTCCheckInvalidProcessor struct {
	BTCProcessor
}

type Script struct {
	CodeHash string
	HashType string
	Args     string
}

type Output struct {
	Lock Script
}

type Cell struct {
	Output
	Outpoint
}

type UnbindCell struct {
	ConsumedBy *ConsumedBitcoinOutput
	Outpoint   *Outpoint
}

func NewHatcheckInvalidProcessor(
	svcCtx *svc.ServiceContext,
	jobSvcCtx *jobsvc.ServiceContext,
) *BTCCheckInvalidProcessor {
	return &BTCCheckInvalidProcessor{
		BTCProcessor{
			svcCtx:    svcCtx,
			jobSvcCtx: jobSvcCtx,
		},
	}
}

func (b *BTCCheckInvalidProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	block, blockHeight, err := b.getBTCNextBlockTransactions(ctx)
	if err != nil {
		return err
	}

	if block == nil {
		return nil
	}

	unbindCells, err := b.filterUnbindCells(ctx, block.Tx)
	if err != nil {
		return err
	}

	if err := b.report(ctx, unbindCells); err != nil {
		return err
	}

	if err := b.svcCtx.RedisClient.Set("", strconv.Itoa(int(blockHeight)+1)); err != nil {
		return err
	}

	return nil
}

func (b *BTCCheckInvalidProcessor) report(ctx context.Context, unbindCells []*UnbindCell) error {
	var body io.Reader
	url := ""
	if _, err := http.NewRequestWithContext(ctx, "POST", url, body); err != nil {
		return err
	}

	return nil
}

func (b *BTCCheckInvalidProcessor) filterUnbindCells(
	ctx context.Context,
	txs []btcjson.TxRawResult,
) ([]*UnbindCell, error) {
	liveCells, err := b.getCKBLiveCells(ctx)
	if err != nil {
		return nil, err
	}

	consumedBTCOutputs, err := b.getConsumedBTCOutputs(txs)
	if err != nil {
		return nil, err
	}

	unbindCells := make([]*UnbindCell, 0)
	for _, consumedBTCOutput := range consumedBTCOutputs {
		args := b.buildRGBPPArgs(consumedBTCOutput.Txid, int64(consumedBTCOutput.Vout.Index))
		if cell := liveCells[args]; cell != nil {
			unbindCells = append(unbindCells, &UnbindCell{
				ConsumedBy: consumedBTCOutput,
				Outpoint: &Outpoint{
					TxHash: cell.Outpoint.TxHash,
					Index:  cell.Outpoint.Index,
				},
			})
		}
	}

	return unbindCells, nil
}

func (b *BTCCheckInvalidProcessor) buildRGBPPArgs(txid string, index int64) string {
	return strconv.FormatInt(index, 16) + strings.Replace(txid, "0x", "", -1)
}

func (b *BTCCheckInvalidProcessor) getConsumedBTCOutputs(txs []btcjson.TxRawResult) ([]*ConsumedBitcoinOutput, error) {
	consumedOutputs := make([]*ConsumedBitcoinOutput, 0)
	for _, tx := range txs {
		for _, vin := range tx.Vin {
			consumedOutputs = append(consumedOutputs, &ConsumedBitcoinOutput{
				Txid: tx.Txid,
				Vout: BTCOutpoint{
					Txid:  vin.Txid,
					Index: vin.Vout,
				},
			})
		}
	}
	return nil, nil
}

func (b *BTCCheckInvalidProcessor) getCKBLiveCells(ctx context.Context) (map[string]*Cell, error) {
	codeHash := ""
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	var sql string
	sql, _, _ = psql.
		Select("*").
		From("cell_outputs").
		Join("lock_script ON lock_script.id = cell_outputs.lock_script_id").
		Where(squirrel.Eq{"lock_script.code_hash": codeHash}).
		ToSql()

	var rows []*struct {
		CodeHash  string `db:"code_hash"`
		HashType  string `db:"hash_type"`
		Args      string `db:"args"`
		TxHash    string `db:"tx_hash"`
		CellIndex int64  `db:"cell_index"`
	}
	if err := b.svcCtx.CkbExplorerSqlConn.QueryRowsCtx(ctx, &rows, sql); err != nil {
		return nil, err
	}
	cells := make(map[string]*Cell)
	for _, row := range rows {
		cells[row.Args] = &Cell{
			Output: Output{
				Lock: Script{
					CodeHash: row.CodeHash,
					HashType: row.HashType,
					Args:     row.Args,
				},
			},
			Outpoint: Outpoint{
				TxHash: row.TxHash,
				Index:  row.CellIndex,
			},
		}
	}

	return cells, nil
}

func (b *BTCCheckInvalidProcessor) GetBTCHeightKey() string {
	return redis.BTCCheckInvalidHeight
}
