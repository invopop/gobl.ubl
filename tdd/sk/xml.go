package sk

import (
	"encoding/xml"

	ubl "github.com/invopop/gobl.ubl"
)

// taxData is the whole TDD, its elements in the official order. It has no ID
// of its own, as the official rules reject one.
type taxData struct {
	XMLName      xml.Name `xml:"pxs:TaxData"`
	PXSNamespace string   `xml:"xmlns:pxs,attr"`
	CACNamespace string   `xml:"xmlns:cac,attr"`
	CBCNamespace string   `xml:"xmlns:cbc,attr"`

	CustomizationID         string              `xml:"cbc:CustomizationID"`
	ProfileID               string              `xml:"cbc:ProfileID"`
	UUID                    string              `xml:"cbc:UUID"`
	IssueDate               string              `xml:"cbc:IssueDate"`
	IssueTime               string              `xml:"cbc:IssueTime"`
	TaxDataTypeCode         string              `xml:"pxs:TaxDataTypeCode"`
	DocumentScope           string              `xml:"pxs:DocumentScope"`
	ReporterRole            string              `xml:"pxs:ReporterRole"`
	TaxAuthority            taxAuthority        `xml:"pxs:TaxAuthority"`
	ReportingParty          endpointParty       `xml:"pxs:ReportingParty"`
	ReceivingParty          endpointParty       `xml:"pxs:ReceivingParty"`
	ReportersRepresentative representativeParty `xml:"pxs:ReportersRepresentative"`
	ReportedTransaction     reportedTransaction `xml:"pxs:ReportedTransaction"`
}

// taxAuthority is the tax authority the TDD is for.
type taxAuthority struct {
	ID   string `xml:"cbc:ID"`
	Name string `xml:"cbc:Name,omitempty"`
}

// endpointParty is a party known only by its Peppol address.
type endpointParty struct {
	EndpointID ubl.EndpointID `xml:"cbc:EndpointID"`
}

// representativeParty is the provider reporting on the party's behalf, by its ID.
type representativeParty struct {
	PartyIdentification identification `xml:"cac:PartyIdentification"`
}

// identification is a party ID with its scheme.
type identification struct {
	ID ubl.EndpointID `xml:"cbc:ID"`
}

// reportedTransaction holds the one invoice the TDD reports.
type reportedTransaction struct {
	ReportedDocument reportedDocument `xml:"pxs:ReportedDocument"`
}

// reportedDocument is the trimmed copy of the invoice or credit note.
type reportedDocument struct {
	CustomizationID         string                  `xml:"cbc:CustomizationID"`
	ProfileID               string                  `xml:"cbc:ProfileID,omitempty"`
	ID                      string                  `xml:"cbc:ID"`
	UUID                    string                  `xml:"cbc:UUID"`
	IssueDate               string                  `xml:"cbc:IssueDate"`
	IssueTime               string                  `xml:"cbc:IssueTime,omitempty"`
	DocumentTypeCode        string                  `xml:"pxs:DocumentTypeCode"`
	Note                    string                  `xml:"cbc:Note,omitempty"`
	TaxPointDate            string                  `xml:"cbc:TaxPointDate,omitempty"`
	DocumentCurrencyCode    string                  `xml:"cbc:DocumentCurrencyCode"`
	TaxCurrencyCode         string                  `xml:"cbc:TaxCurrencyCode,omitempty"`
	InvoicePeriod           *ubl.Period             `xml:"cac:InvoicePeriod,omitempty"`
	BillingReference        []*ubl.BillingReference `xml:"cac:BillingReference,omitempty"`
	AccountingSupplierParty ubl.SupplierParty       `xml:"cac:AccountingSupplierParty"`
	AccountingCustomerParty ubl.CustomerParty       `xml:"cac:AccountingCustomerParty"`
	TaxRepresentativeParty  *ubl.Party              `xml:"cac:TaxRepresentativeParty,omitempty"`
	Delivery                *ubl.Delivery           `xml:"cac:Delivery,omitempty"`
	PaymentMeans            []ubl.PaymentMeans      `xml:"cac:PaymentMeans,omitempty"`
	AllowanceCharge         []ubl.AllowanceCharge   `xml:"cac:AllowanceCharge,omitempty"`
	TaxTotal                []ubl.TaxTotal          `xml:"cac:TaxTotal,omitempty"`
	MonetaryTotal           ubl.MonetaryTotal       `xml:"pxs:MonetaryTotal"`
	DocumentLines           []documentLine          `xml:"pxs:DocumentLine"`
}

// documentLine is one line of the trimmed copy.
type documentLine struct {
	ID                  string                 `xml:"cbc:ID"`
	Note                string                 `xml:"cbc:Note,omitempty"`
	InvoicedQuantity    *ubl.Quantity          `xml:"cbc:InvoicedQuantity,omitempty"`
	LineExtensionAmount ubl.Amount             `xml:"cbc:LineExtensionAmount"`
	InvoicePeriod       *ubl.Period            `xml:"cac:InvoicePeriod,omitempty"`
	AllowanceCharge     []*ubl.AllowanceCharge `xml:"cac:AllowanceCharge,omitempty"`
	Item                *ubl.Item              `xml:"cac:Item,omitempty"`
	Price               *ubl.Price             `xml:"cac:Price,omitempty"`
}
