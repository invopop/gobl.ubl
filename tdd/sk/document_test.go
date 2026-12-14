package sk

import (
	"strings"
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl.ubl/tdd"
)

// What the TDD must leave out, whatever the invoice carries.
func TestCopyDocumentLeavesOutWhatTheSchematronRejects(t *testing.T) {
	data, err := convertToTDD(bisXML(t, "invoice"), params(tdd.RoleSender))
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	out := string(data)

	// The TDD itself has no number, only the copied invoice does
	if strings.Count(out, "<cbc:ID>FV-2026-001</cbc:ID>") != 1 {
		t.Error("the invoice number must appear once, in the reported document")
	}
	header := out[:strings.Index(out, "<pxs:TaxAuthority>")]
	if strings.Contains(header, "<cbc:ID") {
		t.Error("the root must not carry a cbc:ID")
	}

	rejected := []string{
		"Vzorová s.r.o.", // seller name
		"Hlavná",         // seller street
		"Štúrova",        // buyer street
		"fakturacia@",    // seller contact
		"<cbc:EndpointID schemeID=\"0245\">2099999902", // buyer endpoint
		"cbc:DueDate",      // payment terms
		"cac:PaymentTerms", // payment terms
		"cac:Contact",      // contacts
		"cac:LegalMonetaryTotal",
		"cac:InvoiceLine",
	}
	for _, s := range rejected {
		if strings.Contains(out, s) {
			t.Errorf("TDD must not contain %q", s)
		}
	}

	// One note at most, and the buyer's name stays
	if strings.Count(out, "<cbc:Note>") > 1 {
		t.Error("the reported document carries at most one note")
	}
	if !strings.Contains(out, "<cbc:RegistrationName>Zákazník s.r.o.</cbc:RegistrationName>") {
		t.Error("the buyer's registration name must stay")
	}
}

// Elements a BIS invoice may carry that the TDD trims to what the Schematron allows.
func TestCopyDocumentTrimsOptionalElements(t *testing.T) {
	inv := bisDocument(t, "invoice")

	str := func(s string) *string { return &s }
	inv.PaymentMeans[0].PaymentMeansCode.Name = str("Credit transfer")
	inv.PaymentMeans[0].PaymentMeansCode.ListID = str("UNCL4461")
	inv.PaymentMeans = append(inv.PaymentMeans, ubl.PaymentMeans{
		PaymentMeansCode: ubl.IDType{Value: "59"},
		PaymentMandate: &ubl.PaymentMandate{
			ID:                    &ubl.IDType{Value: "MANDATE-1"},
			PayerFinancialAccount: &ubl.FinancialAccount{ID: str("SK6807200002891987426353"), Name: str("Payer")},
		},
	})
	inv.TaxRepresentativeParty = &ubl.Party{
		PartyName:      &ubl.PartyName{Name: "Zástupca s.r.o."},
		PostalAddress:  &ubl.PostalAddress{StreetName: str("Dlhá"), Country: &ubl.Country{IdentificationCode: "SK"}},
		PartyTaxScheme: []ubl.PartyTaxScheme{{CompanyID: &ubl.IDType{Value: "SK2020000005"}, TaxScheme: &ubl.TaxScheme{ID: ubl.IDType{Value: "VAT"}}}},
	}
	inv.InvoiceLines[0].Item.CommodityClassification = &[]ubl.CommodityClassification{
		{ItemClassificationCode: &ubl.IDType{Value: "72000000", ListID: str("STI"), ListVersionID: str("2008")}},
		{},
	}
	inv.InvoiceLines[1].InvoicedQuantity = &ubl.Quantity{UnitCode: "C62", Value: "5"}

	p := params(tdd.RoleSender)
	if err := p.normalize(); err != nil {
		t.Fatalf("params: %v", err)
	}
	td, err := fillTaxDataDocument(inv, p)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	out := string(encodeTDD(t, td))

	want := []string{
		`<cbc:PaymentMeansCode name="Credit transfer">30</cbc:PaymentMeansCode>`, // name only
		`<cbc:ID>MANDATE-1</cbc:ID>`,                                                     // mandate
		`<cbc:ID>SK6807200002891987426353</cbc:ID>`,                                      // payer account ID
		`<cbc:ItemClassificationCode listID="STI">72000000</cbc:ItemClassificationCode>`, // listID only
		`<cbc:CompanyID>SK2020000005</cbc:CompanyID>`,                                    // representative VAT ID
	}
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("TDD must contain %q", s)
		}
	}
	for _, s := range []string{"UNCL4461", "listVersionID", "Payer<", "Zástupca", "Dlhá"} {
		if strings.Contains(out, s) {
			t.Errorf("TDD must not contain %q", s)
		}
	}
	if strings.Count(out, "<cac:CommodityClassification>") != 1 {
		t.Error("a classification without a code must be left out")
	}
}

func TestCopyBillingReferences(t *testing.T) {
	t.Run("skips references without an invoice", func(t *testing.T) {
		inv := &ubl.Invoice{BillingReference: []*ubl.BillingReference{nil, {}}}
		if got := copyBillingReferences(inv); len(got) != 0 {
			t.Errorf("got %d references, want none", len(got))
		}
	})
}

func TestCopyParty(t *testing.T) {
	t.Run("nil party gives an empty party", func(t *testing.T) {
		got := copyParty(nil)
		if got == nil || got.PostalAddress != nil || got.PartyTaxScheme != nil {
			t.Errorf("got %+v, want an empty party", got)
		}
	})

	t.Run("nil buyer gives an empty party", func(t *testing.T) {
		got := copyBuyerParty(nil)
		if got == nil || got.PartyLegalEntity != nil {
			t.Errorf("got %+v, want an empty party", got)
		}
	})

	t.Run("buyer without a registration name", func(t *testing.T) {
		got := copyBuyerParty(&ubl.Party{PartyLegalEntity: &ubl.PartyLegalEntity{}})
		if got.PartyLegalEntity != nil {
			t.Errorf("got legal entity %+v, want none", got.PartyLegalEntity)
		}
	})
}

func TestVATScheme(t *testing.T) {
	other := ubl.PartyTaxScheme{CompanyID: &ubl.IDType{Value: "123"}, TaxScheme: &ubl.TaxScheme{ID: ubl.IDType{Value: "FC"}}}
	noScheme := ubl.PartyTaxScheme{CompanyID: &ubl.IDType{Value: "456"}}
	vat := ubl.PartyTaxScheme{CompanyID: &ubl.IDType{Value: "SK2020273893"}, TaxScheme: &ubl.TaxScheme{ID: ubl.IDType{Value: taxSchemeVAT}}}

	t.Run("ignores other tax schemes", func(t *testing.T) {
		if got := vatScheme(&ubl.Party{PartyTaxScheme: []ubl.PartyTaxScheme{other, noScheme}}); got != nil {
			t.Errorf("got %+v, want none", got)
		}
	})

	t.Run("takes the VAT scheme", func(t *testing.T) {
		got := vatScheme(&ubl.Party{PartyTaxScheme: []ubl.PartyTaxScheme{other, vat}})
		if got == nil || got.CompanyID.Value != "SK2020273893" {
			t.Errorf("got %+v, want the VAT scheme", got)
		}
	})
}

func TestCopyClassifications(t *testing.T) {
	t.Run("drops classifications without a code", func(t *testing.T) {
		ccs := []ubl.CommodityClassification{{}}
		if got := copyClassifications(&ubl.Item{CommodityClassification: &ccs}); got != nil {
			t.Errorf("got %+v, want none", got)
		}
	})
}

// The buyer keeps its registered name and its legal registration ID, with its scheme.
func TestCopyBuyerPartyKeepsLegalRegistration(t *testing.T) {
	str := func(s string) *string { return &s }
	buyer := &ubl.Party{PartyLegalEntity: &ubl.PartyLegalEntity{
		RegistrationName: str("Novak Trading s.r.o."),
		CompanyID:        &ubl.IDType{Value: "CZ25123891", SchemeID: str("0242"), SchemeName: str("extra")},
		CompanyLegalForm: str("Limited"),
	}}

	got := copyBuyerParty(buyer).PartyLegalEntity
	if got == nil || got.RegistrationName == nil || *got.RegistrationName != "Novak Trading s.r.o." {
		t.Fatalf("got %+v, want the registered name", got)
	}
	if got.CompanyID == nil || got.CompanyID.Value != "CZ25123891" || got.CompanyID.SchemeID == nil || *got.CompanyID.SchemeID != "0242" {
		t.Fatalf("got company ID %+v, want CZ25123891 under scheme 0242", got.CompanyID)
	}
	if got.CompanyID.SchemeName != nil || got.CompanyLegalForm != nil {
		t.Errorf("got %+v, want only the name and the ID", got)
	}
}

// A line's price keeps only its amount, never its base quantity.
func TestCopyLineKeepsOnlyThePriceAmount(t *testing.T) {
	inv := bisDocument(t, "invoice")
	inv.InvoiceLines[0].Price.BaseQuantity = &ubl.Quantity{Value: "1", UnitCode: "DAY"}

	got := copyLine(inv.InvoiceLines[0])
	if got.Price == nil || got.Price.PriceAmount.Value != inv.InvoiceLines[0].Price.PriceAmount.Value {
		t.Fatalf("got price %+v, want the line's price amount", got.Price)
	}
	if got.Price.BaseQuantity != nil {
		t.Errorf("got base quantity %+v, want none", got.Price.BaseQuantity)
	}
}
