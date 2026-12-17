package booking

import (
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// The SMS gateway stub listens on a fixed port for the whole package.
const gatewayAddr = "127.0.0.1:47613"

var calls atomic.Int32

func TestMain(m *testing.M) {
	ln, err := net.Listen("tcp", gatewayAddr)
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Fail the first two calls to exercise retries.
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})}
	go srv.Serve(ln)
	code := m.Run()
	srv.Close()
	os.Exit(code)
}

func TestReminderRetries(t *testing.T) {
	if err := Reminder("http://"+gatewayAddr, "p-1", 4, 500*time.Millisecond); err != nil {
		t.Fatal(err)
	}
}
