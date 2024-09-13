package config

type (
	AsynqScheduler struct {
		CronSpec CronSpec
	}

	CronSpec struct {
		CkbHourlyTransactionStats      string
		CkbDailyTransactionLeaderBoard string
		CkbTopHolders                  string
		CkbUdtIndicators               string
		BTCSyncBlock                   string
	}
)
