package main

import (
	"flag"
	v1 "github.com/Magickbase/blockchain-stats/api/datacenter/v1"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/config"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/handler"
	btcHandler "github.com/Magickbase/blockchain-stats/app/datacenter/internal/handler/btc"
	"github.com/Magickbase/blockchain-stats/app/datacenter/internal/svc"
	"github.com/Magickbase/blockchain-stats/common/utils"
	"github.com/getsentry/sentry-go"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"

	errorx "github.com/Magickbase/blockchain-stats/common/errors"
)

var configFile = flag.String("f", "etc/datacenter-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// init sentry
	//internalSentry.InitSentry(server, c)

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)
	btcHandler.RegisterHandlers(server, ctx)

	// handle api errors
	httpx.SetErrorHandler(func(err error) (int, interface{}) {
		e := errors.FromError(err)

		if e.GetCode() >= 500 && !utils.IsKnownServerError(e) {
			logx.Errorf("internal server error: %v", err)
			sentry.CaptureException(err)

			return errorx.Data(v1.ErrorUnknown("internal server error"))
		}

		return errorx.Data(e)
	})

	logx.Infof("Starting blockchain-stats server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
