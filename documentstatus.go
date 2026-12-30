package ubl

import (
	"encoding/xml"
	"maps"

	"github.com/invopop/xmlctx"
)

// NamespaceUBLDocumentStatus is the UBL 2.1 DocumentStatus root namespace.
const NamespaceUBLDocumentStatus = "urn:oasis:names:specification:ubl:schema:xsd:DocumentStatus-2"

// DocumentStatus represents a UBL 2.1 DocumentStatus document, used to report
// the status of previously received documents.
type DocumentStatus struct {
	XMLName xml.Name

	ID        string `xml:"cbc:ID"`
	IssueDate string `xml:"cbc:IssueDate,omitempty"`

	DocumentResponse           *DocumentStatusResponse   `xml:"cac:DocumentResponse"`
	AdditionalDocumentResponse []*DocumentStatusResponse `xml:"cac:AdditionalDocumentResponse,omitempty"`
}

// DocumentStatusResponse pairs one Response with the documents it concerns.
type DocumentStatusResponse struct {
	Response          *Response                    `xml:"cac:Response"`
	DocumentReference []*ResponseDocumentReference `xml:"cac:DocumentReference"`
}

// DecodeDocumentStatus reads raw UBL data into a DocumentStatus.
func DecodeDocumentStatus(data []byte) (*DocumentStatus, error) {
	ns, err := extractRootNamespace(data)
	if err != nil {
		return nil, err
	}
	if ns != NamespaceUBLDocumentStatus {
		return nil, ErrUnknownDocumentType
	}
	namespaces := maps.Clone(rootNamespaces)
	namespaces[""] = ns
	ds := new(DocumentStatus)
	if err := xmlctx.Unmarshal(data, ds, xmlctx.WithNamespaces(namespaces)); err != nil {
		return nil, err
	}
	return ds, nil
}
