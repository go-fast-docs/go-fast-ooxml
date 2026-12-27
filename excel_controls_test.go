// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package gofastooxml_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml/internal/ooxmltest"
)

// A sheet's form controls give what their stand-in shapes do not, as
// go-fast-odf gives a form control's: a ticked check box or option button
// a block "checked" ("mixed" for a check box in the third state) at its
// cell, with its name in Attrs["field"] and its kind in
// Attrs["control"]; a list or combo box the entries of its range on the
// same sheet as a choices note there. A box that is not ticked, and a
// list whose range is on another sheet, give nothing.
func TestExcelFormControls(t *testing.T) {
	control := func(id, rel, name string, col, row int) string {
		return fmt.Sprintf(`<control shapeId="%s" r:id="%s" name="%s"><controlPr><anchor><from><xdr:col>%d</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></from>`+
			`<to><xdr:col>%d</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>%d</xdr:row><xdr:rowOff>0</xdr:rowOff></to></anchor></controlPr></control>`, id, rel, name, col, row, col+1, row+1)
	}
	controls := `<controls xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing">` +
		`<mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice Requires="x14">` + control("1025", "rId1", "Check Box 1", 3, 0) + `</mc:Choice>` +
		`<mc:Fallback>` + control("1025", "rId1", "Check Box 1", 3, 0) + `</mc:Fallback></mc:AlternateContent>` +
		control("1026", "rId2", "Check Box 2", 3, 2) + control("1027", "rId3", "List Box 3", 5, 0) + control("1028", "rId4", "Drop Down 4", 5, 4) +
		`</controls>`
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Paris"), xlStr("H1", "Rouge")) + xlRow(2, xlStr("H2", "Vert")) + xlRow(3, xlStr("H3", "Bleu")), Extra: controls})
	props := []string{
		`objectType="CheckBox" checked="Checked"`,
		`objectType="CheckBox"`,
		`objectType="List" fmlaRange="$H$1:$H$3"`,
		`objectType="Drop" fmlaRange="Other!$A$1:$A$3"`,
	}
	for i, p := range props {
		name := fmt.Sprintf("ctrlProps/ctrlProp%d.xml", i+1)
		pkg.Rel(firstSheet, relBase+"ctrlProp", "../"+name)
		pkg.Add("xl/"+name, "application/vnd.ms-excel.controlproperties+xml",
			`<formControlPr xmlns="http://schemas.microsoft.com/office/spreadsheetml/2009/9/main" `+p+`/>`)
	}
	doc := excel(t, pkg, nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		if b.Table != nil {
			continue
		}
		got = append(got, fmt.Sprintf("%s %s %q %s %s %s", b.Kind, b.Loc.Range, b.Text, b.Attrs[gofastcore.AttrNoteType], b.Attrs[gofastcore.AttrField], b.Attrs["control"]))
	}
	want := []string{
		`paragraph D1 "checked"  Check Box 1 checkbox`,
		`note F1 "Rouge\nVert\nBleu" choices List Box 3 `,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// The messages of a data validation (its input message, promptTitle and
// prompt, and its error message, errorTitle and error) are attribute
// notes at the cells it is for, a note for each text with the attribute's
// name in Attrs["attribute"], of any kind of validation, following the
// table those cells are in.
func TestExcelValidationMessages(t *testing.T) {
	validations := `<dataValidations count="2">` +
		`<dataValidation type="whole" allowBlank="1" showInputMessage="1" showErrorMessage="1" promptTitle="Âge" prompt="Entrez votre âge en années" errorTitle="Erreur" error="Un nombre entier, s'il vous plaît" sqref="B2:B3"><formula1>0</formula1><formula2>130</formula2></dataValidation>` +
		`<dataValidation type="list" allowBlank="1" showInputMessage="1" prompt="Choose one" sqref="C2"><formula1>"a,b"</formula1></dataValidation>` +
		`</dataValidations>`
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Name"), xlStr("B1", "Age"), xlStr("C1", "Pick")) + xlRow(2, xlStr("A2", "Ada"), xlStr("B2", "36"), xlStr("C2", "a")), Extra: validations})
	doc := excel(t, pkg, nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		if b.Table != nil {
			got = append(got, "table "+b.Loc.Range)
			continue
		}
		got = append(got, fmt.Sprintf("%s %s %q %s %s", b.Kind, b.Loc.Range, b.Text, b.Attrs[gofastcore.AttrNoteType], b.Attrs["attribute"]))
	}
	want := []string{
		`table A1:C2`,
		`note B2:B3 "Âge" attribute promptTitle`,
		`note B2:B3 "Entrez votre âge en années" attribute prompt`,
		`note B2:B3 "Erreur" attribute errorTitle`,
		`note B2:B3 "Un nombre entier, s'il vous plaît" attribute error`,
		`note C2 "a\nb" choices `,
		`note C2 "Choose one" attribute prompt`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A validation's messages carry what the file declares for the cells
// they are for, as the validation's drop-down list does: hidden where
// those cells are all in hidden rows or columns (not where only some
// are), and on a hidden sheet as every block of it. Before, a message of
// cells in hidden rows or columns had no display reason.
func TestExcelValidationMessagesDisplay(t *testing.T) {
	validation := func(sqref, prompt string) string {
		return `<dataValidation type="list" allowBlank="1" showInputMessage="1" promptTitle="Title of ` + prompt + `" prompt="` + prompt + `" sqref="` + sqref + `"><formula1>"a,b"</formula1></dataValidation>`
	}
	validations := `<dataValidations count="5">` + validation("A1", "shown") + validation("B2", "hidden row") + validation("C1 C3", "hidden column") +
		validation("A2:A3", "half hidden") + validation("B2 C3", "hidden row and column") + `</dataValidations>`
	data := xlRow(1, xlStr("A1", "a"), xlStr("B1", "b"), xlStr("C1", "c")) + `<row r="2" hidden="1">` + xlStr("A2", "a") + xlStr("B2", "b") + `</row>` + xlRow(3, xlStr("A3", "a"), xlStr("C3", "c"))
	pkg := ooxmltest.Xlsx(
		ooxmltest.Sheet{Name: "S", Before: `<cols><col min="3" max="3" hidden="1"/></cols>`, Data: data, Extra: validations},
		ooxmltest.Sheet{Name: "Hidden", State: "hidden", Data: xlRow(1, xlStr("A1", "a")), Extra: `<dataValidations count="1">` + validation("A1", "hidden sheet") + `</dataValidations>`})
	doc := excel(t, pkg, nil)
	var got []string
	for p := range doc.Parts {
		for _, b := range doc.Parts[p].Blocks {
			if b.Kind == gofastcore.KindNote {
				got = append(got, fmt.Sprintf("%d %s %q %s%s display=%q", p+1, b.Loc.Range, b.Text, b.Attrs[gofastcore.AttrNoteType], b.Attrs["attribute"], b.Display.String()))
			}
		}
	}
	var want []string
	for _, c := range []struct{ part, where, prompt, display string }{
		{"1", "A1", "shown", ""}, {"1", "A2:A3", "half hidden", ""}, {"1", "B2", "hidden row", "hidden"},
		{"1", "B2 C3", "hidden row and column", "hidden"}, {"1", "C1 C3", "hidden column", "hidden"}, {"2", "A1", "hidden sheet", "hidden"},
	} {
		// The list, its title and its text: one reason for the three.
		want = append(want,
			fmt.Sprintf("%s %s %q choices display=%q", c.part, c.where, "a\nb", c.display),
			fmt.Sprintf("%s %s %q attributepromptTitle display=%q", c.part, c.where, "Title of "+c.prompt, c.display),
			fmt.Sprintf("%s %s %q attributeprompt display=%q", c.part, c.where, c.prompt, c.display))
	}
	// By their cells: the order of the notes is not what is tested.
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("notes:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A sheet's page headers and footers are header and footer blocks of its
// part, before and after its cells, their sections a tab apart and their
// fields as Excel's dialog names them; an even page's, where odd and even
// pages do not differ, is declared hidden.
func TestExcelHeadersAndFooters(t *testing.T) {
	hf := `<headerFooter><oddHeader>&amp;LConfidentiel&amp;CRapport annuel</oddHeader><oddFooter>&amp;CPage &amp;P of &amp;N</oddFooter><evenFooter>Even</evenFooter></headerFooter>`
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: hf})
	doc := excel(t, pkg, nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		got = append(got, fmt.Sprintf("%s %q %s", b.Kind, b.Text, b.Display))
	}
	want := []string{`header "Confidentiel\tRapport annuel" `, `table "" `, `footer "Page &[Page] of &[Pages]" `, `footer "Even" hidden`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A page header or footer and a sheet's name are ST_Xstring, as a cell's
// text is: _x000D_ is a line end, as a sensitivity label writes at the
// end of the header it adds, and _x005F_ an underscore that would
// otherwise start such an escape. A name local to the sheet has the
// sheet's name as it reads.
func TestExcelEscapesInHeadersAndSheetNames(t *testing.T) {
	hf := `<headerFooter><oddHeader>&amp;L&amp;"Arial"&amp;12&amp;K000000 OFFICIAL&amp;1#_x000D_</oddHeader>` +
		`<oddFooter>&amp;CPage &amp;P_x000D_# OFFICIAL</oddFooter><evenFooter>8/12_x005F_x000D_</evenFooter></headerFooter>`
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "cell")), Extra: hf})
	pkg.Add("xl/workbook.xml", ooxmltest.CTWorkbook, `<workbook xmlns="`+ooxmltest.NSSheet+`" xmlns:r="`+ooxmltest.NSRel+`"><sheets>`+
		`<sheet name="Year_x000a_2024" sheetId="1" r:id="rId1"/></sheets><definedNames>`+
		`<definedName name="Total" localSheetId="0">$A$1</definedName></definedNames></workbook>`)
	doc := excel(t, pkg, nil)
	var got []string
	for _, p := range doc.Parts {
		got = append(got, fmt.Sprintf("part %q", p.Name))
		for _, b := range p.Blocks {
			got = append(got, fmt.Sprintf("%s %q", b.Kind, b.Text))
		}
	}
	want := []string{`part "Year\n2024"`, `header "OFFICIAL#"`, `table ""`, `footer "Page &[Page]\n# OFFICIAL"`, `footer "8/12_x000D_"`,
		`part ""`, `paragraph "Year\n2024!Total: $A$1"`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A picture placed in a cell (Excel 365's rich values: the cell's vm,
// xl/metadata.xml, xl/richData) is an image block at the cell, beside the
// value the cell keeps for older programs (#VALUE!).
func TestExcelPicturesInCells(t *testing.T) {
	doc := excel(t, picturesInCells(t), nil)
	var got []string
	for _, b := range doc.Parts[0].Blocks {
		line := fmt.Sprintf("%s %s %q", b.Kind, b.Loc.Range, b.Text)
		if b.Image != nil {
			line += " " + b.Image.ID
		}
		got = append(got, line)
	}
	want := []string{`table A1:C2 ""`, `image B2 "" xl/media/image1.png`, `image C2 "A red square" xl/media/image1.png`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("blocks:\n %s\nwant:\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// picturesInCells is a workbook with two pictures placed in cells.
func picturesInCells(t *testing.T) *ooxmltest.Package {
	pkg := ooxmltest.Xlsx(ooxmltest.Sheet{Name: "S", Data: xlRow(1, xlStr("A1", "Logo")) +
		`<row r="2"><c r="B2" t="e" vm="1"><v>#VALUE!</v></c><c r="C2" t="e" vm="2"><v>#VALUE!</v></c></row>`})
	const rd = "http://schemas.microsoft.com/office/2017/06/relationships/"
	pkg.Rel("xl/workbook.xml", relBase+"sheetMetadata", "metadata.xml")
	pkg.Rel("xl/workbook.xml", rd+"rdRichValue", "richData/rdrichvalue.xml")
	pkg.Rel("xl/workbook.xml", rd+"rdRichValueStructure", "richData/rdrichvaluestructure.xml")
	pkg.Rel("xl/workbook.xml", "http://schemas.microsoft.com/office/2022/10/relationships/richValueRel", "richData/richValueRel.xml")
	pkg.Add("xl/metadata.xml", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheetMetadata+xml",
		`<metadata xmlns="`+ooxmltest.NSSheet+`" xmlns:xlrd="http://schemas.microsoft.com/office/spreadsheetml/2017/richdata"><metadataTypes count="1"><metadataType name="XLRICHVALUE"/></metadataTypes>`+
			`<futureMetadata name="XLRICHVALUE" count="2"><bk><extLst><ext uri="{x}"><xlrd:rvb i="0"/></ext></extLst></bk><bk><extLst><ext uri="{x}"><xlrd:rvb i="1"/></ext></extLst></bk></futureMetadata>`+
			`<valueMetadata count="2"><bk><rc t="1" v="0"/></bk><bk><rc t="1" v="1"/></bk></valueMetadata></metadata>`)
	pkg.Add("xl/richData/rdrichvaluestructure.xml", "application/vnd.ms-excel.rdrichvaluestructure+xml",
		`<rvStructures xmlns="http://schemas.microsoft.com/office/spreadsheetml/2017/richdata" count="2"><s t="_localImage"><k n="_rvRel:LocalImageIdentifier" t="i"/><k n="CalcOrigin" t="i"/></s>`+
			`<s t="_localImage"><k n="_rvRel:LocalImageIdentifier" t="i"/><k n="CalcOrigin" t="i"/><k n="Text" t="s"/></s></rvStructures>`)
	pkg.Add("xl/richData/rdrichvalue.xml", "application/vnd.ms-excel.rdrichvalue+xml",
		`<rvData xmlns="http://schemas.microsoft.com/office/spreadsheetml/2017/richdata" count="2"><rv s="0"><v>0</v><v>5</v></rv><rv s="1"><v>0</v><v>5</v><v>A red square</v></rv></rvData>`)
	pkg.Add("xl/richData/richValueRel.xml", "application/vnd.ms-excel.richvaluerel+xml",
		`<richValueRels xmlns="http://schemas.microsoft.com/office/spreadsheetml/2022/richvaluerel" xmlns:r="`+ooxmltest.NSRel+`"><rel r:id="rId1"/></richValueRels>`)
	pkg.Rel("xl/richData/richValueRel.xml", ooxmltest.RelImage, "../media/image1.png")
	pkg.AddBytes("xl/media/image1.png", "image/png", pngBytes(t, 3, 2))
	return pkg
}
