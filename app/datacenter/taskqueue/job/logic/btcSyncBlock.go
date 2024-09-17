package logic

import (
	"context"
	"encoding/json"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/redis"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
	"time"
)

var tasks = []string{}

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

func (b *BTCSyncBlockProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	lastBlockHeight, err := b.svcCtx.RedisClient.GetCtx(ctx, redis.BTCLastSyncHeight)
	if err != nil {
		logx.Error(err)
		return err
	}
	logx.Infof("start sync block height: %s", lastBlockHeight)

	height := 0
	if lastBlockHeight != "" {
		height, err = strconv.Atoi(lastBlockHeight)
		if err != nil {
			logx.Error(err)
			return err
		}
	}

	logx.Infof("start get block hash of block height %d", height)
	blockHash, err := b.svcCtx.BTCClient.GetBlockHash(int64(height))
	if err != nil {
		logx.Error(err)
		return err
	}
	logx.Infof("block hash %s of block height %d", blockHash, height)

	logx.Infof("start get block info of block height %d", height)
	block, err := b.svcCtx.BTCClient.GetBlockVerboseTx(blockHash)
	if err != nil {
		logx.Error(err)
		return err
	}
	logx.Infof("block %+v of block height %d", block, height)

	jsonByte, err := json.Marshal(block)
	if err != nil {
		logx.Error(err)
		return err
	}

	if err := b.svcCtx.RedisClient.SetexCtx(ctx, redis.GetBTCBlockInfoKey(int64(height)), string(jsonByte), int(time.Second*300)); err != nil {
		logx.Error(err)
		return err
	}
	logx.Infof("saved to redis")

	if err := b.svcCtx.RedisClient.SetCtx(ctx, redis.BTCLastSyncHeight, strconv.Itoa(height+1)); err != nil {
		logx.Error(err)
		return nil
	}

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
