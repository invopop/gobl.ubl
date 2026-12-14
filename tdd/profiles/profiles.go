// Package profiles loads every tax report profile, each registering itself with
// pkg/tdd, as GOBL's regimes package does for its regimes.
package profiles

import (
	// Import every country's profile, which adds itself to the tdd registry.
	_ "github.com/invopop/gobl.ubl/tdd/sk"
)
