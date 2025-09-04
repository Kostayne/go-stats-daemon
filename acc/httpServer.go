package acc

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type MetricsDTO struct {
	Metrics AccDataDTO `json:"metrics"`
}

type AccDataDTO struct {
	Counters map[string]int       `json:"counters"`
	Gauges   map[string]float64   `json:"gauges"`
	Timers   map[string]TimerData `json:"timers"`
}

func StartHttpServer(data *AccData, ctx context.Context) error {
	// Get HTTP port from environment variable, default to 3005
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "3005"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics, err := GetMetrics(data)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(metrics)
	})

	// Add health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:    "0.0.0.0:" + httpPort,
		Handler: mux,
	}

	go func() {
		log.Printf("Starting http server on port %s", httpPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Error while starting http server: %v \n", err)
		}
	}()

	// waiting for shutdown signal
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	server.Shutdown(shutdownCtx)
	return ctx.Err()
}

func GetMetrics(data *AccData) ([]byte, error) {
	counters := make(map[string]int)
	gauges := make(map[string]float64)
	timers := make(map[string]TimerData)

	data.Counters.Range(func(key, value interface{}) bool {
		counters[key.(string)] = value.(int)
		return true
	})

	data.Gauges.Range(func(key, value interface{}) bool {
		gauges[key.(string)] = value.(float64)
		return true
	})

	data.Timers.Range(func(key, value interface{}) bool {
		timers[key.(string)] = value.(TimerData)
		return true
	})

	metrics := MetricsDTO{
		Metrics: AccDataDTO{
			Counters: counters,
			Gauges:   gauges,
			Timers:   timers,
		},
	}

	jsonBytes, err := json.MarshalIndent(metrics, "", "  ")
	if err != nil {
		return nil, err
	}

	return jsonBytes, nil
}
