package sk

import (
	"fmt"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl.ubl/tdd"
)

//--------------------------------------------------------------------------------- Test Helpers

// convertToTDD is a test helper: it converts a Peppol BIS invoice or credit note (UBL XML)
// into TDD XML with the parameters the test gives, such as a fixed report ID and time, where
// the profile's buildTaxDataDocument picks its own.
func convertToTDD(data []byte, p Params) ([]byte, error) {
	// Check the parameters, filling in the defaults
	if err := p.normalize(); err != nil {
		return nil, err
	}

	// Decode the invoice or credit note
	doc, err := ubl.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the BIS document: %w", tdd.ErrInvalidInput, err)
	}

	// Create the invoice struct
	inv, ok := doc.(*ubl.Invoice)
	if !ok {
		return nil, fmt.Errorf("%w: the document is not an invoice or credit note", tdd.ErrInvalidInput)
	}

	// Fill in the TDD: its header and the trimmed copy of the document
	td, err := fillTaxDataDocument(inv, p)
	if err != nil {
		return nil, err
	}

	// Encode the TDD as XML
	return encode(td)
}
