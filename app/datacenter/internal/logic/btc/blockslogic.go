package btc

import (
	"context"
	btc "github.com/Magickbase/blockchain-stats/app/datacenter/internal/types/btc"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type BlocksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBlocksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BlocksLogic {
	return &BlocksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BlocksLogic) Blocks(req *btc.BlocksRequest) (resp *btc.BlocksResponse, err error) {

	return
}
