package ubl_test

import (
	"strings"
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDelivery(t *testing.T) {
	t.Run("invoice-without-buyers-tax-id.json", func(t *testing.T) {
		doc := testInvoiceFrom(t, "invoice-without-buyers-tax-id.json")

		assert.NotNil(t, doc.Delivery)
		assert.Len(t, doc.Delivery, 1)
		assert.Equal(t, "2024-02-10", *doc.Delivery[0].ActualDeliveryDate)
		assert.NotNil(t, doc.Delivery[0].DeliveryLocation)
		assert.NotNil(t, doc.Delivery[0].DeliveryLocation.Address)
		assert.Equal(t, "Deliverystreet 2", *doc.Delivery[0].DeliveryLocation.Address.StreetName)
		assert.Equal(t, "Side door", *doc.Delivery[0].DeliveryLocation.Address.AdditionalStreetName)
		assert.Equal(t, "DeliveryCity", *doc.Delivery[0].DeliveryLocation.Address.CityName)
		assert.Equal(t, "523427", *doc.Delivery[0].DeliveryLocation.Address.PostalZone)
		assert.Equal(t, "RegionD", *doc.Delivery[0].DeliveryLocation.Address.CountrySubentity)
		assert.Equal(t, "NO", doc.Delivery[0].DeliveryLocation.Address.Country.IdentificationCode)

	})

	t.Run("delivery with no receiver", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-without-buyers-tax-id.json")

		inv := env.Extract().(*bill.Invoice)

		inv.Delivery.Receiver = nil

		doc, err := ubl.ExportInvoice(env)
		require.NoError(t, err)

		assert.NotNil(t, doc.Delivery)
		assert.Len(t, doc.Delivery, 1)
		assert.Equal(t, "2024-02-10", *doc.Delivery[0].ActualDeliveryDate)
		assert.Nil(t, doc.Delivery[0].DeliveryLocation)
	})

	t.Run("delivery location identity with iso scheme id propagates to SchemeID", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-without-buyers-tax-id.json")
		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		inv.Delivery.Identities = []*org.Identity{
			{
				Code: "6754238987643",
				Ext:  tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: "0088"}),
			},
		}

		require.NoError(t, env.Calculate())
		doc, err := ubl.ExportInvoice(env)
		require.NoError(t, err)

		require.NotNil(t, doc.Delivery[0].DeliveryLocation)
		id := doc.Delivery[0].DeliveryLocation.ID
		require.NotNil(t, id)
		assert.Equal(t, "6754238987643", id.Value)
		require.NotNil(t, id.SchemeID)
		assert.Equal(t, "0088", *id.SchemeID)
	})

	t.Run("delivery location identity without iso scheme id leaves SchemeID unset", func(t *testing.T) {
		doc := testInvoiceFrom(t, "invoice-without-buyers-tax-id.json")

		id := doc.Delivery[0].DeliveryLocation.ID
		require.NotNil(t, id)
		assert.Nil(t, id.SchemeID)
	})

	t.Run("delivery with no date", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-without-buyers-tax-id.json")

		inv := env.Extract().(*bill.Invoice)

		inv.Delivery.Date = nil

		doc, err := ubl.ExportInvoice(env)
		require.NoError(t, err)

		assert.NotNil(t, doc.Delivery)
		assert.Len(t, doc.Delivery, 1)
		assert.Nil(t, doc.Delivery[0].ActualDeliveryDate)
		assert.NotNil(t, doc.Delivery[0].DeliveryLocation)
		assert.NotNil(t, doc.Delivery[0].DeliveryLocation.Address)
		assert.Equal(t, "Deliverystreet 2", *doc.Delivery[0].DeliveryLocation.Address.StreetName)
		assert.Equal(t, "Side door", *doc.Delivery[0].DeliveryLocation.Address.AdditionalStreetName)
		assert.Equal(t, "DeliveryCity", *doc.Delivery[0].DeliveryLocation.Address.CityName)
		assert.Equal(t, "523427", *doc.Delivery[0].DeliveryLocation.Address.PostalZone)
		assert.Equal(t, "RegionD", *doc.Delivery[0].DeliveryLocation.Address.CountrySubentity)
		assert.Equal(t, "NO", doc.Delivery[0].DeliveryLocation.Address.Country.IdentificationCode)
	})

	t.Run("delivery party omits PartyLegalEntity per UBL-CR-397 and round-trips receiver name", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-without-buyers-tax-id.json")
		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		inv.Delivery.Receiver.Name = "Client Delivery Warehouse GmbH"
		require.NoError(t, env.Calculate())

		doc, err := ubl.ExportInvoice(env)
		require.NoError(t, err)

		require.Len(t, doc.Delivery, 1)
		dp := doc.Delivery[0].DeliveryParty
		require.NotNil(t, dp)
		require.NotNil(t, dp.PartyName)
		assert.Equal(t, "Client Delivery Warehouse GmbH", dp.PartyName.Name)
		assert.Nil(t, dp.PartyLegalEntity, "UBL-CR-397 forbids DeliveryParty/PartyLegalEntity")
		assert.Nil(t, dp.PostalAddress, "UBL-CR-394 forbids DeliveryParty/PostalAddress")

		xmlBytes, err := ubl.Encode(doc)
		require.NoError(t, err)
		xmlStr := string(xmlBytes)
		start := strings.Index(xmlStr, "<cac:DeliveryParty>")
		end := strings.Index(xmlStr, "</cac:DeliveryParty>")
		require.NotEqual(t, -1, start)
		require.Greater(t, end, start)
		deliveryPartyXML := xmlStr[start:end]
		assert.Contains(t, deliveryPartyXML, "<cbc:Name>Client Delivery Warehouse GmbH</cbc:Name>")
		assert.NotContains(t, deliveryPartyXML, "PartyLegalEntity")

		decoded, err := ubl.Decode(xmlBytes)
		require.NoError(t, err)
		parsedEnv, err := ubl.Import(decoded)
		require.NoError(t, err)
		parsedInv, ok := parsedEnv.Extract().(*bill.Invoice)
		require.True(t, ok)
		require.NotNil(t, parsedInv.Delivery)
		require.NotNil(t, parsedInv.Delivery.Receiver)
		assert.Equal(t, "Client Delivery Warehouse GmbH", parsedInv.Delivery.Receiver.Name)
	})

	t.Run("peppol-reverse-charge.json delivery party omits PartyLegalEntity", func(t *testing.T) {
		doc := testInvoiceFrom(t, "peppol/peppol-reverse-charge.json")

		require.Len(t, doc.Delivery, 1)
		dp := doc.Delivery[0].DeliveryParty
		require.NotNil(t, dp)
		require.NotNil(t, dp.PartyName)
		assert.Equal(t, "Example Customer Organization", dp.PartyName.Name)
		assert.Nil(t, dp.PartyLegalEntity, "UBL-CR-397 forbids DeliveryParty/PartyLegalEntity")
	})

}
