package sk

import (
	"errors"
	"testing"

	"github.com/invopop/gobl.ubl/tdd"
)

// The official worked example gives this exact ID.
func TestInvoiceUUIDOfMatchesTheSRAExample(t *testing.T) {
	got, err := invoiceUUIDOf("0088", "5060012349998", "380", "33445566", "2026-01-13")
	if err != nil {
		t.Fatalf("invoice UUID: %v", err)
	}
	if want := "1780de4f-a87c-50cc-9d8a-f982abe36912"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestInvoiceUUIDOfNormalizesItsParts(t *testing.T) {
	want, err := invoiceUUIDOf("0088", "5060012349998", "380", "33445566", "2026-01-13")
	if err != nil {
		t.Fatalf("invoice UUID: %v", err)
	}

	cases := []struct {
		name  string
		parts []string
		same  bool
	}{
		{"spaces, tabs and line breaks around the values are trimmed", []string{" 0088", "5060012349998\t", "\r\n380", "33445566 ", "2026-01-13\n"}, true},
		{"case is kept", []string{"0088", "5060012349998", "380", "ABC-1", "2026-01-13"}, false},
		{"a different number gives another UUID", []string{"0088", "5060012349998", "380", "33445567", "2026-01-13"}, false},
		{"a different date gives another UUID", []string{"0088", "5060012349998", "380", "33445566", "2026-01-14"}, false},
		{"a different type gives another UUID", []string{"0088", "5060012349998", "381", "33445566", "2026-01-13"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := invoiceUUIDOf(c.parts...)
			if err != nil {
				t.Fatalf("invoice UUID: %v", err)
			}
			if (got == want) != c.same {
				t.Errorf("got %s, same as the example = %v, want %v", got, got == want, c.same)
			}
		})
	}

	t.Run("case changes the UUID", func(t *testing.T) {
		lower, _ := invoiceUUIDOf("0088", "5060012349998", "380", "abc-1", "2026-01-13")
		upper, _ := invoiceUUIDOf("0088", "5060012349998", "380", "ABC-1", "2026-01-13")
		if lower == upper {
			t.Error("the name is not case-normalized, so the UUIDs must differ")
		}
	})
}

func TestInvoiceUUIDOfRejectsMissingParts(t *testing.T) {
	cases := []struct {
		name  string
		parts []string
		want  error
	}{
		{"empty number", []string{"0088", "5060012349998", "380", "", "2026-01-13"}, tdd.ErrNotReportable},
		{"blank scheme", []string{" \t", "5060012349998", "380", "33445566", "2026-01-13"}, tdd.ErrNotReportable},
		{"too few parts", []string{"0088", "5060012349998", "380", "33445566"}, tdd.ErrInvalidInput},
		{"no parts", nil, tdd.ErrInvalidInput},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := invoiceUUIDOf(c.parts...)
			if !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestInvoiceUUIDWithoutDocument(t *testing.T) {
	if _, err := invoiceUUID(nil); !errors.Is(err, tdd.ErrInvalidInput) {
		t.Errorf("got %v, want %v", err, tdd.ErrInvalidInput)
	}
}
