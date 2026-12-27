// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// A date of the document properties that is not a date that can be read
// is kept as written in Metadata.Extra, under the core property element's
// local name in lower case (in Office 2003's XML formats, the key of the
// core property it corresponds to), and said in a warning input.repaired
// at severity info; its field of the metadata stays empty. A date that
// can be read fills its field, as before.
func TestPropertyDateNotReadIsKept(t *testing.T) {
	pkg := ooxmltest.Docx(ooxmltest.Para("x")).
		WithCore(`<dcterms:created xsi:type="dcterms:W3CDTF">le 4 mars 2026</dcterms:created>` +
			`<dcterms:modified xsi:type="dcterms:W3CDTF">2026-03-05T16:45:10+01:00</dcterms:modified>`).Bytes()
	ss := ssBook(`<DocumentProperties xmlns="urn:schemas-microsoft-com:office:office"><Created>2026-03-04T09:30:00Z</Created>` +
		`<LastSaved>13/03/2026 10:00</LastSaved></DocumentProperties>` +
		`<Worksheet ss:Name="S"><Table><Row><Cell><Data ss:Type="String">x</Data></Cell></Row></Table></Worksheet>`)
	for _, c := range []struct {
		name             string
		data             []byte
		key, value, what string
		created, mod     time.Time
	}{
		{"docx", pkg, "created", "le 4 mars 2026", "the dcterms:created of the core properties",
			time.Time{}, time.Date(2026, 3, 5, 15, 45, 10, 0, time.UTC)},
		{"SpreadsheetML 2003", ss, "modified", "13/03/2026 10:00", "the o:LastSaved of the document properties",
			time.Date(2026, 3, 4, 9, 30, 0, 0, time.UTC), time.Time{}},
	} {
		doc, err := extract(t, c.data, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		ooxmltest.CheckDocument(t, doc)
		m := doc.Metadata
		if !m.Created.Equal(c.created) || !m.Modified.Equal(c.mod) {
			t.Errorf("%s: created %v, modified %v; want %v, %v", c.name, m.Created, m.Modified, c.created, c.mod)
		}
		if len(m.Extra) != 1 || m.Extra[c.key] != c.value {
			t.Errorf("%s: extra %q, want %s: %q", c.name, m.Extra, c.key, c.value)
		}
		msg := fmt.Sprintf("%s is not a date that can be read; it is kept as written in Metadata.Extra[%q]", c.what, c.key)
		n := 0
		for _, w := range doc.Warnings {
			if w.Code == gofastcore.WarnInputRepaired {
				n++
				if w.Severity != gofastcore.SeverityInfo || w.Message != msg {
					t.Errorf("%s: warning %+v, want %q at info", c.name, w, msg)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s: %d input.repaired warnings, want 1: %+v", c.name, n, doc.Warnings)
		}
	}
}

// When the document was last printed (cp:lastPrinted; o:LastPrinted in
// Office 2003's XML formats) is in Metadata.Extra["printed"], as the
// file writes it; one that is not a date that can be read is kept as
// written there too, and said in the warning of the other dates. The
// identifier of the core properties (dc:identifier) is in
// Metadata.Extra["identifier"].
func TestPropertyLastPrinted(t *testing.T) {
	docx := func(printed string) []byte {
		return ooxmltest.Docx(ooxmltest.Para("x")).
			WithCore(`<dc:identifier>urn:uuid:1843</dc:identifier><cp:lastPrinted>` + printed + `</cp:lastPrinted>` +
				`<dcterms:created xsi:type="dcterms:W3CDTF">2026-03-04T09:30:00Z</dcterms:created>`).Bytes()
	}
	ss := func(printed string) []byte {
		return ssBook(`<DocumentProperties xmlns="urn:schemas-microsoft-com:office:office"><LastPrinted>` + printed + `</LastPrinted></DocumentProperties>` +
			`<Worksheet ss:Name="S"><Table><Row><Cell><Data ss:Type="String">x</Data></Cell></Row></Table></Worksheet>`)
	}
	word := func(printed string) []byte {
		return wordDoc(`<o:DocumentProperties><o:LastPrinted>`+printed+`</o:LastPrinted></o:DocumentProperties>`, `<w:p><w:r><w:t>x</w:t></w:r></w:p>`)
	}
	for _, c := range []struct {
		name       string
		data       []byte
		value      string
		identifier string
		warning    string
	}{
		{"docx", docx("2026-03-01T09:21:44Z"), "2026-03-01T09:21:44Z", "urn:uuid:1843", ""},
		{"docx, not a date", docx("1 mars 2026"), "1 mars 2026", "urn:uuid:1843", "the cp:lastPrinted of the core properties"},
		{"SpreadsheetML 2003", ss("2005-11-02T08:15:00Z"), "2005-11-02T08:15:00Z", "", ""},
		{"SpreadsheetML 2003, not a date", ss("02/11/2005"), "02/11/2005", "", "the o:LastPrinted of the document properties"},
		{"WordprocessingML 2003", word("2004-06-30T17:00:00Z"), "2004-06-30T17:00:00Z", "", ""},
	} {
		doc, err := extract(t, c.data, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		ooxmltest.CheckDocument(t, doc)
		if got := doc.Metadata.Extra["printed"]; got != c.value {
			t.Errorf("%s: extra[printed] = %q, want %q", c.name, got, c.value)
		}
		if got := doc.Metadata.Extra["identifier"]; got != c.identifier {
			t.Errorf("%s: extra[identifier] = %q, want %q", c.name, got, c.identifier)
		}
		var got []string
		for _, w := range doc.Warnings {
			if w.Code == gofastcore.WarnInputRepaired {
				got = append(got, w.Message)
			}
		}
		var want []string
		if c.warning != "" {
			want = []string{c.warning + ` is not a date that can be read; it is kept as written in Metadata.Extra["printed"]`}
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: input.repaired %q, want %q", c.name, got, want)
		}
	}
}
