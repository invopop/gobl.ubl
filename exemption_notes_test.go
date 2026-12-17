package ubl_test

import (
	"testing"

	"github.com/invopop/gobl"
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

const (
	vatexMedical   = "VATEX-EU-132-1B"
	vatexEducation = "VATEX-EU-132-1I"
	textMedical    = "Exempt: medical care, Article 132(1)(b)"
	textEducation  = "Exempt: education, Article 132(1)(i)"
)

func exemptCombo(code cbc.Code) *tax.Combo {
	c := &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt}
	if code != cbc.CodeEmpty {
		c.Ext = tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: code})
	}
	return c
}

func exemptNote(code cbc.Code, text string) *tax.Note {
	n := &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: text}
	if code != cbc.CodeEmpty {
		n.Ext = tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: code})
	}
	return n
}

// twoReasonsEnvelope provides an invoice with two exempt supplies, each with
// its own VATEX code and note: a line, a charge or a discount of each.
func twoReasonsEnvelope(t *testing.T) *gobl.Envelope {
	t.Helper()
	inv := loadTestEnvelope(t, "invoice-minimal.json").Extract().(*bill.Invoice)
	line := *inv.Lines[0]
	line.Taxes = tax.Set{exemptCombo(vatexMedical)}
	line2 := line
	line2.Taxes = tax.Set{exemptCombo(vatexEducation)}
	inv.Lines = []*bill.Line{&line, &line2}
	inv.Charges = []*bill.Charge{{Reason: "Delivery", Amount: num.MakeAmount(1000, 2), Taxes: tax.Set{exemptCombo(vatexMedical)}}}
	inv.Discounts = []*bill.Discount{{Reason: "Loyalty", Amount: num.MakeAmount(500, 2), Taxes: tax.Set{exemptCombo(vatexEducation)}}}
	inv.Tax.Notes = []*tax.Note{exemptNote(vatexMedical, textMedical), exemptNote(vatexEducation, textEducation)}
	env, err := gobl.Envelop(inv)
	require.NoError(t, err)
	require.NoError(t, env.Calculate())
	require.NoError(t, env.Validate())
	return env
}

func exemptRows(doc *ubl.Invoice) map[string]string {
	rows := map[string]string{}
	for _, st := range doc.TaxTotal[0].TaxSubtotal {
		if tc := st.TaxCategory; tc.ID != nil && tc.ID.Value == "E" {
			rows[deref(tc.TaxExemptionReasonCode)] = deref(tc.TaxExemptionReason)
		}
	}
	return rows
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func TestExportExemptionNotes(t *testing.T) {
	t.Run("each code gets its own note", func(t *testing.T) {
		doc := mustExportInvoice(t, twoReasonsEnvelope(t))

		assert.Equal(t, map[string]string{vatexMedical: textMedical, vatexEducation: textEducation}, exemptRows(doc))
		require.Len(t, doc.AllowanceCharge, 2)
		for _, ac := range doc.AllowanceCharge {
			tc := ac.TaxCategory[0]
			want := textMedical
			if deref(tc.TaxExemptionReasonCode) == vatexEducation {
				want = textEducation
			}
			assert.Equal(t, want, deref(tc.TaxExemptionReason), "charge indicator %v", ac.ChargeIndicator)
		}
	})

	t.Run("a note without a code covers the other codes", func(t *testing.T) {
		env := twoReasonsEnvelope(t)
		inv := env.Extract().(*bill.Invoice)
		inv.Tax.Notes = []*tax.Note{exemptNote("", "Exempt"), exemptNote(vatexMedical, textMedical)}
		require.NoError(t, env.Calculate())
		doc := mustExportInvoice(t, env)

		assert.Equal(t, map[string]string{vatexMedical: textMedical, vatexEducation: "Exempt"}, exemptRows(doc))
	})
}

// twoReasonsUBL provides the invoice of twoReasonsEnvelope written the way an
// HR eRačun gives it: each line with its own exemption reason, and one
// exempt VAT breakdown entry (BR-E-01) with the first reason.
func twoReasonsUBL(t *testing.T) []byte {
	t.Helper()
	doc := mustExportInvoice(t, twoReasonsEnvelope(t))
	for i, code := range []string{vatexMedical, vatexEducation} {
		ctc := doc.InvoiceLines[i].Item.ClassifiedTaxCategory
		text := map[string]string{vatexMedical: textMedical, vatexEducation: textEducation}[code]
		ctc.TaxExemptionReasonCode, ctc.TaxExemptionReason = &code, &text
	}
	var merged []ubl.TaxSubtotal
	for _, st := range doc.TaxTotal[0].TaxSubtotal {
		if len(merged) > 0 && st.TaxCategory.ID.Value == "E" {
			a, err := num.AmountFromString(merged[0].TaxableAmount.Value)
			require.NoError(t, err)
			b, err := num.AmountFromString(st.TaxableAmount.Value)
			require.NoError(t, err)
			merged[0].TaxableAmount.Value = a.Add(b).String()
			continue
		}
		merged = append(merged, st)
	}
	doc.TaxTotal[0].TaxSubtotal = merged
	require.Equal(t, vatexMedical, deref(merged[0].TaxCategory.TaxExemptionReasonCode))
	data, err := ubl.Encode(doc)
	require.NoError(t, err)
	return data
}

func TestParseExemptionReasons(t *testing.T) {
	doc, err := ubl.Decode(twoReasonsUBL(t))
	require.NoError(t, err)
	env, err := ubl.Import(doc)
	require.NoError(t, err)
	inv := env.Extract().(*bill.Invoice)

	vatex := func(ts tax.Set) cbc.Code { return ts.Get(tax.CategoryVAT).Ext.Get(cef.ExtKeyVATEX) }
	assert.Equal(t, cbc.Code(vatexMedical), vatex(inv.Lines[0].Taxes))
	assert.Equal(t, cbc.Code(vatexEducation), vatex(inv.Lines[1].Taxes))
	assert.Equal(t, cbc.Code(vatexMedical), vatex(inv.Charges[0].Taxes))
	assert.Equal(t, cbc.Code(vatexEducation), vatex(inv.Discounts[0].Taxes))

	notes := map[cbc.Code]string{}
	for _, n := range inv.Tax.Notes {
		assert.Equal(t, cbc.Code("E"), n.Ext.Get(untdid.ExtKeyTaxCategory))
		notes[n.Ext.Get(cef.ExtKeyVATEX)] = n.Text
	}
	assert.Equal(t, map[cbc.Code]string{vatexMedical: textMedical, vatexEducation: textEducation}, notes)
	assert.Len(t, inv.Tax.Notes, 2)
}

// TestParseStandardRateReason checks that a reason on a standard rated line
// gives no note: the export would state it on the standard rate (BR-S-10).
func TestParseStandardRateReason(t *testing.T) {
	doc := mustExportInvoice(t, loadTestEnvelope(t, "invoice-minimal.json"))
	text := "Standard rate"
	doc.InvoiceLines[0].Item.ClassifiedTaxCategory.TaxExemptionReason = &text
	data, err := ubl.Encode(doc)
	require.NoError(t, err)
	in, err := ubl.Decode(data)
	require.NoError(t, err)
	env, err := ubl.Import(in)
	require.NoError(t, err)
	inv := env.Extract().(*bill.Invoice)
	require.Equal(t, cbc.Code("S"), inv.Lines[0].Taxes.Get(tax.CategoryVAT).Ext.Get(untdid.ExtKeyTaxCategory))
	assert.Empty(t, inv.Tax.Notes)
}

func TestFindTaxNote(t *testing.T) {
	note := func(cat, code cbc.Code) *tax.Note {
		codes := cbc.CodeMap{}
		if cat != cbc.CodeEmpty {
			codes[untdid.ExtKeyTaxCategory] = cat
		}
		if code != cbc.CodeEmpty {
			codes[cef.ExtKeyVATEX] = code
		}
		return &tax.Note{Category: tax.CategoryVAT, Text: string(cat + " " + code), Ext: tax.ExtensionsOf(codes)}
	}
	combo := func(code cbc.Code) tax.Extensions {
		return note("E", code).Ext
	}
	tests := []struct {
		name  string
		notes []*tax.Note
		combo tax.Extensions
		want  *tax.Note
	}{
		{"same category and code", []*tax.Note{note("E", vatexEducation), note("E", vatexMedical)}, combo(vatexMedical), note("E", vatexMedical)},
		{"no code covers any code", []*tax.Note{note("E", "")}, combo(vatexMedical), note("E", "")},
		{"the most specific wins", []*tax.Note{note("E", ""), note("E", vatexMedical)}, combo(vatexMedical), note("E", vatexMedical)},
		{"another code", []*tax.Note{note("E", vatexEducation)}, combo(vatexMedical), nil},
		{"a code on the note only", []*tax.Note{note("E", vatexMedical)}, combo(""), nil},
		{"another category", []*tax.Note{note("AE", "")}, combo(vatexMedical), nil},
		{"no category", []*tax.Note{note("", vatexMedical)}, combo(vatexMedical), nil},
		{"nil note", []*tax.Note{nil}, combo(vatexMedical), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ubl.FindTaxNote(tt.notes, tax.CategoryVAT, tt.combo))
		})
	}
	t.Run("another tax", func(t *testing.T) {
		assert.Nil(t, ubl.FindTaxNote([]*tax.Note{note("E", "")}, "IGIC", combo("")))
	})
}
