package ubl_test

import (
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCharges(t *testing.T) {
	t.Run("invoice-complete.json", func(t *testing.T) {
		doc := testInvoiceFrom(t, "invoice-complete.json")

		assert.Len(t, doc.AllowanceCharge, 2)

		assert.True(t, doc.AllowanceCharge[0].ChargeIndicator)
		assert.Equal(t, "11.00", doc.AllowanceCharge[0].Amount.Value)
		assert.Equal(t, "Freight", *doc.AllowanceCharge[0].AllowanceChargeReason)

		assert.False(t, doc.AllowanceCharge[1].ChargeIndicator)
		assert.Equal(t, "88", *doc.AllowanceCharge[1].AllowanceChargeReasonCode)
		assert.Equal(t, "10.00", doc.AllowanceCharge[1].Amount.Value)
		assert.Equal(t, "Promotion discount", *doc.AllowanceCharge[1].AllowanceChargeReason)
	})
}

func TestAllowanceChargeOmitsTaxExemptionReason(t *testing.T) {
	t.Run("intra_community_discount", func(t *testing.T) {
		doc := testInvoiceFrom(t, "peppol/invoice-intra-comunity.json")

		require.Len(t, doc.AllowanceCharge, 3)
		for _, ac := range doc.AllowanceCharge {
			for _, tc := range ac.TaxCategory {
				assert.Nil(t, tc.TaxExemptionReasonCode)
				assert.Nil(t, tc.TaxExemptionReason)
			}
		}

		// Discount 0 is the intra-community (category K) discount.
		icDiscount := doc.AllowanceCharge[1]
		assert.False(t, icDiscount.ChargeIndicator)
		require.Len(t, icDiscount.TaxCategory, 1)
		require.NotNil(t, icDiscount.TaxCategory[0].ID)
		assert.Equal(t, "K", icDiscount.TaxCategory[0].ID.Value)
		require.NotNil(t, icDiscount.TaxCategory[0].Percent)
		assert.Equal(t, "0", *icDiscount.TaxCategory[0].Percent)

		// VAT breakdown (BG-23) must still carry the exemption code.
		require.Len(t, doc.TaxTotal, 1)
		require.GreaterOrEqual(t, len(doc.TaxTotal[0].TaxSubtotal), 1)
		stCat := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
		require.NotNil(t, stCat.TaxExemptionReasonCode)
		assert.Equal(t, "VATEX-EU-IC", *stCat.TaxExemptionReasonCode)
	})

	t.Run("reverse_charge_discount_and_charge_roundtrip", func(t *testing.T) {
		env := loadTestEnvelope(t, "peppol/peppol-reverse-charge.json")
		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		rcTaxes := tax.Set{
			{
				Category: tax.CategoryVAT,
				Key:      tax.KeyReverseCharge,
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					untdid.ExtKeyTaxCategory: "AE",
					cef.ExtKeyVATEX:          "VATEX-EU-AE",
				}),
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Handling fee",
				Amount: num.MakeAmount(1500, 2),
				Taxes:  rcTaxes,
			},
		}
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Volume discount",
				Amount: num.MakeAmount(1000, 2),
				Taxes:  rcTaxes,
			},
		}
		require.NoError(t, env.Calculate())
		require.NoError(t, env.Validate())

		doc, err := ubl.ExportInvoice(env, ubl.WithFormat(ubl.FormatEN16931))
		require.NoError(t, err)
		require.Len(t, doc.AllowanceCharge, 2)

		for _, ac := range doc.AllowanceCharge {
			require.Len(t, ac.TaxCategory, 1)
			tc := ac.TaxCategory[0]
			require.NotNil(t, tc.ID)
			assert.Equal(t, "AE", tc.ID.Value)
			require.NotNil(t, tc.Percent)
			assert.Equal(t, "0", *tc.Percent)
			require.NotNil(t, tc.TaxScheme)
			assert.Equal(t, "VAT", tc.TaxScheme.ID.Value)
			assert.Nil(t, tc.TaxExemptionReasonCode)
			assert.Nil(t, tc.TaxExemptionReason)
		}

		// BG-23 TaxSubtotal must preserve both BT-120 (reason) and BT-121 (code).
		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		stCat := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
		require.NotNil(t, stCat.TaxExemptionReasonCode)
		assert.Equal(t, "VATEX-EU-AE", *stCat.TaxExemptionReasonCode)
		require.NotNil(t, stCat.TaxExemptionReason)
		assert.Equal(t, "Reverse Charge / Umkehr der Steuerschuld.", *stCat.TaxExemptionReason)

		// Verify serialized XML omits exemption elements on AllowanceCharge.
		data, err := ubl.EncodeCompact(doc)
		require.NoError(t, err)
		xmlStr := string(data)
		assert.Contains(t, xmlStr, "<cac:TaxCategory><cbc:ID>AE</cbc:ID><cbc:Percent>0</cbc:Percent><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:TaxCategory></cac:AllowanceCharge>")

		// Round-trip: Decode -> Import must still reconstruct cef-vatex from TaxSubtotal.
		parsed, err := ubl.Decode(data)
		require.NoError(t, err)
		parsedInv, ok := parsed.(*ubl.Invoice)
		require.True(t, ok)

		importedEnv, err := ubl.Import(parsedInv, ubl.WithFormat(ubl.FormatEN16931))
		require.NoError(t, err)
		imported, ok := importedEnv.Extract().(*bill.Invoice)
		require.True(t, ok)

		require.Len(t, imported.Charges, 1)
		require.Len(t, imported.Charges[0].Taxes, 1)
		assert.Equal(t, cbc.Code("VATEX-EU-AE"), imported.Charges[0].Taxes[0].Ext.Get(cef.ExtKeyVATEX))

		require.Len(t, imported.Discounts, 1)
		require.Len(t, imported.Discounts[0].Taxes, 1)
		assert.Equal(t, cbc.Code("VATEX-EU-AE"), imported.Discounts[0].Taxes[0].Ext.Get(cef.ExtKeyVATEX))

		require.NotNil(t, imported.Tax)
		require.Len(t, imported.Tax.Notes, 1)
		assert.Equal(t, "Reverse Charge / Umkehr der Steuerschuld.", imported.Tax.Notes[0].Text)
	})
}
