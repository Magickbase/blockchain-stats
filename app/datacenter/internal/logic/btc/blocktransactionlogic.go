package btc

import (
	"context"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	types "github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"
	"github.com/zeromicro/go-zero/core/logx"
)

type BlockTransactionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBlockTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BlockTransactionLogic {
	return &BlockTransactionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BlockTransactionLogic) BlockTransaction(
	req *types.BlockTransactionRequest,
) (resp *types.TransactionResponse, err error) {
	return
}
