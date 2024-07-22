package schedulersvc

import (
	"github.com/Magickbase/blockchain-stats/app/datacenter/scheduler/config"

	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
)

func newAsynqScheduler(c config.Config) *asynq.Scheduler {
	return asynq.NewScheduler(asynq.RedisClientOpt{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
	}, &asynq.SchedulerOpts{
		PostEnqueueFunc: func(info *asynq.TaskInfo, err error) {
			sentry.CaptureException(err)
		},
	})
}
