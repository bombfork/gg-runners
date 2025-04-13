package metrics

import (
	"log"

	"github.com/prometheus/client_golang/prometheus"
)

var JobsQueuedGauge = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "bombfork",
	Subsystem: "job",
	Name:      "jobs_queued",
	Help:      "Number of jobs queued",
})

func InitJobsQueuedGauge() {
	prometheus.MustRegister(JobsQueuedGauge)
	log.Println("Registered jobs queued gauge")
}
