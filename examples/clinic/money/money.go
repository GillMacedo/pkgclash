// Package money formats amounts in cents. It has no tests.
package money

import "fmt"

// Format formats cents as dollars.
func Format(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}
