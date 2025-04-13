package metrics

import (
	"log"

	"github.com/prometheus/client_golang/prometheus"
)

var TotalRunnersGauge = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "bombfork",
	Subsystem: "pool",
	Name:      "total_runners",
	Help:      "Number of runners",
})

func InitRunnersGauge() {
	prometheus.MustRegister(TotalRunnersGauge)
	log.Println("Registered runners gauge")
}
