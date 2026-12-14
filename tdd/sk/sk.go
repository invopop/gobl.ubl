// Package sk is the Slovak tax report profile: the Tax Data Document (TDD-SK 1.1.0) a
// delivery service sends the Financial Administration (C5) for every invoice it sends,
// as the seller or, for a self-billed one, as the buyer. It registers itself with
// pkg/tdd when imported.
//
// The TDD is built from the BIS document as it travels on the network, so its invoice
// UUID and contents match the invoice the other corners see.
package sk

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/l10n"

	"github.com/invopop/gobl.ubl/tdd"
)

/*
	Until 2030 Slovakia takes reports of domestic invoices only, sent to its access
	point C5 with an MLS asked for, and checked with the TDD-SK rules. Only the
	provider sending the invoice reports it, and only when the seller has a VAT ID.
	The architecture gives 0242:001180-TaxAuthority.SVK as an example of the tax
	authority's ID, but its SMP only publishes 0242:001180, so reports go there.

	Sources:
	  - Slovakia Solution Architecture V1.2.2, sections 6.2, 8 (table 3) and 9.3.2
	  - TDD-SK 1.1.0-hotfix examples, which name the tax authority SK-TAX
	  - Peppol code lists v9.8: the TDD-SK document type and process
*/

// Key is the key of the Slovak profile.
const Key = "sk"

// The tax authority the Slovak reports are for, and its access points.
var (
	authority = Authority{ID: "SK-TAX", Name: "Financial Administration of the Slovak Republic"}
	receivers = tdd.Receivers{Sandbox: "0242:001180", Live: "0242:001180"}
)

func init() {
	tdd.RegisterProfile(newProfile())
}

// newProfile defines the Slovak profile.
func newProfile() *tdd.Profile {
	return &tdd.Profile{
		Key:          Key,
		Name:         "Slovakia (TDD-SK)",
		Country:      l10n.SK,
		Receivers:    receivers,
		RequestMLS:   true,
		VESID:        PhormVESID,
		DocumentType: PeppolDocumentType,
		ProcessID:    PeppolProcessID,
		Report:       report,
	}
}

// report builds the Slovak TDD of a Peppol BIS invoice or credit note, as sender or
// receiver. It returns ErrNotReportable when Slovakia takes no report of it.
func report(data []byte, req *tdd.Request) (*tdd.Report, error) {
	// Make sure there is a request
	if req == nil {
		return nil, fmt.Errorf("%w: no report request", tdd.ErrInvalidInput)
	}

	// Fill in the report's parameters, with the defaults
	params := Params{
		Role:         req.Role,
		Type:         req.Type,
		Authority:    authority,
		ReceiverSPID: receivers.Live,
		ProviderSPID: req.ProviderSPID,
		ReportUUID:   uuid.NewString(),
	}
	if req.Sandbox {
		params.ReceiverSPID = receivers.Sandbox
	}
	if err := params.normalize(); err != nil {
		return nil, err
	}

	// Decode the invoice or credit note
	doc, err := ubl.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("%w: reading the BIS document: %w", tdd.ErrInvalidInput, err)
	}
	inv, ok := doc.(*ubl.Invoice)
	if !ok {
		return nil, fmt.Errorf("%w: the document is not an invoice or credit note", tdd.ErrInvalidInput)
	}

	// Only invoices between Slovak parties are reported
	if partyCountry(inv.AccountingSupplierParty.Party) != l10n.SK || partyCountry(inv.AccountingCustomerParty.Party) != l10n.SK {
		return nil, fmt.Errorf("%w: the invoice is not between parties in Slovakia", tdd.ErrNotReportable)
	}

	// Build the TDD
	td, err := buildTaxData(inv, params)
	if err != nil {
		return nil, err
	}

	// Encode it as XML
	out, err := encode(td)
	if err != nil {
		return nil, err
	}

	// Return it with who sends it and where it goes
	reporter := td.ReportingParty.EndpointID
	return &tdd.Report{
		XML:      out,
		UUID:     params.ReportUUID,
		Sender:   reporter.SchemeID + ":" + reporter.Value,
		Receiver: params.ReceiverSPID,
	}, nil
}

// partyCountry returns the country of a party's postal address, which every Peppol
// BIS invoice carries for seller and buyer.
func partyCountry(party *ubl.Party) l10n.Code {
	if party == nil || party.PostalAddress == nil || party.PostalAddress.Country == nil {
		return l10n.CodeEmpty
	}
	return l10n.Code(strings.ToUpper(strings.TrimSpace(party.PostalAddress.Country.IdentificationCode)))
}
