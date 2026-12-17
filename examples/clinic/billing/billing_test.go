package billing

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestLateFee(t *testing.T) {
	if got := LateFee(10000, 45); got != 200 {
		t.Fatalf("LateFee(10000, 45) = %d, want 200", got)
	}
	// Simulates slower setup work before the gateway test.
	time.Sleep(400 * time.Millisecond)
}

func TestCharge(t *testing.T) {
	// The payment gateway stub uses the same fixed port as booking's SMS stub.
	ln, err := net.Listen("tcp", "127.0.0.1:47613")
	if err != nil {
		t.Fatalf("start gateway stub: %v", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})}
	go srv.Serve(ln)
	defer srv.Close()
	if err := Charge("http://127.0.0.1:47613", 1999); err != nil {
		t.Fatal(err)
	}
}
