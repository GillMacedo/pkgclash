// Package billing charges invoices through a payment gateway.
package billing

import (
	"fmt"
	"net/http"
)

// Charge asks the gateway at url to charge cents.
func Charge(url string, cents int) error {
	resp, err := http.Post(fmt.Sprintf("%s/charge?cents=%d", url, cents), "text/plain", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway said %s", resp.Status)
	}
	return nil
}

// LateFee returns the fee for an invoice that is days late.
func LateFee(cents, days int) int {
	if days <= 30 {
		return 0
	}
	return cents / 50
}
