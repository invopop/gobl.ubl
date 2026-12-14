package profiles_test

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/invopop/gobl.ubl/tdd"
	_ "github.com/invopop/gobl.ubl/tdd/profiles"
)

// Importing the profiles registers every country, Slovakia among them.
func TestProfilesAreRegistered(t *testing.T) {
	keys := []cbc.Key{}
	for _, p := range tdd.AllProfiles() {
		keys = append(keys, p.Key)
	}
	assert.Equal(t, []cbc.Key{"sk"}, keys)

	p, err := tdd.ProfileFor("sk")
	require.NoError(t, err)
	assert.NotNil(t, p.BuildTaxDataDocument)
}
