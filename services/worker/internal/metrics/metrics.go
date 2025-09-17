package metrics

import (
	"github.com/yourname/pulsetrack/services/common/metrics"
)

func InitWorkerMetrics() {
	metrics.EnsureCounter("pulsetrack_worker_events_processed_total", "total events processed by worker")
	metrics.EnsureCounter("pulsetrack_worker_db_write_errors_total", "db write errors in worker")
}
