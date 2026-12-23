package ubl_test

import (
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleDocumentStatus = `<?xml version="1.0" encoding="UTF-8"?>
<DocumentStatus xmlns="urn:oasis:names:specification:ubl:schema:xsd:DocumentStatus-2" xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>STATUS-1</cbc:ID>
  <cbc:IssueDate>2026-05-29</cbc:IssueDate>
  <cac:DocumentResponse>
    <cac:Response>
      <cbc:ResponseCode>206</cbc:ResponseCode>
      <cbc:Description>Partly accepted</cbc:Description>
      <cac:Status>
        <cbc:StatusReasonCode>200</cbc:StatusReasonCode>
        <cbc:StatusReason>Found</cbc:StatusReason>
        <cbc:SequenceID>0001</cbc:SequenceID>
      </cac:Status>
    </cac:Response>
    <cac:DocumentReference>
      <cbc:ID>INV-1</cbc:ID>
      <cbc:IssueDate>2026-05-20</cbc:IssueDate>
      <cbc:ReferencedDocumentInternalAddress>LOC:1</cbc:ReferencedDocumentInternalAddress>
      <cbc:DocumentStatusCode>200</cbc:DocumentStatusCode>
    </cac:DocumentReference>
    <cac:DocumentReference>
      <cbc:ID>INV-2</cbc:ID>
      <cbc:DocumentStatusCode>ERR-45</cbc:DocumentStatusCode>
      <cbc:DocumentDescription>Not registered</cbc:DocumentDescription>
    </cac:DocumentReference>
  </cac:DocumentResponse>
  <cac:AdditionalDocumentResponse>
    <cac:Response><cbc:ResponseCode>PAID</cbc:ResponseCode></cac:Response>
    <cac:DocumentReference><cbc:ID>INV-3</cbc:ID></cac:DocumentReference>
  </cac:AdditionalDocumentResponse>
  <cac:AdditionalDocumentResponse>
    <cac:Response><cbc:ResponseCode>REFUSED</cbc:ResponseCode></cac:Response>
    <cac:DocumentReference><cbc:ID>INV-4</cbc:ID></cac:DocumentReference>
  </cac:AdditionalDocumentResponse>
</DocumentStatus>`

func TestDecodeDocumentStatus(t *testing.T) {
	ds, err := ubl.DecodeDocumentStatus([]byte(sampleDocumentStatus))
	require.NoError(t, err)

	assert.Equal(t, "STATUS-1", ds.ID)
	assert.Equal(t, "2026-05-29", ds.IssueDate)

	resp := ds.DocumentResponse
	require.NotNil(t, resp)
	assert.Equal(t, "206", resp.Response.ResponseCode.Value)
	assert.Equal(t, []string{"Partly accepted"}, resp.Response.Description)
	require.Len(t, resp.Response.Status, 1)
	assert.Equal(t, "200", resp.Response.Status[0].StatusReasonCode.Value)
	assert.Equal(t, "0001", resp.Response.Status[0].SequenceID)

	require.Len(t, resp.DocumentReference, 2)
	assert.Equal(t, "LOC:1", resp.DocumentReference[0].ReferencedDocumentInternalAddress)
	assert.Equal(t, "200", resp.DocumentReference[0].DocumentStatusCode)
	assert.Equal(t, "ERR-45", resp.DocumentReference[1].DocumentStatusCode)
	assert.Equal(t, []string{"Not registered"}, resp.DocumentReference[1].DocumentDescription)

	require.Len(t, ds.AdditionalDocumentResponse, 2)
	assert.Equal(t, "PAID", ds.AdditionalDocumentResponse[0].Response.ResponseCode.Value)
	assert.Equal(t, "INV-4", ds.AdditionalDocumentResponse[1].DocumentReference[0].ID)

	t.Run("another document", func(t *testing.T) {
		_, err := ubl.DecodeDocumentStatus([]byte(`<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"/>`))
		assert.ErrorIs(t, err, ubl.ErrUnknownDocumentType)
	})

	t.Run("invalid XML", func(t *testing.T) {
		_, err := ubl.DecodeDocumentStatus([]byte(sampleDocumentStatus[:len(sampleDocumentStatus)-20]))
		assert.Error(t, err)
	})

	t.Run("not decoded with the documents that can be imported", func(t *testing.T) {
		_, err := ubl.Decode([]byte(sampleDocumentStatus))
		assert.ErrorIs(t, err, ubl.ErrUnknownDocumentType)
	})
}
