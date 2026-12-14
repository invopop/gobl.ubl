package sk

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl.ubl/tdd"
)

// TDD-SK identifiers, unchanged in 1.1.0.
const (
	taxDataNamespace       = "urn:peppol:schema:sk-taxdata:1.0"
	taxDataCustomizationID = "urn:peppol:taxdata:sk-1"
	PeppolProcessID        = "urn:peppol:taxreporting"
	PeppolDocumentType     = "urn:peppol:schema:sk-taxdata:1.0::TaxData##urn:peppol:taxdata:sk-1::1.0"
	PhormVESID             = "org.peppol.taxdata:sk:1.1.0"
)

// Scope is the geographical scope of the transaction.
type Scope string

// Document scopes, Slovakia reports domestic transactions only.
const (
	ScopeDomestic Scope = "D"
)

// Authority is the tax authority the TDD is for.
type Authority struct {
	ID   string
	Name string
}

// Params are the TDD values that do not come from the invoice.
type Params struct {
	Role         tdd.Role
	Type         tdd.TypeCode // S when empty
	Scope        Scope        // D when empty
	Authority    Authority
	ReceiverSPID string    // tax authority's provider, "0242:<id>"
	ProviderSPID string    // our provider, "0242:<id>"
	ReportUUID   string    // random when empty
	IssuedAt     time.Time // now when zero
}

//--------------------------------------------------------------------------------- Convert

// convertToTDD converts a Peppol BIS invoice or credit note (UBL XML) into TDD XML.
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

	// Build the TDD: its header and the trimmed copy of the document
	td, err := buildTaxData(inv, p)
	if err != nil {
		return nil, err
	}

	// Encode the TDD as XML
	return encode(td)
}

//--------------------------------------------------------------------------------- Convert Utilities

// buildTaxData fills in the TDD of the document with the given parameters.
func buildTaxData(inv *ubl.Invoice, p Params) (*taxData, error) {
	// Only the provider that sends the document reports it, so a received one is never reported
	if p.Role != tdd.RoleSender {
		return nil, fmt.Errorf("%w: only the provider sending the invoice reports it", tdd.ErrNotReportable)
	}

	// The sender reports: the seller, or the buyer when the document is self-billed
	reporter := inv.AccountingSupplierParty.Party
	if strings.Contains(inv.CustomizationID, "poacc:selfbilling") {
		reporter = inv.AccountingCustomerParty.Party
	}

	// Make sure the seller has a VAT ID, only those documents are reported
	if vatScheme(inv.AccountingSupplierParty.Party) == nil {
		return nil, fmt.Errorf("%w: the seller has no VAT identifier", tdd.ErrNotReportable)
	}

	// Make sure the reporting party has a Peppol address
	if reporter == nil || reporter.EndpointID == nil || reporter.EndpointID.SchemeID == "" || reporter.EndpointID.Value == "" {
		return nil, fmt.Errorf("%w: the %s party has no electronic address", tdd.ErrInvalidInput, p.Role)
	}

	// Compute the invoice ID the report refers to
	invoiceID, err := invoiceUUID(inv)
	if err != nil {
		return nil, err
	}

	// Split the tax authority's and our provider IDs into scheme and value
	receiverScheme, receiverID, _ := strings.Cut(p.ReceiverSPID, ":")
	repScheme, repID, _ := strings.Cut(p.ProviderSPID, ":")

	// Fill in the TDD with the report details and a trimmed copy of the invoice
	td := &taxData{
		PXSNamespace:    taxDataNamespace,
		CACNamespace:    ubl.NamespaceCAC,
		CBCNamespace:    ubl.NamespaceCBC,
		CustomizationID: taxDataCustomizationID,
		ProfileID:       PeppolProcessID,
		UUID:            p.ReportUUID,
		IssueDate:       p.IssuedAt.Format(time.DateOnly),
		IssueTime:       p.IssuedAt.Format("15:04:05Z07:00"),
		TaxDataTypeCode: string(p.Type),
		DocumentScope:   string(p.Scope),
		ReporterRole:    string(p.Role),
		TaxAuthority:    taxAuthority{ID: p.Authority.ID, Name: p.Authority.Name},
		ReportingParty: endpointParty{EndpointID: ubl.EndpointID{
			SchemeID: reporter.EndpointID.SchemeID,
			Value:    reporter.EndpointID.Value,
		}},
		ReceivingParty: endpointParty{EndpointID: ubl.EndpointID{SchemeID: receiverScheme, Value: receiverID}},
		ReportersRepresentative: representativeParty{
			PartyIdentification: identification{ID: ubl.EndpointID{SchemeID: repScheme, Value: repID}},
		},
		ReportedTransaction: reportedTransaction{
			ReportedDocument: copyDocument(inv, invoiceID),
		},
	}

	// Return the TDD
	return td, nil
}

// encode writes the TDD as an XML document.
func encode(td *taxData) ([]byte, error) {
	// Turn the TDD into indented XML
	out, err := xml.MarshalIndent(td, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("tdd: encoding: %w", err)
	}

	// Return the XML with header on top
	return append([]byte(xml.Header), out...), nil
}

// normalize applies the defaults and rejects parameters no TDD can carry.
func (p *Params) normalize() error {
	// Make sure the role is C2 or C3
	if p.Role != tdd.RoleSender && p.Role != tdd.RoleReceiver {
		return fmt.Errorf("%w: reporter role %q must be C2 or C3", tdd.ErrInvalidInput, p.Role)
	}

	// Default to a first report, and make sure the type is a known one
	if p.Type == "" {
		p.Type = tdd.TypeSubmit
	}
	if p.Type != tdd.TypeSubmit && p.Type != tdd.TypeResubmit && p.Type != tdd.TypeDisregard {
		return fmt.Errorf("%w: type code %q must be S, R or D", tdd.ErrInvalidInput, p.Type)
	}

	// Default to domestic, the only scope Slovakia reports
	if p.Scope == "" {
		p.Scope = ScopeDomestic
	}
	if p.Scope != ScopeDomestic {
		return fmt.Errorf("%w: document scope %q must be D", tdd.ErrInvalidInput, p.Scope)
	}

	// Make sure the tax authority is given
	if p.Authority.ID == "" {
		return fmt.Errorf("%w: the tax authority ID (TDT-010) is required", tdd.ErrInvalidInput)
	}

	// Make sure the tax authority's provider ID is valid
	if !isSPID(p.ReceiverSPID) {
		return fmt.Errorf("%w: receiver %q must be a 0242 service provider ID such as 0242:001180", tdd.ErrInvalidInput, p.ReceiverSPID)
	}

	// Make sure our provider ID is valid
	if !isSPID(p.ProviderSPID) {
		return fmt.Errorf("%w: representative %q must be a 0242 service provider ID such as 0242:000770", tdd.ErrInvalidInput, p.ProviderSPID)
	}

	// Generate a report ID when none is given, otherwise make sure it is a version 4 UUID
	if p.ReportUUID == "" {
		p.ReportUUID = uuid.NewString()
	} else if id, err := uuid.Parse(p.ReportUUID); err != nil {
		return fmt.Errorf("%w: TDD UUID %q: %w", tdd.ErrInvalidInput, p.ReportUUID, err)
	} else if id.Version() != 4 {
		return fmt.Errorf("%w: TDD UUID %q must be version 4", tdd.ErrInvalidInput, p.ReportUUID)
	} else {
		p.ReportUUID = id.String() // the lowercase form with hyphens, whatever form was given
	}

	// Default the issue moment to now
	if p.IssuedAt.IsZero() {
		p.IssuedAt = time.Now().UTC()
	}
	return nil
}

// isSPID checks whether a participant is a provider ID, such as 0242:000770.
func isSPID(participant string) bool {
	// Split the participant into scheme and value
	scheme, value, ok := strings.Cut(participant, ":")

	// Make sure it is under the provider ID scheme, 0242
	if !ok || scheme != "0242" {
		return false
	}

	// Make sure the value looks like a provider ID, such as 000770 and not the certificate's POP000770
	spidRegexp := regexp.MustCompile(`(?i)^[0-9]{6}(-[0-9A-Z_]{3,12}(\.[0-9A-Z\-._~]{3,24})?)?$`)
	return spidRegexp.MatchString(value)
}
