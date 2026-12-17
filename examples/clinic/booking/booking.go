// Package booking sends appointment reminders through an SMS gateway.
package booking

import (
	"fmt"
	"net/http"
	"time"
)

// Reminder sends a reminder to gatewayURL, retrying with backoff.
func Reminder(gatewayURL, patient string, tries int, backoff time.Duration) error {
	var last error
	for i := 0; i < tries; i++ {
		resp, err := http.Post(gatewayURL+"/sms?to="+patient, "text/plain", nil)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			err = fmt.Errorf("gateway said %s", resp.Status)
		}
		last = err
		time.Sleep(backoff)
	}
	return last
}
