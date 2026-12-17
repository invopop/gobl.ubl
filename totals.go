package ubl

import (
	"slices"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	cur "github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
)

// TaxTotal represents a tax total
type TaxTotal struct {
	TaxAmount            Amount        `xml:"cbc:TaxAmount"`
	RoundingAmount       *Amount       `xml:"cbc:RoundingAmount,omitempty"`
	TaxIncludedIndicator *bool         `xml:"cbc:TaxIncludedIndicator"` // not in EN 16931
	TaxSubtotal          []TaxSubtotal `xml:"cac:TaxSubtotal"`
}

// TaxSubtotal represents a tax subtotal
type TaxSubtotal struct {
	TaxableAmount                Amount      `xml:"cbc:TaxableAmount,omitempty"`
	TaxAmount                    Amount      `xml:"cbc:TaxAmount"`
	TransactionCurrencyTaxAmount *Amount     `xml:"cbc:TransactionCurrencyTaxAmount,omitempty"`
	TaxCategory                  TaxCategory `xml:"cac:TaxCategory"`
}

// TaxCategory represents a tax category
type TaxCategory struct {
	ID                     *IDType    `xml:"cbc:ID,omitempty"`
	Name                   *string    `xml:"cbc:Name,omitempty"` // not in EN 16931
	Percent                *string    `xml:"cbc:Percent,omitempty"`
	TaxExemptionReasonCode *string    `xml:"cbc:TaxExemptionReasonCode,omitempty"`
	TaxExemptionReason     *string    `xml:"cbc:TaxExemptionReason,omitempty"`
	TaxScheme              *TaxScheme `xml:"cac:TaxScheme,omitempty"`
}

// MonetaryTotal represents the monetary totals of the invoice
type MonetaryTotal struct {
	LineExtensionAmount   Amount  `xml:"cbc:LineExtensionAmount"`
	TaxExclusiveAmount    Amount  `xml:"cbc:TaxExclusiveAmount"`
	TaxInclusiveAmount    Amount  `xml:"cbc:TaxInclusiveAmount"`
	AllowanceTotalAmount  *Amount `xml:"cbc:AllowanceTotalAmount,omitempty"`
	ChargeTotalAmount     *Amount `xml:"cbc:ChargeTotalAmount,omitempty"`
	PrepaidAmount         *Amount `xml:"cbc:PrepaidAmount,omitempty"`
	PayableRoundingAmount *Amount `xml:"cbc:PayableRoundingAmount,omitempty"`
	PayableAmount         *Amount `xml:"cbc:PayableAmount,omitempty"`
}

// accountingTax provides the total VAT amount in the regime's currency
// (BT-111) and that currency (BT-6), when it is known and differs from the
// document currency. An exchange rate is needed to convert the amount, unless
// there is no VAT to convert: zero is zero in any currency.
func accountingTax(inv *bill.Invoice) (num.Amount, cur.Code, bool) {
	to := inv.RegimeDef().GetCurrency()
	if to == cur.CodeEmpty || to == inv.Currency || inv.Totals == nil {
		return num.AmountZero, to, false
	}
	tax := inv.Totals.Tax
	if rate := cur.MatchExchangeRate(inv.ExchangeRates, inv.Currency, to); rate != nil {
		return rate.Convert(tax), to, true
	}
	if tax.IsZero() {
		return tax, to, true
	}
	return num.AmountZero, to, false
}

func (ui *Invoice) addTotals(inv *bill.Invoice) {
	if inv == nil || inv.Totals == nil {
		return
	}
	t := inv.Totals

	currency := inv.Currency.String()

	// BT-106 to BT-115: the document totals, each capped at the currency's
	// precision by BR-DEC-09 through BR-DEC-18.
	ui.LegalMonetaryTotal = MonetaryTotal{
		LineExtensionAmount: newAmount(t.Sum, currency),
		TaxExclusiveAmount:  newAmount(t.Total, currency),
		TaxInclusiveAmount:  newAmount(t.TotalWithTax, currency),
		PayableAmount:       newAmountPtr(t.Payable, currency),
	}

	if t.Discount != nil {
		ui.LegalMonetaryTotal.AllowanceTotalAmount = newAmountPtr(*t.Discount, currency)
	}
	if t.Charge != nil {
		ui.LegalMonetaryTotal.ChargeTotalAmount = newAmountPtr(*t.Charge, currency)
	}
	if t.Rounding != nil {
		ui.LegalMonetaryTotal.PayableRoundingAmount = newAmountPtr(*t.Rounding, currency)
	}
	if t.Advances != nil {
		ui.LegalMonetaryTotal.PrepaidAmount = newAmountPtr(*t.Advances, currency)
	}
	if t.Due != nil {
		ui.LegalMonetaryTotal.PayableAmount = newAmountPtr(*t.Due, currency)
	}

	// BT-110: the total VAT amount, capped by BR-DEC-13.
	ui.TaxTotal = []TaxTotal{
		{
			TaxAmount: newAmount(t.Tax, currency),
		},
	}

	// BT-111: the total VAT amount in the accounting currency.
	if accTax, accCurrency, ok := accountingTax(inv); ok {
		ui.TaxTotal = append(ui.TaxTotal, TaxTotal{
			TaxAmount: newAmount(accTax, accCurrency.String()),
		})
	}

	if t.Taxes != nil && len(t.Taxes.Categories) > 0 {
		for _, cat := range t.Taxes.Categories {
			for _, r := range cat.Rates {
				// BT-116/BT-117: the taxable base and tax amount per
				// category, capped by BR-DEC-19 and BR-DEC-20.
				subtotal := TaxSubtotal{
					TaxAmount: newAmount(r.Amount, currency),
				}
				if r.Base != (num.Amount{}) {
					subtotal.TaxableAmount = newAmount(r.Base, currency)
				}
				taxCat := TaxCategory{}

				if k := r.Ext.Get(untdid.ExtKeyTaxCategory).String(); k != "" {
					taxCat.ID = &IDType{Value: k}
				}
				if v := r.Ext.Get(cef.ExtKeyVATEX).String(); v != "" {
					taxCat.TaxExemptionReasonCode = &v
				}

				if inv.Tax != nil {
					if note := FindTaxNote(inv.Tax.Notes, cat.Code, r.Ext); note != nil {
						taxCat.TaxExemptionReason = &note.Text
					}
				}

				// Set percent: required unless category is "O" (outside scope)
				if r.Percent != nil {
					p := r.Percent.StringWithoutSymbol()
					taxCat.Percent = &p
				} else if taxCat.ID == nil || taxCat.ID.Value != "O" {
					// Default to 0% when not outside scope
					p := "0"
					taxCat.Percent = &p
				}

				if cat.Code != cbc.CodeEmpty {
					taxCat.TaxScheme = &TaxScheme{ID: IDType{Value: cat.Code.String()}}
				}
				subtotal.TaxCategory = taxCat
				ui.TaxTotal[0].TaxSubtotal = append(ui.TaxTotal[0].TaxSubtotal, subtotal)
			}
		}
	}
}

// taxCategoryInfo holds tax category information from TaxTotal
type taxCategoryInfo struct {
	exemptionReasonCode string
}

// buildTaxCategoryMap builds a map of tax category information from TaxTotal.
func (ui *Invoice) buildTaxCategoryMap() map[string]*taxCategoryInfo {
	categoryMap := make(map[string]*taxCategoryInfo)

	for _, taxTotal := range ui.TaxTotal {
		for _, subtotal := range taxTotal.TaxSubtotal {
			if subtotal.TaxCategory.ID != nil && subtotal.TaxCategory.TaxScheme != nil {
				schemeID := subtotal.TaxCategory.TaxScheme.ID.Value
				categoryID := subtotal.TaxCategory.ID.Value
				key := buildTaxCategoryKey(schemeID, categoryID, subtotal.TaxCategory.Percent)
				info := &taxCategoryInfo{}
				if subtotal.TaxCategory.TaxExemptionReasonCode != nil {
					info.exemptionReasonCode = *subtotal.TaxCategory.TaxExemptionReasonCode
				}
				categoryMap[key] = info
			}
		}
	}

	return categoryMap
}

// exemptionCode provides the exemption reason code of a line, charge or
// allowance: its own, or else that of its VAT breakdown entry.
func exemptionCode(own *string, info *taxCategoryInfo) cbc.Code {
	if own != nil && *own != "" {
		return cbc.Code(*own)
	}
	if info != nil {
		return cbc.Code(info.exemptionReasonCode)
	}
	return cbc.CodeEmpty
}

// exemptTaxCategories are the UNTDID tax categories that state an exemption
// reason; the others must not (BR-S-10, BR-Z-10).
var exemptTaxCategories = []string{"E", "AE", "K", "G", "O"}

// goblAddTaxNotes reads each exemption reason text into a tax note with the tax
// category and code it came with: the VAT breakdown's first, then the lines',
// then the allowances' and charges'.
func (ui *Invoice) goblAddTaxNotes(inv *bill.Invoice) {
	for _, tt := range ui.TaxTotal {
		for i := range tt.TaxSubtotal {
			goblAddTaxNote(inv, &tt.TaxSubtotal[i].TaxCategory, nil)
		}
	}
	codes := ui.buildTaxCategoryMap()
	for _, l := range append(ui.InvoiceLines, ui.CreditNoteLines...) {
		if l.Item != nil && l.Item.ClassifiedTaxCategory != nil {
			tc := TaxCategory(*l.Item.ClassifiedTaxCategory)
			goblAddTaxNote(inv, &tc, codes)
		}
	}
	for _, ac := range ui.AllowanceCharge {
		for _, tc := range ac.TaxCategory {
			if tc != nil {
				goblAddTaxNote(inv, tc, codes)
			}
		}
	}
}

// goblAddTaxNote adds the exemption reason text of a tax category as a tax note
// with its code, or its VAT breakdown entry's, unless a note of the same
// category and code is already there.
func goblAddTaxNote(inv *bill.Invoice, tc *TaxCategory, codes map[string]*taxCategoryInfo) {
	if tc.ID == nil || !slices.Contains(exemptTaxCategories, tc.ID.Value) || tc.TaxScheme == nil || tc.TaxExemptionReason == nil || *tc.TaxExemptionReason == "" {
		return
	}
	cat := cbc.Code(tc.TaxScheme.ID.Value)
	ext := tax.ExtensionsOf(cbc.CodeMap{untdid.ExtKeyTaxCategory: cbc.Code(tc.ID.Value)})
	key := buildTaxCategoryKey(tc.TaxScheme.ID.Value, tc.ID.Value, tc.Percent)
	if code := exemptionCode(tc.TaxExemptionReasonCode, codes[key]); code != cbc.CodeEmpty {
		ext = ext.Set(cef.ExtKeyVATEX, code)
	}
	if inv.Tax != nil {
		for _, n := range inv.Tax.Notes {
			if n.Category == cat && n.Ext.Equals(ext) {
				return
			}
		}
	}
	inv.Tax = inv.Tax.MergeNotes(&tax.Note{Category: cat, Text: cleanString(*tc.TaxExemptionReason), Ext: ext})
}

// FindTaxNote provides the note that applies to a tax combo or rate with these
// extensions: one with its UNTDID tax category whose other extensions it also
// has, such as the VATEX code. The note that matches the most extensions wins.
func FindTaxNote(notes []*tax.Note, catCode cbc.Code, ext tax.Extensions) *tax.Note {
	var found *tax.Note
	for _, n := range notes {
		if n == nil || n.Category != catCode || n.Ext.Get(untdid.ExtKeyTaxCategory) == cbc.CodeEmpty || !ext.Contains(n.Ext) {
			continue
		}
		if found == nil || n.Ext.Len() > found.Ext.Len() {
			found = n
		}
	}
	return found
}

// exchangeRatePrecision is the number of decimals kept when deriving a rate
// from two rounded totals, so converting BT-110 gives back BT-111.
const exchangeRatePrecision = 6

// goblExchangeRates derives the exchange rate from BT-111 / BT-110 when
// DocumentCurrencyCode differs from TaxCurrencyCode.
func goblExchangeRates(docCurrency, taxCurrency cur.Code, doc, acc *TaxTotal) []*cur.ExchangeRate {
	if doc == nil || acc == nil {
		return nil
	}

	docAmount, err := num.AmountFromString(normalizeNumericString(doc.TaxAmount.Value))
	if err != nil || docAmount.IsZero() {
		return nil
	}
	taxAmount, err := num.AmountFromString(normalizeNumericString(acc.TaxAmount.Value))
	if err != nil {
		return nil
	}

	rate := taxAmount.RescaleUp(exchangeRatePrecision).Divide(docAmount)

	return []*cur.ExchangeRate{
		{
			From:   docCurrency,
			To:     taxCurrency,
			Amount: rate,
		},
	}
}

// goblTaxExchangeRate parses cac:TaxExchangeRate (BT-167/BT-167-1/BT-167-2/
// EXT-FR-FE-192) into a GOBL exchange rate.
func goblTaxExchangeRate(er *ExchangeRate) *cur.ExchangeRate {
	if er.SourceCurrencyCode == nil || er.TargetCurrencyCode == nil || er.CalculationRate == nil {
		return nil
	}

	amount, err := num.AmountFromString(normalizeNumericString(*er.CalculationRate))
	if err != nil {
		return nil
	}

	rate := &cur.ExchangeRate{
		From:   cur.Code(*er.SourceCurrencyCode),
		To:     cur.Code(*er.TargetCurrencyCode),
		Amount: amount,
	}
	if er.Date != nil {
		if d, err := parseDate(*er.Date); err == nil {
			dt := cal.MakeDateTime(d.Year, d.Month, d.Day, 0, 0, 0)
			rate.At = &dt
		}
	}
	return rate
}
