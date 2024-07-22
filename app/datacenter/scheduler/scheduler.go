package main

import (
	"context"
	"flag"
	"os"
	"time"

	"github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/routes"
	schedulersvc "github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/svc"

	"github.com/getsentry/sentry-go"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

var configFile = flag.String("f", "etc/scheduler.yaml", "the scheduler config file")

func main() {
	flag.Parse()
	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	logx.Infof("scheduler config: %+v", c)

	if err := c.SetUp(); err != nil {
		panic(err)
	}

	logx.Infof("conf: %+v", c)
	ctx := context.Background()
	schedulerContext := schedulersvc.NewServiceContext(c)
	routes.RegisterSchedulers(ctx, schedulerContext)

	initSentry(c)

	logx.Infof("datacenter-scheduler started at %s:%d...\n", c.Host, c.Port)

	if err := schedulerContext.AsynqScheduler.Run(); err != nil {
		logx.WithContext(ctx).Errorf("datacenter-scheduler err: %+v", err)
	}

	defer func() {
		if err := recover(); err != nil {
			sentry.CurrentHub().Recover(err)
			sentry.Flush(time.Second * 5)
		}
	}()
}

func initSentry(c config.Config) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              c.SentryConf.Dsn,
		TracesSampleRate: 0.3,
		ServerName:       "datacenter-scheduler",
		Environment:      c.Mode,
	})
	if err != nil {
		logx.Errorf("sentry.Init: %s", err)
		os.Exit(1)
	}

	sentry.CaptureMessage("datacenter-scheduler sentry works!")
}
