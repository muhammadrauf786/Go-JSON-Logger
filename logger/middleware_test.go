package logger

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONLogger(t *testing.T) {
	// Redirect log output to a buffer for testing
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(nil) // reset afterwards

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Hello, World"))
	})

	loggerMiddleware := JSONLogger(handler)

	req, _ := http.NewRequest("POST", "/api/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	req.Header.Set("User-Agent", "TestAgent/1.0")

	rr := httptest.NewRecorder()

	loggerMiddleware.ServeHTTP(rr, req)

	// Validate response from handler
	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %v", rr.Code)
	}

	// Validate JSON log output
	logOutput := buf.String()
	if !strings.Contains(logOutput, `"method":"POST"`) {
		t.Errorf("Expected method POST in log, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, `"status":201`) {
		t.Errorf("Expected status 201 in log, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, `"uri":"/api/test"`) {
		t.Errorf("Expected uri in log, got: %s", logOutput)
	}
	if !strings.Contains(logOutput, `"size_bytes":12`) {
		t.Errorf("Expected size 12 in log, got: %s", logOutput)
	}
}
