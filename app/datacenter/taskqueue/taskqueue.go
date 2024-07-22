package main

import (
	"context"
	"flag"
	"os"
	"time"

	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	tc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/config"
	jobsvc "github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/job/svc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/taskqueue/routes"
	"github.com/getsentry/sentry-go"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	datacenterConfigFile = flag.String("f", "../etc/datacenter-api.yaml", "the datacenter config file")
	configFile           = flag.String("tf", "etc/taskqueue.yaml", "the task queue config file")
)

func main() {
	flag.Parse()

	var datacenterConf config.Config
	var taskQueueConf tc.Config
	conf.MustLoad(*datacenterConfigFile, &datacenterConf, conf.UseEnv())
	conf.MustLoad(*configFile, &taskQueueConf, conf.UseEnv())

	logx.Infof("datacenterConf config: %+v", datacenterConf)
	logx.Infof("taskQueueConf config: %+v", taskQueueConf)

	if err := taskQueueConf.SetUp(); err != nil {
		panic(err)
	}

	logx.Infof("conf: %+v", taskQueueConf)

	svcCtx := svc.NewServiceContext(datacenterConf)
	ctx := context.Background()
	jobSvcContext := jobsvc.NewServiceContext(taskQueueConf)
	mux := routes.RegisterHandlers(ctx, svcCtx, jobSvcContext)

	initSentry(taskQueueConf)

	logx.Infof("datacenter-task-queue started at %s:%d...\n", taskQueueConf.Host, taskQueueConf.Port)

	if err := jobSvcContext.AsynqServer.Run(mux); err != nil {
		logx.WithContext(ctx).Errorf("datacenter-task-queue err: %+v", err)
		os.Exit(1)
	}

	defer func() {
		if err := recover(); err != nil {
			sentry.CurrentHub().Recover(err)
			sentry.Flush(time.Second * 5)
		}
	}()
}

func initSentry(c tc.Config) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              c.SentryConf.Dsn,
		TracesSampleRate: 0.3,
		ServerName:       "datacenter-task-queue",
		Environment:      c.Mode,
	})
	if err != nil {
		logx.Errorf("sentry.Init: %s", err)
		os.Exit(1)
	}

	sentry.CaptureMessage("datacenter-task-queue sentry works!")
}
