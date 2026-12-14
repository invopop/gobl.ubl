package sk

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/invopop/gobl.ubl/tdd"
)

// Invopop's provider ID, as the reports carry it.
const testProviderSPID = "0242:000770"

// slovakia returns the Slovak profile as the registry gives it.
func slovakia(t *testing.T) *tdd.Profile {
	t.Helper()
	p, err := tdd.ProfileFor(Key)
	require.NoError(t, err)
	return p
}

// request is a live report request of Invopop as the role.
func request(role tdd.Role) *tdd.Request {
	return &tdd.Request{Role: role, ProviderSPID: testProviderSPID}
}

// bisWith returns the BIS XML of a sample, changed by edit first.
func bisWith(t *testing.T, name string, edit func(inv *ubl.Invoice)) []byte {
	t.Helper()
	inv := bisDocument(t, name)
	edit(inv)
	data, err := ubl.Encode(inv)
	require.NoError(t, err)
	return data
}

func TestProfileIsRegistered(t *testing.T) {
	p := slovakia(t)

	assert.Equal(t, cbc.Key("sk"), p.Key)
	assert.Equal(t, l10n.SK, p.Country)
	assert.NotEmpty(t, p.Name)
	assert.True(t, p.RequestMLS, "Slovakia asks for an MLS on every report")
	assert.Equal(t, "org.peppol.taxdata:sk:1.1.0", p.VESID)
	assert.Equal(t, "urn:peppol:schema:sk-taxdata:1.0::TaxData##urn:peppol:taxdata:sk-1::1.0", p.DocumentType)
	assert.Equal(t, "urn:peppol:taxreporting", p.ProcessID)
	assert.Equal(t, "0242:001180", p.Receiver(true))
	assert.Equal(t, "0242:001180", p.Receiver(false))
	assert.Contains(t, tdd.AllProfiles(), p)
}

func TestReportWhatWeSend(t *testing.T) {
	p := slovakia(t)
	selfBilled := func(inv *ubl.Invoice) {
		inv.CustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:selfbilling:3.0"
	}

	tests := []struct {
		name   string
		sample []byte
		sender string
	}{
		{"the seller reports an invoice it sends", bisXML(t, "invoice"), "0245:2020273893"},
		{"the seller reports a credit note it sends", bisXML(t, "credit-note"), "0245:2020273893"},
		{"the buyer reports a self-billed invoice it sends", bisWith(t, "invoice", selfBilled), "0245:2099999902"},
		{"the buyer reports a self-billed credit note it sends", bisWith(t, "credit-note", selfBilled), "0245:2099999902"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := request(tdd.RoleSender)
			req.Sandbox = true

			report, err := p.BuildTaxDataDocument(tc.sample, req)
			require.NoError(t, err)

			// The report goes from the sending party to the tax authority, under a fresh version 4 UUID
			assert.Equal(t, tc.sender, report.Sender)
			assert.Equal(t, "0242:001180", report.Receiver)
			id, err := uuid.Parse(report.UUID)
			require.NoError(t, err)
			assert.Equal(t, uuid.Version(4), id.Version())

			// The XML carries the same values
			assert.True(t, bytes.HasPrefix(report.XML, []byte("<?xml")))
			assert.Contains(t, string(report.XML), "<cbc:UUID>"+report.UUID+"</cbc:UUID>")
			assert.Contains(t, string(report.XML), "<pxs:ReporterRole>C2</pxs:ReporterRole>")
			assert.Contains(t, string(report.XML), "<pxs:TaxDataTypeCode>S</pxs:TaxDataTypeCode>")
			assert.Contains(t, string(report.XML), `<cbc:EndpointID schemeID="0242">001180</cbc:EndpointID>`)
			assert.Contains(t, string(report.XML), "SK-TAX")
		})
	}
}

// Nothing we receive is reported, not even a self-billed invoice.
func TestReportNothingWeReceive(t *testing.T) {
	p := slovakia(t)
	selfBilled := func(inv *ubl.Invoice) {
		inv.CustomizationID = "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:selfbilling:3.0"
	}

	tests := []struct {
		name   string
		sample []byte
	}{
		{"an invoice", bisXML(t, "invoice")},
		{"a credit note", bisXML(t, "credit-note")},
		{"a self-billed invoice", bisWith(t, "invoice", selfBilled)},
		{"a self-billed credit note", bisWith(t, "credit-note", selfBilled)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := p.BuildTaxDataDocument(tc.sample, request(tdd.RoleReceiver))
			assert.ErrorIs(t, err, tdd.ErrNotReportable)
		})
	}
}

func TestReportKeepsTheType(t *testing.T) {
	p := slovakia(t)

	for _, typ := range []tdd.TypeCode{tdd.TypeSubmit, tdd.TypeResubmit, tdd.TypeDisregard} {
		req := request(tdd.RoleSender)
		req.Type = typ

		report, err := p.BuildTaxDataDocument(bisXML(t, "invoice"), req)

		require.NoError(t, err, typ)
		assert.Contains(t, string(report.XML), "<pxs:TaxDataTypeCode>"+string(typ)+"</pxs:TaxDataTypeCode>", typ)
	}
}

// Slovakia takes reports of domestic invoices only, from a reporting party with a VAT ID.
func TestReportSkipsWhatIsNotReported(t *testing.T) {
	p := slovakia(t)

	tests := map[string]func(inv *ubl.Invoice){
		"a foreign buyer": func(inv *ubl.Invoice) {
			inv.AccountingCustomerParty.Party.PostalAddress.Country.IdentificationCode = "DE"
		},
		"a foreign seller": func(inv *ubl.Invoice) {
			inv.AccountingSupplierParty.Party.PostalAddress.Country.IdentificationCode = "CZ"
		},
		"a buyer without an address": func(inv *ubl.Invoice) {
			inv.AccountingCustomerParty.Party.PostalAddress = nil
		},
		"a seller without a VAT ID": func(inv *ubl.Invoice) {
			inv.AccountingSupplierParty.Party.PartyTaxScheme = nil
		},
	}
	for name, edit := range tests {
		t.Run(name, func(t *testing.T) {
			report, err := p.BuildTaxDataDocument(bisWith(t, "invoice", edit), request(tdd.RoleSender))

			assert.ErrorIs(t, err, tdd.ErrNotReportable)
			assert.Nil(t, report)
		})
	}

	t.Run("a foreign party, built without the profile", func(t *testing.T) {
		data := bisWith(t, "invoice", tests["a foreign buyer"])

		_, err := convertToTDD(data, params(tdd.RoleSender))

		assert.ErrorIs(t, err, tdd.ErrNotReportable)
	})

	t.Run("a lower case country is still domestic", func(t *testing.T) {
		data := bisWith(t, "invoice", func(inv *ubl.Invoice) {
			inv.AccountingCustomerParty.Party.PostalAddress.Country.IdentificationCode = " sk "
		})

		_, err := p.BuildTaxDataDocument(data, request(tdd.RoleSender))

		assert.NoError(t, err)
	})
}

func TestReportRefusesInvalidInput(t *testing.T) {
	p := slovakia(t)

	tests := map[string]struct {
		data []byte
		req  *tdd.Request
	}{
		"no request":             {data: bisXML(t, "invoice")},
		"no document":            {req: request(tdd.RoleSender)},
		"not xml":                {data: []byte("not xml"), req: request(tdd.RoleSender)},
		"an unknown role":        {data: bisXML(t, "invoice"), req: request("C4")},
		"an unknown type":        {data: bisXML(t, "invoice"), req: &tdd.Request{Role: tdd.RoleSender, Type: "X", ProviderSPID: testProviderSPID}},
		"no provider ID":         {data: bisXML(t, "invoice"), req: &tdd.Request{Role: tdd.RoleSender}},
		"the certificate's name": {data: bisXML(t, "invoice"), req: &tdd.Request{Role: tdd.RoleSender, ProviderSPID: "0242:POP000770"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			report, err := p.BuildTaxDataDocument(tc.data, tc.req)

			assert.ErrorIs(t, err, tdd.ErrInvalidInput)
			assert.False(t, errors.Is(err, tdd.ErrNotReportable))
			assert.Nil(t, report)
		})
	}
}

// Reports are built at the same time for several invoices, each with its own UUID.
func TestReportConcurrently(t *testing.T) {
	p := slovakia(t)
	data := bisXML(t, "invoice")

	var wg sync.WaitGroup
	ids := make([]string, 20)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report, err := p.BuildTaxDataDocument(data, request(tdd.RoleSender))
			if assert.NoError(t, err) {
				ids[i] = report.UUID
			}
		}()
	}
	wg.Wait()

	seen := map[string]bool{}
	for _, id := range ids {
		assert.False(t, seen[id], "each report has its own UUID")
		seen[id] = true
	}
}
