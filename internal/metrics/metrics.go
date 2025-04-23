package metrics

func Init() {
	InitJobsQueuedGauge()
	InitRunnersGauge()
}
