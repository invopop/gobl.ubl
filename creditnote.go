package ubl

/*
	UBL gives invoices and credit notes nearly the same elements, but not in the same
order: a credit note has its tax point date before the type code, its contracts and
additional documents before the statement and originator ones, and its allowances and
charges after the exchange rates. The rest of the package only uses Invoice, and
creditNote exists just to write a credit note in its own order.

	Source: UBL 2.1, UBL-CreditNote-2.1.xsd (test/data/schema/maindoc)
*/

import "encoding/xml"

// creditNote has the fields of Invoice in the order of the credit note schema.
type creditNote struct {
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

	Extensions                     *Extensions         `xml:"ext:UBLExtensions,omitempty"`
	UBLVersionID                   string              `xml:"cbc:UBLVersionID,omitempty"`
	CustomizationID                string              `xml:"cbc:CustomizationID,omitempty"`
	ProfileID                      *IDType             `xml:"cbc:ProfileID,omitempty"`
	ProfileExecutionID             string              `xml:"cbc:ProfileExecutionID,omitempty"`
	ID                             string              `xml:"cbc:ID"`
	CopyIndicator                  bool                `xml:"cbc:CopyIndicator,omitempty"`
	UUID                           string              `xml:"cbc:UUID,omitempty"`
	IssueDate                      string              `xml:"cbc:IssueDate"`
	IssueTime                      string              `xml:"cbc:IssueTime,omitempty"`
	DueDate                        string              `xml:"cbc:DueDate,omitempty"`
	TaxPointDate                   string              `xml:"cbc:TaxPointDate,omitempty"`
	InvoiceTypeCode                *IDType             `xml:"cbc:InvoiceTypeCode,omitempty"`
	CreditNoteTypeCode             *IDType             `xml:"cbc:CreditNoteTypeCode,omitempty"`
	Note                           []string            `xml:"cbc:Note,omitempty"`
	DocumentCurrencyCode           string              `xml:"cbc:DocumentCurrencyCode,omitempty"`
	TaxCurrencyCode                string              `xml:"cbc:TaxCurrencyCode,omitempty"`
	PricingCurrencyCode            string              `xml:"cbc:PricingCurrencyCode,omitempty"`
	PaymentCurrencyCode            string              `xml:"cbc:PaymentCurrencyCode,omitempty"`
	PaymentAlternativeCurrencyCode string              `xml:"cbc:PaymentAlternativeCurrencyCode,omitempty"`
	AccountingCost                 string              `xml:"cbc:AccountingCost,omitempty"`
	LineCountNumeric               int                 `xml:"cbc:LineCountNumeric,omitempty"`
	BuyerReference                 string              `xml:"cbc:BuyerReference,omitempty"`
	InvoicePeriod                  []Period            `xml:"cac:InvoicePeriod,omitempty"`
	DiscrepancyResponse            []Response          `xml:"cac:DiscrepancyResponse,omitempty"`
	OrderReference                 *OrderReference     `xml:"cac:OrderReference,omitempty"`
	BillingReference               []*BillingReference `xml:"cac:BillingReference,omitempty"`
	DespatchDocumentReference      []Reference         `xml:"cac:DespatchDocumentReference,omitempty"`
	ReceiptDocumentReference       []Reference         `xml:"cac:ReceiptDocumentReference,omitempty"`
	ContractDocumentReference      []Reference         `xml:"cac:ContractDocumentReference,omitempty"`
	AdditionalDocumentReference    []Reference         `xml:"cac:AdditionalDocumentReference,omitempty"`
	StatementDocumentReference     []Reference         `xml:"cac:StatementDocumentReference,omitempty"`
	OriginatorDocumentReference    []Reference         `xml:"cac:OriginatorDocumentReference,omitempty"`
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
	TaxExchangeRate                *ExchangeRate       `xml:"cac:TaxExchangeRate,omitempty"`
	PricingExchangeRate            *ExchangeRate       `xml:"cac:PricingExchangeRate,omitempty"`
	PaymentExchangeRate            *ExchangeRate       `xml:"cac:PaymentExchangeRate,omitempty"`
	PaymentAlternativeExchangeRate *ExchangeRate       `xml:"cac:PaymentAlternativeExchangeRate,omitempty"`
	AllowanceCharge                []AllowanceCharge   `xml:"cac:AllowanceCharge,omitempty"`
	TaxTotal                       []TaxTotal          `xml:"cac:TaxTotal,omitempty"`
	WithholdingTaxTotal            []TaxTotal          `xml:"cac:WithholdingTaxTotal,omitempty"`
	LegalMonetaryTotal             MonetaryTotal       `xml:"cac:LegalMonetaryTotal"`
	InvoiceLines                   []InvoiceLine       `xml:"cac:InvoiceLine,omitempty"`
	CreditNoteLines                []InvoiceLine       `xml:"cac:CreditNoteLine,omitempty"`
}

// newCreditNote copies every field of the invoice into a credit note.
func newCreditNote(ui *Invoice) *creditNote {
	return &creditNote{
		XMLName:                        ui.XMLName,
		CACNamespace:                   ui.CACNamespace,
		CBCNamespace:                   ui.CBCNamespace,
		QDTNamespace:                   ui.QDTNamespace,
		UDTNamespace:                   ui.UDTNamespace,
		CCTSNamespace:                  ui.CCTSNamespace,
		UBLNamespace:                   ui.UBLNamespace,
		XSINamespace:                   ui.XSINamespace,
		EXTNamespace:                   ui.EXTNamespace,
		SchemaLocation:                 ui.SchemaLocation,
		Extensions:                     ui.Extensions,
		UBLVersionID:                   ui.UBLVersionID,
		CustomizationID:                ui.CustomizationID,
		ProfileID:                      ui.ProfileID,
		ProfileExecutionID:             ui.ProfileExecutionID,
		ID:                             ui.ID,
		CopyIndicator:                  ui.CopyIndicator,
		UUID:                           ui.UUID,
		IssueDate:                      ui.IssueDate,
		IssueTime:                      ui.IssueTime,
		DueDate:                        ui.DueDate,
		TaxPointDate:                   ui.TaxPointDate,
		InvoiceTypeCode:                ui.InvoiceTypeCode,
		CreditNoteTypeCode:             ui.CreditNoteTypeCode,
		Note:                           ui.Note,
		DocumentCurrencyCode:           ui.DocumentCurrencyCode,
		TaxCurrencyCode:                ui.TaxCurrencyCode,
		PricingCurrencyCode:            ui.PricingCurrencyCode,
		PaymentCurrencyCode:            ui.PaymentCurrencyCode,
		PaymentAlternativeCurrencyCode: ui.PaymentAlternativeCurrencyCode,
		AccountingCost:                 ui.AccountingCost,
		LineCountNumeric:               ui.LineCountNumeric,
		BuyerReference:                 ui.BuyerReference,
		InvoicePeriod:                  ui.InvoicePeriod,
		DiscrepancyResponse:            ui.DiscrepancyResponse,
		OrderReference:                 ui.OrderReference,
		BillingReference:               ui.BillingReference,
		DespatchDocumentReference:      ui.DespatchDocumentReference,
		ReceiptDocumentReference:       ui.ReceiptDocumentReference,
		ContractDocumentReference:      ui.ContractDocumentReference,
		AdditionalDocumentReference:    ui.AdditionalDocumentReference,
		StatementDocumentReference:     ui.StatementDocumentReference,
		OriginatorDocumentReference:    ui.OriginatorDocumentReference,
		ProjectReference:               ui.ProjectReference,
		Signature:                      ui.Signature,
		AccountingSupplierParty:        ui.AccountingSupplierParty,
		AccountingCustomerParty:        ui.AccountingCustomerParty,
		PayeeParty:                     ui.PayeeParty,
		BuyerCustomerParty:             ui.BuyerCustomerParty,
		SellerSupplierParty:            ui.SellerSupplierParty,
		TaxRepresentativeParty:         ui.TaxRepresentativeParty,
		Delivery:                       ui.Delivery,
		DeliveryTerms:                  ui.DeliveryTerms,
		PaymentMeans:                   ui.PaymentMeans,
		PaymentTerms:                   ui.PaymentTerms,
		PrepaidPayment:                 ui.PrepaidPayment,
		TaxExchangeRate:                ui.TaxExchangeRate,
		PricingExchangeRate:            ui.PricingExchangeRate,
		PaymentExchangeRate:            ui.PaymentExchangeRate,
		PaymentAlternativeExchangeRate: ui.PaymentAlternativeExchangeRate,
		AllowanceCharge:                ui.AllowanceCharge,
		TaxTotal:                       ui.TaxTotal,
		WithholdingTaxTotal:            ui.WithholdingTaxTotal,
		LegalMonetaryTotal:             ui.LegalMonetaryTotal,
		InvoiceLines:                   ui.InvoiceLines,
		CreditNoteLines:                ui.CreditNoteLines,
	}
}
