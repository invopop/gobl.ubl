package ubl

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/invopop/gobl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRootNamespaces checks that rootNamespaces lists exactly what an exported
// root declares, besides the default namespace.
func TestRootNamespaces(t *testing.T) {
	for _, name := range []string{"invoice-minimal.json", "credit-note.json"} {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("test", "data", "convert", name))
			require.NoError(t, err)
			env := new(gobl.Envelope)
			require.NoError(t, json.Unmarshal(src, env))
			doc, err := ExportInvoice(env)
			require.NoError(t, err)
			data, err := Encode(doc)
			require.NoError(t, err)

			ns := rootDeclarations(t, data)
			assert.True(t, rootDeclares("", ns[""]), "default namespace %q", ns[""])
			delete(ns, "")
			assert.Equal(t, rootNamespaces, ns)
		})
	}
}

// rootDeclarations returns the namespace declarations of the root of data.
func rootDeclarations(t *testing.T, data []byte) map[string]string {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.RawToken()
		require.NoError(t, err)
		if start, ok := tok.(xml.StartElement); ok {
			return declared(start.Attr)
		}
	}
}
