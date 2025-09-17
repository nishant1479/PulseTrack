package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	counters = map[string]prometheus.Counter{}
)

func StartServer(port string) {
	http.Handle("/metrics", promhttp.Handler())
	go http.ListenAndServe(":"+port, nil)
}

// EnsureCounter creates or returns a named counter
func EnsureCounter(name, help string) prometheus.Counter {
	if c, ok := counters[name]; ok {
		return c
	}
	c := prometheus.NewCounter(prometheus.CounterOpts{
		Name: name,
		Help: help,
	})
	prometheus.MustRegister(c)
	counters[name] = c
	return c
}

func IncrementCounter(name string) {
	c := EnsureCounter(name, name)
	c.Inc()
}
