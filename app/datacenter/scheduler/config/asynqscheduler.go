package config

type (
	AsynqScheduler struct {
		CronSpec CronSpec
	}

	CronSpec struct {
		CalcCkbHourlyTransactionStats string
	}
)
