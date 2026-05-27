package logger

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// responseWriter wraps http.ResponseWriter to capture status code and size.
type responseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

// LogEntry defines the structure of the JSON log.
type LogEntry struct {
	Time       string  `json:"time"`
	Method     string  `json:"method"`
	URI        string  `json:"uri"`
	RemoteIP   string  `json:"remote_ip"`
	UserAgent  string  `json:"user_agent"`
	Status     int     `json:"status"`
	Size       int     `json:"size_bytes"`
	Latency    float64 `json:"latency_ms"`
}

// JSONLogger returns a middleware that logs requests and responses in JSON format.
func JSONLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{
			ResponseWriter: w,
			status:         http.StatusOK, // Default to 200
		}

		next.ServeHTTP(rw, r)

		latency := float64(time.Since(start).Nanoseconds()) / 1e6 // in ms

		entry := LogEntry{
			Time:      start.UTC().Format(time.RFC3339),
			Method:    r.Method,
			URI:       r.RequestURI,
			RemoteIP:  r.RemoteAddr,
			UserAgent: r.UserAgent(),
			Status:    rw.status,
			Size:      rw.size,
			Latency:   latency,
		}

		logBytes, err := json.Marshal(entry)
		if err == nil {
			log.Println(string(logBytes))
		}
	})
}
