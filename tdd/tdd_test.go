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
		BuildTaxDataDocument: func(_ []byte, _ *Request) (*Report, error) {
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
		"no profile":              nil,
		"no key":                  testProfile(""),
		"no BuildTaxDataDocument": {Key: "test-no-build"},
		"a key used twice":        testProfile("test-twice"),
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

func TestNewTaxDataDocumentFromInvoice(t *testing.T) {
	// A profile that records what it was asked to report
	var gotData []byte
	var gotReq *Request
	p := testProfile("test-new")
	p.BuildTaxDataDocument = func(data []byte, req *Request) (*Report, error) {
		gotData, gotReq = data, req
		return &Report{UUID: "report-1"}, nil
	}
	RegisterProfile(p)

	t.Run("the profile of the key builds the report", func(t *testing.T) {
		req := &Request{Role: RoleSender}

		report, err := NewTaxDataDocumentFromInvoice("test-new", []byte("<Invoice/>"), req)

		require.NoError(t, err)
		assert.Equal(t, "report-1", report.UUID)
		assert.Equal(t, []byte("<Invoice/>"), gotData)
		assert.Same(t, req, gotReq)
	})

	t.Run("an unknown key", func(t *testing.T) {
		report, err := NewTaxDataDocumentFromInvoice("test-unknown", []byte("<Invoice/>"), &Request{})

		assert.ErrorIs(t, err, ErrInvalidInput)
		assert.Nil(t, report)
	})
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
