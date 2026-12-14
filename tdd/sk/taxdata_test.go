package sk

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl.ubl/tdd"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/phorm"
)

var (
	update   = flag.Bool("update", false, "rewrite the expected TDDs in testdata/out")
	validate = flag.Bool("validate", false, "validate the TDDs with phorm (PHORM_URL, PHORM_TOKEN)")
)

// Values that the Testbed or FS SR give, fixed here so the output is stable.
var bratislava = mustLocation("Europe/Bratislava")

func params(role tdd.Role) Params {
	return Params{
		Role:         role,
		Authority:    Authority{ID: "SK-TAX", Name: "Finančná správa Slovenskej republiky"},
		ReceiverSPID: "0242:001180",
		ProviderSPID: "0242:000770",
		ReportUUID:   "5b6d2a3e-8f41-4c0a-9e7d-1f2a3b4c5d6e",
		IssuedAt:     time.Date(2026, 11, 16, 15, 50, 0, 0, bratislava),
	}
}

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// envelope reads a GOBL invoice from testdata and calculates it.
func envelope(t *testing.T, name string) *gobl.Envelope {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	inv := new(bill.Invoice)
	if err := json.Unmarshal(data, inv); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	env, err := gobl.Envelop(inv)
	if err != nil {
		t.Fatalf("envelop %s: %v", name, err)
	}
	if err := env.Validate(); err != nil {
		t.Fatalf("%s is not a valid GOBL invoice: %v", name, err)
	}
	return env
}

// bisCustomizationID and bisProfileID identify a Peppol BIS Billing 3.0 invoice.
const (
	bisCustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0"
	bisProfileID       = "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0"
)

// bisDocument exports a GOBL invoice as the Peppol BIS document that is sent.
func bisDocument(t *testing.T, name string) *ubl.Invoice {
	t.Helper()

	doc, err := ubl.Export(envelope(t, name), ubl.WithFormat(ubl.FormatEN16931))
	if err != nil {
		t.Fatalf("export %s: %v", name, err)
	}

	// Mark it as Peppol BIS Billing 3.0, whose format lives in gobl.peppol
	inv := doc.(*ubl.Invoice)
	inv.CustomizationID = bisCustomizationID
	inv.ProfileID = &ubl.IDType{Value: bisProfileID}
	return inv
}

// bisXML is the Peppol BIS document of a fixture, as it travels on the network.
func bisXML(t *testing.T, name string) []byte {
	t.Helper()

	data, err := ubl.Encode(bisDocument(t, name))
	if err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
	return data
}

// invoiceTaxData builds the TDD of the invoice fixture for checks on its fields.
func invoiceTaxData(t *testing.T, p Params) *taxData {
	t.Helper()

	if err := p.normalize(); err != nil {
		t.Fatalf("params: %v", err)
	}
	td, err := fillTaxDataDocument(bisDocument(t, "invoice"), p)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return td
}

// encodeTDD encodes a TDD, failing the test on error.
func encodeTDD(t *testing.T, td *taxData) []byte {
	t.Helper()

	out, err := encode(td)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return out
}

// The expected TDDs, checked by hand and against the official artefacts with -validate.
func TestConvertToTDDMatchesTheExpectedDocuments(t *testing.T) {
	cases := []struct {
		fixture string
		role    tdd.Role
	}{
		{"invoice", tdd.RoleSender},
		{"credit-note", tdd.RoleSender},
		{"invoice-extended", tdd.RoleSender},
	}
	for _, c := range cases {
		name := c.fixture + "-" + string(c.role)
		t.Run(name, func(t *testing.T) {
			got, err := convertToTDD(bisXML(t, c.fixture), params(c.role))
			if err != nil {
				t.Fatalf("convert: %v", err)
			}

			file := filepath.Join("testdata", "out", name+".xml")
			if *update {
				if err := os.WriteFile(file, got, 0o644); err != nil { //nolint:gosec
					t.Fatalf("write %s: %v", file, err)
				}
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read %s (run with -update to create it): %v", file, err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from the expected TDD (run with -update after checking the change)\n%s", file, got)
			}
		})
	}
}

// The official XSD and Schematrons accept every expected TDD, warnings included.
func TestExpectedDocumentsPassTheOfficialValidation(t *testing.T) {
	if !*validate {
		t.Skip("official validation not requested (use -validate)")
	}
	url := os.Getenv("PHORM_URL")
	if url == "" {
		url = "http://localhost:8080"
	}
	client := phorm.New(url, os.Getenv("PHORM_TOKEN"))

	files, err := filepath.Glob(filepath.Join("testdata", "out", "*.xml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no expected TDDs found: %v", err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			res, err := client.ValidateXml(t.Context(), &phorm.ValidateXmlRequest{Vesid: PhormVESID, XmlContent: data})
			if err != nil {
				t.Fatalf("phorm: %v", err)
			}
			if !res.Success {
				t.Errorf("rejected:\n%s", res.Report())
			}
			for _, layer := range res.Results {
				for _, w := range layer.Warnings {
					t.Errorf("warning: %v", w)
				}
			}
		})
	}
}

// The issue time always carries its time zone, the date never does.
func TestIssueTimeCarriesTheZone(t *testing.T) {
	cases := []struct {
		name     string
		at       time.Time
		wantDate string
		wantTime string
	}{
		{"winter in Bratislava", time.Date(2026, 11, 16, 15, 50, 0, 0, bratislava), "2026-11-16", "15:50:00+01:00"},
		{"summer in Bratislava", time.Date(2026, 7, 1, 9, 0, 5, 0, bratislava), "2026-07-01", "09:00:05+02:00"},
		{"UTC", time.Date(2026, 11, 16, 23, 30, 0, 0, time.UTC), "2026-11-16", "23:30:00Z"},
		{"the day after the DST change", time.Date(2026, 10, 25, 3, 0, 0, 0, bratislava), "2026-10-25", "03:00:00+01:00"},
	}
	re := regexp.MustCompile(`^(?:([01]\d|2[0-3]):[0-5]\d:[0-5]\d)(\.\d+)?(?:Z|[+-]\d{2}:\d{2})$`)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := params(tdd.RoleSender)
			p.IssuedAt = c.at
			td := invoiceTaxData(t, p)
			if td.IssueDate != c.wantDate || td.IssueTime != c.wantTime {
				t.Errorf("issued %s %s, want %s %s", td.IssueDate, td.IssueTime, c.wantDate, c.wantTime)
			}
			if !re.MatchString(td.IssueTime) {
				t.Errorf("issue time %q fails ibr-tdd-05", td.IssueTime)
			}
		})
	}
}

func TestConvertToTDDAppliesTheDefaults(t *testing.T) {
	p := params(tdd.RoleSender)
	p.Type = ""
	p.Scope = ""
	p.ReportUUID = ""
	p.IssuedAt = time.Time{}

	before := time.Now().UTC().Add(-time.Second)
	td := invoiceTaxData(t, p)
	if td.TaxDataTypeCode != "S" || td.DocumentScope != "D" {
		t.Errorf("type %s scope %s, want S and D", td.TaxDataTypeCode, td.DocumentScope)
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(td.UUID) {
		t.Errorf("TDD UUID %q is not a lowercase UUIDv4", td.UUID)
	}
	issued, err := time.Parse(time.DateOnly+"T15:04:05Z07:00", td.IssueDate+"T"+td.IssueTime)
	if err != nil || issued.Before(before) || !strings.HasSuffix(td.IssueTime, "Z") {
		t.Errorf("issued %s %s, want now in UTC", td.IssueDate, td.IssueTime)
	}

	// Two reports of one invoice share the invoice UUID, never the TDD UUID
	again := invoiceTaxData(t, p)
	if again.UUID == td.UUID {
		t.Error("each TDD needs its own UUID")
	}
	first := td.ReportedTransaction.ReportedDocument.UUID
	if second := again.ReportedTransaction.ReportedDocument.UUID; first != second {
		t.Errorf("invoice UUID changed between reports: %s, %s", first, second)
	}
}

func TestConvertToTDDKeepsResubmitAndDisregard(t *testing.T) {
	for _, code := range []tdd.TypeCode{tdd.TypeResubmit, tdd.TypeDisregard} {
		p := params(tdd.RoleSender)
		p.Type = code
		td := invoiceTaxData(t, p)
		if td.TaxDataTypeCode != string(code) {
			t.Errorf("type = %s, want %s", td.TaxDataTypeCode, code)
		}
	}
}

func TestConvertToTDDRejectsInvalidParams(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Params)
	}{
		{"no role", func(p *Params) { p.Role = "" }},
		{"unknown role", func(p *Params) { p.Role = "C4" }},
		{"unknown type", func(p *Params) { p.Type = "X" }},
		{"lowercase type", func(p *Params) { p.Type = "s" }},
		{"intra-community scope", func(p *Params) { p.Scope = "IC" }},
		{"no tax authority", func(p *Params) { p.Authority.ID = "" }},
		{"receiver without scheme", func(p *Params) { p.ReceiverSPID = "001180" }},
		{"receiver under another scheme", func(p *Params) { p.ReceiverSPID = "0245:001180" }},
		{"receiver without value", func(p *Params) { p.ReceiverSPID = "0242:" }},
		{"no representative", func(p *Params) { p.ProviderSPID = "" }},
		{"representative under another scheme", func(p *Params) { p.ProviderSPID = "9950:000770" }},
		{"representative given as the certificate's Seat ID", func(p *Params) { p.ProviderSPID = "0242:POP000770" }},
		{"receiver with a short Main ID", func(p *Params) { p.ReceiverSPID = "0242:1180" }},
		{"malformed TDD UUID", func(p *Params) { p.ReportUUID = "not-a-uuid" }},
		{"version 1 TDD UUID", func(p *Params) { p.ReportUUID = "123e4567-e89b-12d3-a456-426614174000" }},
		{"version 5 TDD UUID", func(p *Params) { p.ReportUUID = "1780de4f-a87c-50cc-9d8a-f982abe36912" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := params(tdd.RoleSender)
			c.change(&p)
			if _, err := convertToTDD(bisXML(t, "invoice"), p); !errors.Is(err, tdd.ErrInvalidInput) {
				t.Errorf("got %v, want %v", err, tdd.ErrInvalidInput)
			}
		})
	}
}

// Documents a TDD cannot report under TDD-SK 1.1.0, and documents that are not invoices.
func TestBuildTaxDataRejectsUnreportableDocuments(t *testing.T) {
	cases := []struct {
		name   string
		change func(*ubl.Invoice)
		want   error
	}{
		{"seller without VAT ID (SRA §5.4)", func(inv *ubl.Invoice) { inv.AccountingSupplierParty.Party.PartyTaxScheme = nil }, tdd.ErrNotReportable},
		{"seller VAT ID empty", func(inv *ubl.Invoice) { inv.AccountingSupplierParty.Party.PartyTaxScheme[0].CompanyID.Value = "" }, tdd.ErrNotReportable},
		{"no seller", func(inv *ubl.Invoice) { inv.AccountingSupplierParty.Party = nil }, tdd.ErrNotReportable},
		{"seller without electronic address", func(inv *ubl.Invoice) { inv.AccountingSupplierParty.Party.EndpointID = nil }, tdd.ErrInvalidInput},
		{"no invoice number", func(inv *ubl.Invoice) { inv.ID = "" }, tdd.ErrNotReportable},
		{"no type code", func(inv *ubl.Invoice) { inv.InvoiceTypeCode = nil }, tdd.ErrNotReportable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := bisDocument(t, "invoice")
			c.change(inv)
			if _, err := fillTaxDataDocument(inv, params(tdd.RoleSender)); !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}

	t.Run("buyer without electronic address, sending a self-billed invoice", func(t *testing.T) {
		inv := bisDocument(t, "invoice")
		inv.CustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:selfbilling:3.0"
		inv.AccountingCustomerParty.Party.EndpointID = nil
		if _, err := fillTaxDataDocument(inv, params(tdd.RoleSender)); !errors.Is(err, tdd.ErrInvalidInput) {
			t.Errorf("got %v, want %v", err, tdd.ErrInvalidInput)
		}
	})

	t.Run("buyer without electronic address", func(t *testing.T) {
		inv := bisDocument(t, "invoice")
		inv.AccountingCustomerParty.Party.EndpointID = nil
		// The seller does not need the buyer's address
		if _, err := fillTaxDataDocument(inv, params(tdd.RoleSender)); err != nil {
			t.Errorf("C2 report failed: %v", err)
		}
	})
}

func TestConvertToTDDRejectsOtherDocuments(t *testing.T) {
	cases := map[string]string{
		"not XML":              "{}",
		"empty":                "",
		"unknown root":         `<Order xmlns="urn:oasis:names:specification:ubl:schema:xsd:Order-2"/>`,
		"application response": `<ApplicationResponse xmlns="urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2"/>`,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := convertToTDD([]byte(data), params(tdd.RoleSender)); !errors.Is(err, tdd.ErrInvalidInput) {
				t.Errorf("got %v, want %v", err, tdd.ErrInvalidInput)
			}
		})
	}
}

// Only the seller needs a VAT ID, also when the buyer sends a self-billed document.
func TestBuildTaxDataNeedsAVATIDOnTheSellerOnly(t *testing.T) {
	noSellerVAT := func(inv *ubl.Invoice) { inv.AccountingSupplierParty.Party.PartyTaxScheme = nil }
	noBuyerVAT := func(inv *ubl.Invoice) { inv.AccountingCustomerParty.Party.PartyTaxScheme = nil }
	selfBilled := func(inv *ubl.Invoice) {
		inv.CustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:selfbilling:3.0"
	}
	cases := []struct {
		name    string
		changes []func(*ubl.Invoice)
		want    error
	}{
		{"buyer without VAT ID", []func(*ubl.Invoice){noBuyerVAT}, nil},
		{"seller without VAT ID", []func(*ubl.Invoice){noSellerVAT}, tdd.ErrNotReportable},
		{"self-billed, buyer without VAT ID", []func(*ubl.Invoice){selfBilled, noBuyerVAT}, nil},
		{"self-billed, seller without VAT ID", []func(*ubl.Invoice){selfBilled, noSellerVAT}, tdd.ErrNotReportable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := bisDocument(t, "invoice")
			for _, change := range c.changes {
				change(inv)
			}
			_, err := fillTaxDataDocument(inv, params(tdd.RoleSender))
			if c.want == nil && err != nil {
				t.Errorf("got %v, want a TDD", err)
			}
			if c.want != nil && !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
		})
	}
}

// A buyer that is not on Peppol is still reported, the report only needs the sender's address.
func TestBuildTaxDataReportsABuyerNotOnPeppol(t *testing.T) {
	inv := bisDocument(t, "invoice")
	inv.AccountingCustomerParty.Party.EndpointID = nil

	td, err := fillTaxDataDocument(inv, params(tdd.RoleSender))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if got := td.ReportingParty.EndpointID.Value; got != "2020273893" {
		t.Errorf("reporting party = %s, want the seller 2020273893", got)
	}
}

func TestConvertToTDDWritesTheUUIDInItsCanonicalForm(t *testing.T) {
	p := params(tdd.RoleSender)
	p.ReportUUID = "urn:uuid:5B6D2A3E-8F41-4C0A-9E7D-1F2A3B4C5D6E"

	td := invoiceTaxData(t, p)
	if td.UUID != "5b6d2a3e-8f41-4c0a-9e7d-1f2a3b4c5d6e" {
		t.Errorf("TDD UUID %q, want the canonical lowercase form", td.UUID)
	}
}

// Only the sender reports: the seller for an invoice, the buyer for a self-billed one.
func TestOnlyTheSenderReports(t *testing.T) {
	selfBilled := func(inv *ubl.Invoice) {
		inv.CustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:selfbilling:3.0"
	}
	cases := []struct {
		name       string
		role       tdd.Role
		selfBilled bool
		reporter   string // empty when nothing is reported
	}{
		{"the seller sends an invoice", tdd.RoleSender, false, "2020273893"},
		{"the buyer receives an invoice", tdd.RoleReceiver, false, ""},
		{"the buyer sends a self-billed invoice", tdd.RoleSender, true, "2099999902"},
		{"the seller receives a self-billed invoice", tdd.RoleReceiver, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := bisDocument(t, "invoice")
			if c.selfBilled {
				selfBilled(inv)
			}

			td, err := fillTaxDataDocument(inv, params(c.role))

			if c.reporter == "" {
				if !errors.Is(err, tdd.ErrNotReportable) || !strings.Contains(err.Error(), "only the provider sending the invoice reports it") {
					t.Errorf("got %v, want not reportable", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			if got := td.ReportingParty.EndpointID.Value; got != c.reporter {
				t.Errorf("reporting party = %s, want %s", got, c.reporter)
			}
			if td.ReporterRole != string(tdd.RoleSender) {
				t.Errorf("reporter role = %s, want C2", td.ReporterRole)
			}
		})
	}
}
