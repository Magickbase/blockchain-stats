package logic

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/redis"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	jobtypes "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/types"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
)

var tasks = [1]string{jobtypes.ScheduleBTCCheckInvalidRGBAssets}

type BTCSyncBlockProcessor struct {
	jobSvcCtx *jobsvc.ServiceContext
	svcCtx    *svc.ServiceContext
}

func NewBTCSyncBlockProcessor(svcCtx *svc.ServiceContext, jobSvcCtx *jobsvc.ServiceContext) *BTCSyncBlockProcessor {
	return &BTCSyncBlockProcessor{
		svcCtx:    svcCtx,
		jobSvcCtx: jobSvcCtx,
	}
}

func (b *BTCSyncBlockProcessor) ProcessTask(ctx context.Context, t *asynq.Task) (err error) {
	defer func() {
		if err != nil {
			logx.Error(err)
		}
	}()

	lastBlockHeight, err := b.svcCtx.RedisClient.GetCtx(ctx, redis.BTCLastSyncHeight)
	if err != nil {
		return err
	}

	height := 0
	if lastBlockHeight != "" {
		height, err = strconv.Atoi(lastBlockHeight)
		if err != nil {
			return err
		}
	}

	blockHash, err := b.svcCtx.BTCClient.GetBlockHash(int64(height))
	if err != nil {
		return err
	}

	block, err := b.svcCtx.BTCClient.GetBlockVerboseTx(blockHash)
	if err != nil {
		return err
	}

	jsonByte, err := json.Marshal(block)
	if err != nil {
		return err
	}

	if err := b.svcCtx.RedisClient.SetCtx(ctx, redis.GetBTCBlockInfoKey(int64(height)), string(jsonByte)); err != nil {
		return err
	}

	if err := b.svcCtx.RedisClient.SetCtx(ctx, redis.BTCLastSyncHeight, strconv.Itoa(height+1)); err != nil {
		return err
	}

	b.callSyncProcesses()

	return nil
}

func (b *BTCSyncBlockProcessor) callSyncProcesses() {
	s, _ := json.Marshal(struct{}{})
	for _, task := range tasks {
		info, err := b.jobSvcCtx.AsynqClient().Enqueue(asynq.NewTask(task, s))
		if err != nil {
			logx.Errorf("could not enqueue task: %v", err)
		}
		logx.Infof("Enqueued task: id=%s queue=%s", info.ID, info.Queue)
	}
}
