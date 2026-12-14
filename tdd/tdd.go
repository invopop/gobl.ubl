// Package tdd builds the Tax Data Document (TDD) a Peppol service provider sends a tax
// authority for each invoice it sends (C2) or receives (C3). Each country is a profile
// in its own package that registers itself, as GOBL regimes and add-ons do: import
// tdd/profiles to load them all, then build a report with NewTaxDataDocumentFromInvoice.
package tdd

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
)

// Role is the corner reporting the document.
type Role string

// Reporter roles.
const (
	RoleSender   Role = "C2"
	RoleReceiver Role = "C3"
)

// TypeCode is the kind of report.
type TypeCode string

// Report types.
const (
	TypeSubmit    TypeCode = "S"
	TypeResubmit  TypeCode = "R" // replaces a rejected or unanswered report
	TypeDisregard TypeCode = "D" // withdraws a report when C4 is unreachable
)

// Errors a profile returns.
var (
	ErrInvalidInput  = errors.New("tdd: invalid input")
	ErrNotReportable = errors.New("tdd: document not reportable")
)

// Request is what a report is built for, apart from the invoice itself.
type Request struct {
	Role         Role
	Type         TypeCode // S when empty
	Sandbox      bool
	ProviderSPID string // our provider ID, "0242:<id>"
}

// Report is the tax report of one invoice, ready to be sent.
type Report struct {
	XML      []byte
	UUID     string
	Sender   string // the reporting party's Peppol participant, scheme:value
	Receiver string // the tax authority's access point, scheme:value
}

// Receivers are the tax authority's access points, one per Peppol network.
type Receivers struct {
	Sandbox string
	Live    string
}

// Profile is what a country asks of the tax report of each invoice.
type Profile struct {
	Key          cbc.Key
	Name         string // shown when choosing a profile
	Country      l10n.Code
	Receivers    Receivers
	RequestMLS   bool
	VESID        string // the phorm rule set the report is checked with
	DocumentType string // the report's Peppol document type
	ProcessID    string // the report's Peppol process

	// BuildTaxDataDocument builds the report of a Peppol BIS invoice or credit note (UBL
	// XML), or returns ErrNotReportable when the country takes no report of it.
	BuildTaxDataDocument func(data []byte, req *Request) (*Report, error)
}

//--------------------------------------------------------------------------------- Registry

// registry holds the profiles the country packages register.
var registry = struct {
	sync.RWMutex
	profiles map[cbc.Key]*Profile
}{profiles: map[cbc.Key]*Profile{}}

// RegisterProfile adds a country's profile, from its package's init.
func RegisterProfile(p *Profile) {
	// Make sure the profile can be used
	if p == nil || p.Key == cbc.KeyEmpty || p.BuildTaxDataDocument == nil {
		panic("tdd: a profile needs a key and a BuildTaxDataDocument function")
	}

	// Add it, a key is registered once
	registry.Lock()
	defer registry.Unlock()
	if _, ok := registry.profiles[p.Key]; ok {
		panic(fmt.Sprintf("tdd: profile %q registered twice", p.Key))
	}
	registry.profiles[p.Key] = p
}

// ProfileFor returns the profile with the key.
func ProfileFor(key cbc.Key) (*Profile, error) {
	registry.RLock()
	defer registry.RUnlock()
	p, ok := registry.profiles[key]
	if !ok {
		return nil, fmt.Errorf("%w: unknown tax report profile %q", ErrInvalidInput, key)
	}
	return p, nil
}

// NewTaxDataDocumentFromInvoice builds the report of a Peppol BIS invoice or credit note
// (UBL XML) with the profile of the key. It returns ErrInvalidInput when no country
// registered the key, and ErrNotReportable when the country takes no report of it.
func NewTaxDataDocumentFromInvoice(key cbc.Key, data []byte, req *Request) (*Report, error) {
	// Find the country's profile
	p, err := ProfileFor(key)
	if err != nil {
		return nil, err
	}

	// Build the report the country's way
	return p.BuildTaxDataDocument(data, req)
}

// AllProfiles lists the registered profiles, by key.
func AllProfiles() []*Profile {
	registry.RLock()
	defer registry.RUnlock()
	out := make([]*Profile, 0, len(registry.profiles))
	for _, p := range registry.profiles {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b *Profile) int {
		return strings.Compare(a.Key.String(), b.Key.String())
	})
	return out
}

// Receiver returns the tax authority's access point of the network.
func (p *Profile) Receiver(sandbox bool) string {
	if sandbox {
		return p.Receivers.Sandbox
	}
	return p.Receivers.Live
}
