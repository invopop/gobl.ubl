package sk

import (
	"strings"

	ubl "github.com/invopop/gobl.ubl"
)

/*
	A TDD carries a trimmed copy of the invoice or credit note it reports. The
official rules reject any field outside their allowed list, so each function
below starts from an empty element and copies over only the allowed fields.

	Source: TDD-SK 1.1.0 Schematron, ibr-tdd-25 to ibr-tdd-100
	(https://docs.peppol.eu/tdd/sk/v1.1.0/)
*/

//--------------------------------------------------------------------------------- Document

// copyDocument copies the parts of the invoice a TDD carries, and nothing else.
func copyDocument(inv *ubl.Invoice, invoiceID string) reportedDocument {
	// Copy the invoice's header values and both parties
	doc := reportedDocument{
		CustomizationID:      inv.CustomizationID,
		ID:                   inv.ID,
		UUID:                 invoiceID,
		IssueDate:            inv.IssueDate,
		IssueTime:            inv.IssueTime,
		DocumentTypeCode:     typeCode(inv),
		TaxPointDate:         inv.TaxPointDate,
		DocumentCurrencyCode: inv.DocumentCurrencyCode,
		TaxCurrencyCode:      inv.TaxCurrencyCode,
		AccountingSupplierParty: ubl.SupplierParty{
			Party: copyParty(inv.AccountingSupplierParty.Party),
		},
		AccountingCustomerParty: ubl.CustomerParty{
			Party: copyBuyerParty(inv.AccountingCustomerParty.Party),
		},
		MonetaryTotal: inv.LegalMonetaryTotal,
	}

	// Copy the profile, when there is one
	if inv.ProfileID != nil {
		doc.ProfileID = inv.ProfileID.Value
	}

	// Join all notes into one, as a TDD carries a single note
	if len(inv.Note) > 0 {
		doc.Note = strings.Join(inv.Note, "\n\n")
	}

	// Copy the period, the preceding invoices and the delivery date
	doc.InvoicePeriod = copyDocumentPeriod(inv)
	doc.BillingReference = copyBillingReferences(inv)
	doc.Delivery = copyDelivery(inv)

	// Copy the tax representative, when there is one
	if inv.TaxRepresentativeParty != nil {
		doc.TaxRepresentativeParty = copyParty(inv.TaxRepresentativeParty)
	}

	// Copy the payment means
	for _, pm := range inv.PaymentMeans {
		doc.PaymentMeans = append(doc.PaymentMeans, copyPaymentMeans(pm))
	}

	// Copy the document's allowances and charges
	for _, ac := range inv.AllowanceCharge {
		doc.AllowanceCharge = append(doc.AllowanceCharge, copyDocumentAllowanceCharge(&ac))
	}

	// Copy the VAT summary
	for _, tt := range inv.TaxTotal {
		doc.TaxTotal = append(doc.TaxTotal, copyTaxTotal(tt))
	}

	// Copy the lines, which credit notes keep apart from invoice lines
	lines := inv.InvoiceLines
	if len(inv.CreditNoteLines) > 0 {
		lines = inv.CreditNoteLines
	}
	for _, l := range lines {
		doc.DocumentLines = append(doc.DocumentLines, copyLine(l))
	}
	return doc
}

// typeCode gives the type code of an invoice or a credit note.
func typeCode(inv *ubl.Invoice) string {
	// Take the invoice type code
	if inv.InvoiceTypeCode != nil {
		return inv.InvoiceTypeCode.Value
	}

	// Otherwise take the credit note type code
	if inv.CreditNoteTypeCode != nil {
		return inv.CreditNoteTypeCode.Value
	}
	return ""
}

// copyDocumentPeriod copies the first invoice period, its dates and code only.
func copyDocumentPeriod(inv *ubl.Invoice) *ubl.Period {
	// Skip invoices without a period
	if len(inv.InvoicePeriod) == 0 {
		return nil
	}

	// Copy the dates and the code of the first period
	p := inv.InvoicePeriod[0]
	return &ubl.Period{StartDate: p.StartDate, EndDate: p.EndDate, DescriptionCode: p.DescriptionCode}
}

// copyBillingReferences copies the preceding invoices, their number and date only.
func copyBillingReferences(inv *ubl.Invoice) []*ubl.BillingReference {
	var out []*ubl.BillingReference
	for _, br := range inv.BillingReference {
		// Skip references that point to no invoice
		if br == nil || br.InvoiceDocumentReference == nil {
			continue
		}

		// Copy the number and the date of the preceding invoice
		out = append(out, &ubl.BillingReference{
			InvoiceDocumentReference: &ubl.Reference{
				ID:        ubl.IDType{Value: br.InvoiceDocumentReference.ID.Value},
				IssueDate: br.InvoiceDocumentReference.IssueDate,
			},
		})
	}
	return out
}

// copyDelivery copies the first actual delivery date, and nothing else.
func copyDelivery(inv *ubl.Invoice) *ubl.Delivery {
	for _, d := range inv.Delivery {
		// Take the first delivery that has a date
		if d != nil && d.ActualDeliveryDate != nil {
			return &ubl.Delivery{ActualDeliveryDate: d.ActualDeliveryDate}
		}
	}
	return nil
}

//--------------------------------------------------------------------------------- Parties

// taxSchemeVAT is the only tax scheme a TDD party carries.
const taxSchemeVAT = "VAT"

// copyParty copies the country and the VAT ID of the seller or the tax representative.
func copyParty(p *ubl.Party) *ubl.Party {
	// Start from an empty party, kept empty when there is none
	out := new(ubl.Party)
	if p == nil {
		return out
	}

	// Copy the country, and nothing else of the address
	if p.PostalAddress != nil && p.PostalAddress.Country != nil {
		out.PostalAddress = &ubl.PostalAddress{
			Country: &ubl.Country{IdentificationCode: p.PostalAddress.Country.IdentificationCode},
		}
	}

	// Copy the VAT ID
	if pts := vatScheme(p); pts != nil {
		out.PartyTaxScheme = []ubl.PartyTaxScheme{{
			CompanyID: &ubl.IDType{Value: pts.CompanyID.Value},
			TaxScheme: &ubl.TaxScheme{ID: ubl.IDType{Value: taxSchemeVAT}},
		}}
	}
	return out
}

// copyBuyerParty copies the buyer: the same as copyParty, plus its registered name and legal registration ID.
func copyBuyerParty(p *ubl.Party) *ubl.Party {
	// Copy the country and the VAT ID
	out := copyParty(p)

	// Skip the name when the buyer has none
	if p == nil || p.PartyLegalEntity == nil || p.PartyLegalEntity.RegistrationName == nil {
		return out
	}

	// Copy the registered name
	out.PartyLegalEntity = &ubl.PartyLegalEntity{RegistrationName: p.PartyLegalEntity.RegistrationName}

	// Copy the legal registration ID with its scheme, when there is one
	if id := p.PartyLegalEntity.CompanyID; id != nil && id.Value != "" {
		out.PartyLegalEntity.CompanyID = &ubl.IDType{Value: id.Value, SchemeID: id.SchemeID}
	}
	return out
}

// vatScheme finds the party's VAT registration, if any.
func vatScheme(p *ubl.Party) *ubl.PartyTaxScheme {
	// Skip a missing party
	if p == nil {
		return nil
	}

	for i := range p.PartyTaxScheme {
		pts := &p.PartyTaxScheme[i]

		// Skip registrations without an ID
		if pts.CompanyID == nil || pts.CompanyID.Value == "" {
			continue
		}

		// Skip registrations for other taxes than VAT
		if pts.TaxScheme == nil || pts.TaxScheme.ID.Value != taxSchemeVAT {
			continue
		}
		return pts
	}
	return nil
}

//--------------------------------------------------------------------------------- Payments

// copyPaymentMeans copies how the invoice is paid: the code and its name, the
// payment ID, the card, the payee account and the mandate.
func copyPaymentMeans(pm ubl.PaymentMeans) ubl.PaymentMeans {
	// Copy the payment code, its name and the payment ID
	out := ubl.PaymentMeans{
		PaymentMeansCode: ubl.IDType{Value: pm.PaymentMeansCode.Value, Name: pm.PaymentMeansCode.Name},
		PaymentID:        pm.PaymentID,
	}

	// Copy the card: its number, network and holder
	if ca := pm.CardAccount; ca != nil {
		out.CardAccount = &ubl.CardAccount{
			PrimaryAccountNumberID: ca.PrimaryAccountNumberID,
			NetworkID:              ca.NetworkID,
			HolderName:             ca.HolderName,
		}
	}

	// Copy the payee's account and its bank branch
	if fa := pm.PayeeFinancialAccount; fa != nil {
		out.PayeeFinancialAccount = &ubl.FinancialAccount{ID: fa.ID}
		if fa.FinancialInstitutionBranch != nil && fa.FinancialInstitutionBranch.ID != nil {
			out.PayeeFinancialAccount.FinancialInstitutionBranch = &ubl.Branch{ID: fa.FinancialInstitutionBranch.ID}
		}
	}

	// Copy the direct debit mandate and the payer's account
	if m := pm.PaymentMandate; m != nil {
		out.PaymentMandate = &ubl.PaymentMandate{ID: m.ID}
		if m.PayerFinancialAccount != nil {
			out.PaymentMandate.PayerFinancialAccount = &ubl.FinancialAccount{ID: m.PayerFinancialAccount.ID}
		}
	}
	return out
}

//--------------------------------------------------------------------------------- Allowances and Charges

// copyDocumentAllowanceCharge copies a document allowance or charge: the same as
// copyLineAllowanceCharge, plus its tax categories.
func copyDocumentAllowanceCharge(ac *ubl.AllowanceCharge) ubl.AllowanceCharge {
	// Copy the amounts and the reasons
	out := copyLineAllowanceCharge(ac)

	// Copy the tax categories, allowed at document level only
	for _, c := range ac.TaxCategory {
		if c != nil {
			out.TaxCategory = append(out.TaxCategory, copyTaxCategory(c))
		}
	}
	return out
}

// copyLineAllowanceCharge copies a line allowance or charge: its amounts and reasons.
func copyLineAllowanceCharge(ac *ubl.AllowanceCharge) ubl.AllowanceCharge {
	return ubl.AllowanceCharge{
		ChargeIndicator:           ac.ChargeIndicator,
		AllowanceChargeReasonCode: ac.AllowanceChargeReasonCode,
		AllowanceChargeReason:     ac.AllowanceChargeReason,
		MultiplierFactorNumeric:   ac.MultiplierFactorNumeric,
		Amount:                    ac.Amount,
		BaseAmount:                ac.BaseAmount,
	}
}

//--------------------------------------------------------------------------------- Taxes

// copyTaxTotal copies the VAT summary: the total and each category's amounts.
func copyTaxTotal(tt ubl.TaxTotal) ubl.TaxTotal {
	// Copy the total VAT amount
	out := ubl.TaxTotal{TaxAmount: tt.TaxAmount}

	// Copy each category's amounts, with its exemption reason
	for _, st := range tt.TaxSubtotal {
		out.TaxSubtotal = append(out.TaxSubtotal, ubl.TaxSubtotal{
			TaxableAmount: st.TaxableAmount,
			TaxAmount:     st.TaxAmount,
			TaxCategory:   *copyTaxCategoryWithExemption(&st.TaxCategory),
		})
	}
	return out
}

// copyTaxCategory copies a tax category: its code, rate and scheme.
func copyTaxCategory(c *ubl.TaxCategory) *ubl.TaxCategory {
	// Copy the code and the rate
	out := &ubl.TaxCategory{ID: c.ID, Percent: c.Percent}

	// Copy the scheme, its code only
	if c.TaxScheme != nil {
		out.TaxScheme = &ubl.TaxScheme{ID: ubl.IDType{Value: c.TaxScheme.ID.Value}}
	}
	return out
}

// copyTaxCategoryWithExemption copies a tax category of the VAT summary: the same
// as copyTaxCategory, plus the exemption reason.
func copyTaxCategoryWithExemption(c *ubl.TaxCategory) *ubl.TaxCategory {
	// Copy the code, the rate and the scheme
	out := copyTaxCategory(c)

	// Copy the exemption reason, allowed in the VAT summary only
	out.TaxExemptionReasonCode = c.TaxExemptionReasonCode
	out.TaxExemptionReason = c.TaxExemptionReason
	return out
}

//--------------------------------------------------------------------------------- Lines

// copyLine copies one invoice or credit note line, the allowed fields only.
func copyLine(l ubl.InvoiceLine) documentLine {
	// Copy the line number and its net amount
	out := documentLine{
		ID:                  l.ID,
		LineExtensionAmount: l.LineExtensionAmount,
	}

	// Copy the quantity with its unit, taking the credited quantity for credit notes
	q := l.InvoicedQuantity
	if q == nil {
		q = l.CreditedQuantity
	}
	if q != nil {
		out.InvoicedQuantity = &ubl.Quantity{UnitCode: q.UnitCode, Value: q.Value}
	}

	// Join the line's notes into one
	if len(l.Note) > 0 {
		out.Note = strings.Join(l.Note, "\n\n")
	}

	// Copy the line's period, its dates only
	if l.InvoicePeriod != nil {
		out.InvoicePeriod = &ubl.Period{StartDate: l.InvoicePeriod.StartDate, EndDate: l.InvoicePeriod.EndDate}
	}

	// Copy the line's allowances and charges
	for _, ac := range l.AllowanceCharge {
		if ac != nil {
			c := copyLineAllowanceCharge(ac)
			out.AllowanceCharge = append(out.AllowanceCharge, &c)
		}
	}

	// Copy the item
	if l.Item != nil {
		out.Item = copyItem(l.Item)
	}

	// Copy the price amount, and nothing else of the price
	if p := l.Price; p != nil {
		out.Price = &ubl.Price{PriceAmount: p.PriceAmount}
	}
	return out
}

// copyItem copies a line's item: its name, description, classifications and tax category.
func copyItem(it *ubl.Item) *ubl.Item {
	// Copy the name and the description
	out := &ubl.Item{Description: it.Description, Name: it.Name}

	// Copy the classifications
	out.CommodityClassification = copyClassifications(it)

	// Copy the tax category: its code, rate and scheme
	if ct := it.ClassifiedTaxCategory; ct != nil {
		out.ClassifiedTaxCategory = &ubl.ClassifiedTaxCategory{ID: ct.ID, Percent: ct.Percent}
		if ct.TaxScheme != nil {
			out.ClassifiedTaxCategory.TaxScheme = &ubl.TaxScheme{ID: ubl.IDType{Value: ct.TaxScheme.ID.Value}}
		}
	}
	return out
}

// copyClassifications copies an item's classification codes, each with its list only.
func copyClassifications(it *ubl.Item) *[]ubl.CommodityClassification {
	// Skip items without classifications
	if it.CommodityClassification == nil {
		return nil
	}

	// Copy each code with its list, skipping the ones without a code
	var out []ubl.CommodityClassification
	for _, cc := range *it.CommodityClassification {
		if cc.ItemClassificationCode == nil {
			continue
		}
		out = append(out, ubl.CommodityClassification{ItemClassificationCode: &ubl.IDType{
			Value:  cc.ItemClassificationCode.Value,
			ListID: cc.ItemClassificationCode.ListID,
		}})
	}

	// Leave the classifications out when none had a code
	if len(out) == 0 {
		return nil
	}
	return &out
}
