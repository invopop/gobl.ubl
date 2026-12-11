package ubl

import (
	"encoding/xml"
	"fmt"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
)

// Main UBL Invoice Namespace
const (
	NamespaceUBLInvoice    = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	NamespaceUBLCreditNote = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"
)

// Schema locationa and customization constants
const (
	SchemaLocationInvoice     = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2 http://docs.oasis-open.org/ubl/os-UBL-2.1/xsd/maindoc/UBL-Invoice-2.1.xsd"
	SchemaLocationCrediteNote = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2 https://docs.oasis-open.org/ubl/os-UBL-2.1/xsd/maindoc/UBL-CreditNote-2.1.xsd"
)

// Invoice represents the root element of a UBL Invoice **or** Credit Note; the structures
// between the two types are so similar, that it doesn't make much sense to separate.
type Invoice struct {
	// Attributes
	XMLName        xml.Name
	CACNamespace   string `xml:"xmlns:cac,attr"`
	CBCNamespace   string `xml:"xmlns:cbc,attr"`
	QDTNamespace   string `xml:"xmlns:qdt,attr"`
	UDTNamespace   string `xml:"xmlns:udt,attr"`
	CCTSNamespace  string `xml:"xmlns:ccts,attr"`
	UBLNamespace   string `xml:"xmlns,attr"`
	XSINamespace   string `xml:"xmlns:xsi,attr"`
	EXTNamespace   string `xml:"xmlns:ext,attr"`
	SchemaLocation string `xml:"xsi:schemaLocation,attr,omitempty"`

	Extensions         *Extensions `xml:"ext:UBLExtensions,omitempty"`
	UBLVersionID       string      `xml:"cbc:UBLVersionID,omitempty"`
	CustomizationID    string      `xml:"cbc:CustomizationID,omitempty"`
	ProfileID          *IDType     `xml:"cbc:ProfileID,omitempty"`
	ProfileExecutionID string      `xml:"cbc:ProfileExecutionID,omitempty"`
	ID                 string      `xml:"cbc:ID"`
	CopyIndicator      bool        `xml:"cbc:CopyIndicator,omitempty"`
	UUID               string      `xml:"cbc:UUID,omitempty"`
	IssueDate          string      `xml:"cbc:IssueDate"`
	IssueTime          string      `xml:"cbc:IssueTime,omitempty"`
	DueDate            string      `xml:"cbc:DueDate,omitempty"`

	// CreditNoteTaxPointDate is the tax point date (BT-7) of a credit note. The
	// UBL CreditNote schema expects cbc:TaxPointDate here, before
	// cbc:CreditNoteTypeCode, while the Invoice schema expects it after cbc:Note
	// (see InvoiceTaxPointDate). Go does not allow two fields with the same
	// element name, so the type takes care of the output name.
	CreditNoteTaxPointDate TaxPointDate `xml:"cbc:CreditNoteTaxPointDate,omitempty"`

	InvoiceTypeCode    *IDType `xml:"cbc:InvoiceTypeCode,omitempty"`
	CreditNoteTypeCode *IDType `xml:"cbc:CreditNoteTypeCode,omitempty"`

	Note                           []string            `xml:"cbc:Note,omitempty"`
	InvoiceTaxPointDate            string              `xml:"cbc:TaxPointDate,omitempty"`
	DocumentCurrencyCode           string              `xml:"cbc:DocumentCurrencyCode,omitempty"`
	TaxCurrencyCode                string              `xml:"cbc:TaxCurrencyCode,omitempty"`
	PricingCurrencyCode            string              `xml:"cbc:PricingCurrencyCode,omitempty"`
	PaymentCurrencyCode            string              `xml:"cbc:PaymentCurrencyCode,omitempty"`
	PaymentAlternativeCurrencyCode string              `xml:"cbc:PaymentAlternativeCurrencyCode,omitempty"`
	AccountingCost                 string              `xml:"cbc:AccountingCost,omitempty"`
	LineCountNumeric               int                 `xml:"cbc:LineCountNumeric,omitempty"`
	BuyerReference                 string              `xml:"cbc:BuyerReference,omitempty"`
	InvoicePeriod                  []Period            `xml:"cac:InvoicePeriod,omitempty"`
	OrderReference                 *OrderReference     `xml:"cac:OrderReference,omitempty"`
	BillingReference               []*BillingReference `xml:"cac:BillingReference,omitempty"`
	DespatchDocumentReference      []Reference         `xml:"cac:DespatchDocumentReference,omitempty"`
	ReceiptDocumentReference       []Reference         `xml:"cac:ReceiptDocumentReference,omitempty"`
	StatementDocumentReference     []Reference         `xml:"cac:StatementDocumentReference,omitempty"`
	OriginatorDocumentReference    []Reference         `xml:"cac:OriginatorDocumentReference,omitempty"`
	ContractDocumentReference      []Reference         `xml:"cac:ContractDocumentReference,omitempty"`
	AdditionalDocumentReference    []Reference         `xml:"cac:AdditionalDocumentReference,omitempty"`
	ProjectReference               []ProjectReference  `xml:"cac:ProjectReference,omitempty"`
	Signature                      []Signature         `xml:"cac:Signature,omitempty"`
	AccountingSupplierParty        SupplierParty       `xml:"cac:AccountingSupplierParty"`
	AccountingCustomerParty        CustomerParty       `xml:"cac:AccountingCustomerParty"`
	PayeeParty                     *Party              `xml:"cac:PayeeParty,omitempty"`
	BuyerCustomerParty             *CustomerParty      `xml:"cac:BuyerCustomerParty,omitempty"`
	SellerSupplierParty            *SupplierParty      `xml:"cac:SellerSupplierParty,omitempty"`
	TaxRepresentativeParty         *Party              `xml:"cac:TaxRepresentativeParty,omitempty"`
	Delivery                       []*Delivery         `xml:"cac:Delivery,omitempty"`
	DeliveryTerms                  *DeliveryTerms      `xml:"cac:DeliveryTerms,omitempty"`
	PaymentMeans                   []PaymentMeans      `xml:"cac:PaymentMeans,omitempty"`
	PaymentTerms                   *PaymentTerms       `xml:"cac:PaymentTerms,omitempty"`
	PrepaidPayment                 []PrepaidPayment    `xml:"cac:PrepaidPayment,omitempty"`
	AllowanceCharge                []AllowanceCharge   `xml:"cac:AllowanceCharge,omitempty"`
	TaxExchangeRate                *ExchangeRate       `xml:"cac:TaxExchangeRate,omitempty"`
	PricingExchangeRate            *ExchangeRate       `xml:"cac:PricingExchangeRate,omitempty"`
	PaymentExchangeRate            *ExchangeRate       `xml:"cac:PaymentExchangeRate,omitempty"`
	PaymentAlternativeExchangeRate *ExchangeRate       `xml:"cac:PaymentAlternativeExchangeRate,omitempty"`
	TaxTotal                       []TaxTotal          `xml:"cac:TaxTotal,omitempty"`
	WithholdingTaxTotal            []TaxTotal          `xml:"cac:WithholdingTaxTotal,omitempty"`
	LegalMonetaryTotal             MonetaryTotal       `xml:"cac:LegalMonetaryTotal"`
	InvoiceLines                   []InvoiceLine       `xml:"cac:InvoiceLine,omitempty"`
	CreditNoteLines                []InvoiceLine       `xml:"cac:CreditNoteLine,omitempty"`
}

// rootCreditNote is the name of the root element of a UBL credit note.
const rootCreditNote = "CreditNote"

// TaxPointDate is a date that is always marshalled as a cbc:TaxPointDate
// element, regardless of the name of the field holding it.
type TaxPointDate string

// MarshalXML implements the xml.Marshaler interface.
func (d TaxPointDate) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name = xml.Name{Local: "cbc:TaxPointDate"}
	return e.EncodeElement(string(d), start)
}

// isCreditNote returns true when the document is a UBL CreditNote.
func (ui *Invoice) isCreditNote() bool {
	return ui.CreditNoteTypeCode != nil || ui.XMLName.Local == rootCreditNote
}

// taxPointDate returns the tax point date (BT-7) from whichever of the invoice
// or credit note fields is set.
func (ui *Invoice) taxPointDate() string {
	if ui.CreditNoteTaxPointDate != "" {
		return string(ui.CreditNoteTaxPointDate)
	}
	return ui.InvoiceTaxPointDate
}

// normalizeTaxPointDate moves the tax point date read from a credit note into
// its own field. When decoding, cbc:TaxPointDate is always read into
// InvoiceTaxPointDate as that is the field carrying the element's name.
func (ui *Invoice) normalizeTaxPointDate() {
	if ui.isCreditNote() && ui.InvoiceTaxPointDate != "" {
		ui.CreditNoteTaxPointDate = TaxPointDate(ui.InvoiceTaxPointDate)
		ui.InvoiceTaxPointDate = ""
	}
}

func ublInvoice(inv *bill.Invoice, o *options) (*Invoice, error) {
	tc, err := getTypeCode(inv)
	if err != nil {
		return nil, err
	}

	// Determine CustomizationID to use in output
	customizationID := o.spec.CustomizationID
	if o.spec.OutputCustomizationID != "" {
		customizationID = o.spec.OutputCustomizationID
	}

	profileID := o.spec.ProfileID

	// Create the UBL document
	out := &Invoice{
		XMLName:                 xml.Name{Local: "Invoice"},
		CACNamespace:            NamespaceCAC,
		CBCNamespace:            NamespaceCBC,
		QDTNamespace:            NamespaceQDT,
		UDTNamespace:            NamespaceUDT,
		UBLNamespace:            NamespaceUBLInvoice,
		CCTSNamespace:           NamespaceCCTS,
		XSINamespace:            NamespaceXSI,
		EXTNamespace:            NamespaceEXT,
		SchemaLocation:          SchemaLocationInvoice,
		CustomizationID:         customizationID,
		ID:                      invoiceNumber(inv.Series, inv.Code),
		IssueDate:               formatDate(inv.IssueDate),
		InvoiceTypeCode:         &IDType{Value: tc},
		DocumentCurrencyCode:    string(inv.Currency),
		AccountingSupplierParty: SupplierParty{Party: newParty(inv.Supplier)},
		AccountingCustomerParty: CustomerParty{Party: newParty(inv.Customer)},
	}

	// ProfileID is omitted when empty; when present it only carries a value here
	// (a country overlay may add the schemeID/schemeAgencyID attributes).
	if profileID != "" {
		out.ProfileID = &IDType{Value: profileID}
	}

	// PEPPOL-EN16931-R005 / BR-53: only map BT-6 when BT-111 can be given,
	// as BR-53 requires BT-111 whenever BT-6 is present. Both are gated by
	// accountingTax.
	if _, taxCurrency, ok := accountingTax(inv); ok {
		out.TaxCurrencyCode = string(taxCurrency)
	}

	if inv.Type.In(bill.InvoiceTypeCreditNote) {
		out.XMLName = xml.Name{Local: rootCreditNote}
		out.UBLNamespace = NamespaceUBLCreditNote
		out.SchemaLocation = SchemaLocationCrediteNote
		out.InvoiceTypeCode = nil
		out.CreditNoteTypeCode = &IDType{Value: tc}
	}

	// BT-7: VAT point date
	if inv.ValueDate != nil {
		if out.isCreditNote() {
			out.CreditNoteTaxPointDate = TaxPointDate(formatDate(*inv.ValueDate))
		} else {
			out.InvoiceTaxPointDate = formatDate(*inv.ValueDate)
		}
	}

	if len(inv.Notes) > 0 {
		var noteTexts []string
		for _, note := range inv.Notes {
			if text := formatNote(note); text != "" {
				noteTexts = append(noteTexts, text)
			}
		}

		if len(noteTexts) > 0 {
			out.Note = noteTexts
		}
	}

	out.addPreceding(inv.Preceding)
	out.addOrdering(inv.Ordering)
	out.addTaxPoint(inv.Tax)
	out.addCharges(inv)
	out.addTotals(inv)
	out.addLines(inv, o.format.SubLines)
	out.AddAttachments(inv.Attachments)

	if err = out.addPayment(inv); err != nil {
		return nil, err
	}
	if d := newDelivery(inv.Delivery); d != nil {
		out.Delivery = []*Delivery{d}
	}

	return out, nil
}

// taxPointCodeMap maps GOBL tax point keys to UNTDID 2005 codes for UBL.
var taxPointCodeMap = map[cbc.Key]string{
	tax.PointIssue:    "3",
	tax.PointDelivery: "35",
	tax.PointPayment:  "432",
}

// taxPointKeyMap is the reverse mapping from UNTDID 2005 codes to GOBL tax point keys.
var taxPointKeyMap = map[string]cbc.Key{
	"3":   tax.PointIssue,
	"35":  tax.PointDelivery,
	"432": tax.PointPayment,
}

// addTaxPoint maps the GOBL tax point key (BT-8) to the UBL InvoicePeriod DescriptionCode.
func (ui *Invoice) addTaxPoint(t *bill.Tax) {
	if t == nil || t.Point == cbc.KeyEmpty {
		return
	}
	code, ok := taxPointCodeMap[t.Point]
	if !ok {
		return
	}
	if len(ui.InvoicePeriod) == 0 {
		ui.InvoicePeriod = []Period{{}}
	}
	ui.InvoicePeriod[0].DescriptionCode = code
}

func invoiceNumber(series cbc.Code, code cbc.Code) string {
	if series == "" {
		return code.String()
	}
	return fmt.Sprintf("%s-%s", series, code)
}

// ExportInvoice is a convenience function that exports a GOBL envelope
// containing an invoice into a UBL Invoice or CreditNote document.
func ExportInvoice(env *gobl.Envelope, opts ...Option) (*Invoice, error) {
	doc, err := Export(env, opts...)
	if err != nil {
		return nil, err
	}
	inv, ok := doc.(*Invoice)
	if !ok {
		return nil, fmt.Errorf("expected invoice, got %T", doc)
	}
	return inv, nil
}

// Some countries don't differentiate between Invoice and notes
// treating all the same. This helper returns the invoice type
// based on XML name instead of gobl's invoice type key
func (ui *Invoice) getInvoiceTypeBasedOnXMLName() cbc.Key {
	switch ui.XMLName.Local {
	case rootCreditNote:
		return bill.InvoiceTypeCreditNote
	default:
		return bill.InvoiceTypeStandard
	}
}
