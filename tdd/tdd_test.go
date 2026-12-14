package tdd

import (
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testProfile is a profile under a key no country uses.
func testProfile(key cbc.Key) *Profile {
	return &Profile{
		Key:       key,
		Receivers: Receivers{Sandbox: "0242:000001", Live: "0242:000002"},
		Report: func(_ []byte, _ *Request) (*Report, error) {
			return &Report{}, nil
		},
	}
}

func TestRegisterProfile(t *testing.T) {
	p := testProfile("test-registered")

	RegisterProfile(p)

	// It is found by its key and listed
	got, err := ProfileFor("test-registered")
	require.NoError(t, err)
	assert.Same(t, p, got)
	assert.Contains(t, AllProfiles(), p)
}

func TestRegisterProfileRefusesWhatCannotBeUsed(t *testing.T) {
	RegisterProfile(testProfile("test-twice"))

	tests := map[string]*Profile{
		"no profile":         nil,
		"no key":             testProfile(""),
		"no report function": {Key: "test-no-report"},
		"a key used twice":   testProfile("test-twice"),
	}
	for name, p := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Panics(t, func() { RegisterProfile(p) })
		})
	}
}

func TestProfileForAnUnknownKey(t *testing.T) {
	for _, key := range []cbc.Key{"", "test-unknown", "SK"} {
		p, err := ProfileFor(key)

		assert.ErrorIs(t, err, ErrInvalidInput, key)
		assert.Nil(t, p)
	}
}

func TestAllProfilesAreSortedByKey(t *testing.T) {
	RegisterProfile(testProfile("test-b"))
	RegisterProfile(testProfile("test-a"))

	keys := []cbc.Key{}
	for _, p := range AllProfiles() {
		keys = append(keys, p.Key)
	}

	assert.IsIncreasing(t, keys)
}

func TestReceiver(t *testing.T) {
	p := testProfile("test-receiver")

	assert.Equal(t, "0242:000001", p.Receiver(true))
	assert.Equal(t, "0242:000002", p.Receiver(false))
}
