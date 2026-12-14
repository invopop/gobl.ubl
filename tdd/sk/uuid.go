package sk

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl.ubl/tdd"
)

/*
	The invoice ID in the report must be the one any party can compute on its own
from the same five invoice values: the seller's Peppol address scheme and value,
the type code, the number and the issue date.

	Source: Slovakia Solution Architecture V1.2.2, section 9.2.3, ID-BDID-01
*/

// invoiceUUID computes the ID of the invoice the report refers to.
func invoiceUUID(inv *ubl.Invoice) (string, error) {
	// Make sure there is a document
	if inv == nil {
		return "", fmt.Errorf("%w: no document", tdd.ErrInvalidInput)
	}

	// Take the seller's Peppol address, left empty when missing
	var scheme, endpoint string
	if p := inv.AccountingSupplierParty.Party; p != nil && p.EndpointID != nil {
		scheme = p.EndpointID.SchemeID
		endpoint = p.EndpointID.Value
	}

	// Compute the ID from the five invoice values
	return invoiceUUIDOf(scheme, endpoint, typeCode(inv), inv.ID, inv.IssueDate)
}

// invoiceUUIDOf computes the invoice ID from its five values, in the official order.
func invoiceUUIDOf(parts ...string) (string, error) {
	// Make sure all five values are given
	names := []string{"BT-34-1", "BT-34", "BT-3", "BT-1", "BT-2"}
	if len(parts) != len(names) {
		return "", fmt.Errorf("%w: the invoice UUID takes %d parts, not %d", tdd.ErrInvalidInput, len(names), len(parts))
	}

	// Trim spaces, tabs and line breaks from each value, keeping its case, and make sure none is empty
	values := make([]string, len(parts))
	for i, part := range parts {
		values[i] = strings.Trim(part, " \t\r\n")
		if values[i] == "" {
			return "", fmt.Errorf("%w: %s is empty, the invoice UUID cannot be computed", tdd.ErrNotReportable, names[i])
		}
	}

	// Join the values with single spaces and turn them into a UUID with the official namespace
	namespace := uuid.MustParse("e0bc4ac8-b025-46e5-a76d-0c893fc3027e")
	return uuid.NewSHA1(namespace, []byte(strings.Join(values, " "))).String(), nil
}
