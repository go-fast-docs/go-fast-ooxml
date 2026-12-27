# What the file declares, and what it stores

## What the file declares

Everything a file holds is extracted. Where the file itself declares that
text is not shown, or that it is drawn with no ink, the block says so in
`Display` (JSON `display`), as go-fast-core defines it (its documentation, "What
the file declares"). This library reports declarations and nothing else:
it does not judge whether a reader could see the text, or whether it is
harmful, and a block with no reason says nothing about either. Threat
detection is outside this library.

| Reason | Meaning |
|---|---|
| `hidden` | The file switches the content off |
| `no_ink` | The file declares the text drawn with no paint |

A declaration is one switch or one value, found by following the file's
own inheritance (a style, a placeholder, a master). Nothing that needs two
values compared or a threshold is reported: not colour against what is
behind it, not text size, not a place off the page or slide, not a box too
small for its text, not a shape over the text, not conditional formatting.

What is reported, by format:

| Format | `hidden` | `no_ink` |
|---|---|---|
| Word | Hidden text (`w:vanish`, `w:specVanish`), on the run or through its character style, its paragraph's style or the document defaults; hidden text and a hidden paragraph style cancel, as in Word. A text box or picture anchored in hidden text (a footnote or comment whose reference is hidden is not: the run hides the reference, and the note is in a part of its own). Text a tracked change removed keeps its hidden runs in its note. A table row whose own `w:trPr` has `w:hidden`, by a region over the row; in a table written as text, its paragraph. A drawing whose `wp:docPr` is `hidden`; within a drawing, a legacy shape or group whose style says `visibility:hidden`, or a shape, group or picture whose `cNvPr` is `hidden`, with what it holds. A header or footer the document's own settings switch off: a first-page one where no section has a different first page, an even-page one where the document does not have different odd and even pages. (A header or footer part that no section names is used by nothing, and has no reason.) | A Word 2010 text fill (`w14:textFill`) of nothing, or fully transparent |
| Excel | A hidden or very hidden sheet: the part and all its blocks. Hidden rows and columns, filtered rows among them. A value its number format displays as nothing (`;;;`), other than zero. A shape or picture marked hidden; the hidden stand-in Excel writes for a form control kept in the legacy drawing is not one. A drop-down list whose arrow is hidden or whose cells are all hidden. The series a chart's filter leaves out | Shape text with no fill, or a fill of zero opacity |
| Visio | A shape's text it hides (`HideText`), its own or its master's. A shape on layers that are all switched off (`Visible` 0); a shape also on a layer that is shown is shown, and a layer that is only not printed says nothing | Text fully transparent (`ColorTrans` 1) |
| PowerPoint | A hidden slide (`show="0"`): the part and all its blocks, its notes included. A shape or group marked hidden. Text in a table cell that a merged cell covers. A notes or handout header or footer the master switches off (`p:hf`). What the layout and master put on a slide that switches it off (`showMasterSp="0"` on the slide, or on its layout for the master's). The series a chart's filter leaves out | Text with no fill and no outline, or a fill of zero opacity, through the run, its level, the placeholders it takes after, the master's styles and the presentation's defaults |

Where only part of a paragraph has a reason, a span over that part carries
it; in a table, regions of cells do (`table.display`). In Excel, cells
side by side with the same reasons are one region, and regions of the
same columns and reasons one under another are joined; hidden rows one
under another are one region, and so are hidden columns side by side, so
a hidden column is one entry however long it is. In Visio, invisible rows
one under another are one region. In Word and PowerPoint, each cell with
a reason is a region of its own, and so is each hidden Word row. A
part's reason (a hidden sheet or slide) is on all of its blocks.
`RenderOptions.ExcludeDisplay` leaves the text with the reasons named out
of rendered output; by default it is in.

Characters that display as nothing (Unicode tag characters, bidirectional
controls, zero-width characters, variation selectors) are kept in the text
as the file has them, with no reason.

Content shown on no page but extracted by design has its own place in the
model, and no reason for that: document properties, alternative text of
pictures, comments, speaker's notes, the values of drop-down lists, field
codes, and what the file stores (see [below](#what-a-file-stores-and-shows-nowhere)). Formulas, with
`Options.Cells`, are in `Table.Cells`, apart from what cells show.

**Not extracted at all:** in Excel, the records of a pivot cache whose
source is in the workbook (they repeat its cells), and the formulas of a
pivot table's calculated items; in
PowerPoint, the tags that add-ins store on slides and shapes, counted
there too; attribute values of custom XML data.

## What a file stores and shows nowhere

A file can keep text that nobody who opens it sees. All of it is read as
data, never run or followed, and bounded by the limits. What belongs to
the file as a whole is in a last part of kind `stored`, which comes with
the whole document, not with a range of parts; each block says what it
is in `stored`. Word's field codes stay where their fields are, in the
body or a header or footer, marked `stored` all the same. The renderers
leave out the stored part, and every block marked `stored` wherever it is,
unless `RenderOptions.Stored` is set, or `RenderOptions.StoredKinds` names
its kind; a consumer can keep stored data from a model, or review it, by
its kind.

Being stored says where the text comes from. It sets no display reason:
the file declares nothing about the display of such data, and its length
is not judged.

| `stored` | What |
|---|---|
| `master` | With `Options.UnusedMasters`: what a PowerPoint layout or master no slide uses has of its own, its text, pictures and tables, with its name in `name` (see PowerPoint) |
| `macro` | What an action that starts a program, opens a file or runs a macro does, a `code` block with no language: where the action is, a PowerPoint master's or layout's on every slide that shows its shape (see PowerPoint); in the stored part for a layout's or master's placeholder, which no slide shows, and, with `Options.UnusedMasters`, for a layout or master no slide uses. The code of a VBA project, in all four formats: a `code` block for each module, `Language` `vba`, `name` the module's. Decompressed as [MS-OVBA] describes, and decoded from the project's code page by go-fast-core's `charset`: the Windows code pages 874, 932, 936, 949, 950 and 1250 to 1258, Mac Roman and the other code pages it knows (ISO 8859, KOI8, EUC-JP, GB 18030, UTF-8 and more), as the WHATWG Encoding Standard decodes them. A character a code page does not define, or text in a code page not known, is U+FFFD, counted by `text.unmapped_glyphs`. A project whose compound file is damaged in a way that can be read past is read, with an `input.repaired` warning. All 246 modules of the corpus and the soak set are the same as olevba's (`TestMacrosAsOlevba`, `GOFAST_MACROS_SOAK=1` for the soak set). In Excel also the formulas of Excel 4 macro sheets, `language` `excel4` |
| `custom_xml` | Custom XML data with text, in all four formats: a block for each part, a line for each element with text of its own (`Abstract: …`). Attribute values are not read. Data a content control is bound to is also in the body, where the control shows it |
| `custom_property` | The custom properties of the document (`docProps/custom.xml`, `o:CustomDocumentProperties` in 2003's XML formats), in all four formats: a block for each, `name: value`, with the name as written in `name`, in the order of the file; at most 256, names to 4 KiB and values to 64 KiB, with `limit.exceeded` on the stored part past that. As go-fast-core asks of every library; before v0.8.0 they were in `Metadata.Extra` (`custom.<name>`) |
| `document_variable` | Word's document variables, `name: value` |
| `building_block` | The building blocks of a Word document's glossary (`w:glossaryDocument`), which a document or template keeps for its author to insert and does not show in its body: AutoText, cover pages, headers and footers, text boxes, the text a content control shows while it is empty. Each is read as the body is, with the glossary's own styles and numbering, into blocks (paragraphs, lists, tables, pictures, notes) marked `building_block`, with the building block's name in `name` and its gallery in `gallery` (`placeholder`, `coverPg`, `autoTxt`, `hdrs`, `ftrs`, `txtBox`, `docParts` and the others, as Word names them); a block with stored data of its own (a field's code) keeps its kind. A building block with no text gives nothing. Andrew's decision: they are content. What they hold that is counted (pictures outside the file, DDE fields) is counted with the rest of the document |
| `defined_name` | Excel's defined names |
| `shape_data` | The data of a Visio shape, as a table after its text in its page (see [Visio drawings](visio.md)) |
| `linked_data` | A Visio data recordset: a copy the drawing keeps of the outside data it links to, as a table in the stored part |
| `pivot_cache` | The records of an Excel pivot cache whose source is gone, as a table, and the formulas of calculated fields (`Margin: =Sales*0.1`) |
| `field_code` | Every code of a Word field: a `note` of type `field` after the paragraph its field ends in (see below) |
| `after_end` | Data appended after the end of the zip archive, where Office stops reading: its text, if it is text (UTF-8), up to 1 MiB. The stored part also carries `input.trailing_data`, which says how many bytes follow the end, whatever they are |

A block of the stored part records where its data is in the file, in
`loc.path` and, where it is one element, `loc.offset` and `loc.length`: a
defined name the bytes of its `definedName` in the workbook's part (a
binary workbook's, the part alone), a custom property those of its
`property` in `docProps/custom.xml`, a document variable those of its
`w:docVar` in Word's settings part; custom XML data its part, a VBA
module the project's part (`vbaProject.bin`, a compound file the module
is a stream of), an Excel 4 macro sheet its part. In a Flat OPC file the
bytes of an element are given as every block's are there (see
[Flat OPC](saved-as-xml.md#flat-opc)), and a block whose location would be a whole part
has none; in 2003's XML formats, whose parts are made in memory, these
blocks have no location.

**Field codes** in Word are the instructions of fields, whose results are
the text: a page number (`PAGE`), a cross-reference, a table of contents,
a merge field, an index entry (`XE "…"`), the branches of `IF`, a citation
tool's data (`ADDIN`). The result is text where the field is. The code is
never shown, and every code is kept, whatever the field: a `note` block of
type `field` after the paragraph its field ends in, marked `stored`
`field_code`, so that rendered text has the results and not the codes
unless `RenderOptions.Stored` is set. A code has no display reason of its
own; one in a header or footer the document switches off takes the
header's or footer's. A field in another's code is written into that code
in braces, as Word shows it (`IF { MERGEFIELD Title } = "Dr" …`), and its
result, which nothing shows, is not text. An equation field (`EQ`) and a
macro button (`MACROBUTTON`) show their codes' text.

A `SYMBOL` field whose result holds no text, as Word writes one (an
empty result between its separator and its end mark, no separator at
all, or an empty `w:fldSimple`), gives its character in the text where
the field stands, as go-fast-rtf gives it, with the formatting, the
display reasons and the link of the run its end mark is in (a
`w:fldSimple`, which has no run of its own, with none). The code is
decimal, or hexadecimal after `0x`. With `\f "font"` naming Symbol,
Wingdings, Wingdings 2, Wingdings 3 or Webdings, the character is the one
the font draws for the code (go-fast-core's `symbol`; a code of 0x20 to
0xFF, or of 0xF020 to 0xF0FF by its low byte), U+FFFD with
`text.unmapped_glyphs` where the font has none; otherwise with `\u` it
is the Unicode character of that code point, with `\j` the character of
the code in code page 932 (one byte or two), and with `\a` or none of
these the character of the byte in windows-1252 (a font `\f` names that
is not one of the five is not looked at). A `.docx` states no code page
for its document, as an RTF file's `\ansicpg` does, and Word's ANSI code
page for the western languages is windows-1252: that is the one
difference from go-fast-rtf, which reads the byte in the file's code
page. `\h` and `\s` say nothing of the character. A field with no code
that can be read, or with a code that is not a byte where a byte is
asked for, gives no character; half of a surrogate pair with `\u` is
U+FFFD, counted in `text.unmapped_glyphs` with the symbol fonts' codes; a
byte windows-1252 leaves undefined (0x81, 0x8D, 0x8F, 0x90, 0x9D) is the
control character of that number, as go-fast-core's `charset` decodes
it, and is then read as every code point from U+0080 to U+009F in text
is: written as U+FFFD and counted in `text.c1_read_as_windows_1252`. A result that holds
text stays as it is, whatever the instruction says, and the instruction
is kept as its note either way. A field in another's code shows nothing.

A field that refers outside the document or runs something is counted
by its type, the first word of its code, whatever its case, read by
go-fast-core's `fieldcode` as go-fast-rtf and go-fast-msbin read it in
`.rtf` and `.doc` files: the word ends at white space, at a backslash (a
switch) or at a quote (an argument), so `INCLUDETEXT"a.docx"` is an
`INCLUDETEXT` field, and a first word in quotes is the text between
them. A `.docx` stores no number for the type, as a `.doc` does, so the
word alone says it. An `INCLUDEPICTURE`,
`INCLUDETEXT`, `INCLUDE`, `LINK` or `IMPORT` field, a `DATABASE` field
(the result of a query of a database or another data source) and an
`RD` field (a file a table of contents or an index takes in) are
`input.external_reference`, and a `DDE` or `DDEAUTO` field is
`input.active_content`, severity info ("1 DDE field, which asks another
program for data; none of it is run"). A `MACROBUTTON` field, which runs
a macro when clicked, is `input.active_content` too, as go-fast-odf
counts a `text:execute-macro` field ("1 field that runs a macro; none of
it is run"); its code, which names the macro, is its note. A `HYPERLINK`
field whose address is `javascript:` or `vbscript:` runs a script when
followed: it is `input.active_content` as well, read by go-fast-core's
`fieldcode.ScriptLink` and counted as go-fast-html counts such a link ("1
address that runs a script (javascript:, vbscript:); none of it is run");
its code is its note, and the address the link's. A `PRINT` field,
which sends its code (printer escape codes, or PostScript with `\p`,
which the printer runs) to the printer when the document is printed, is
`input.active_content` too ("1 field that sends code to the printer;
none of it is run"); its code is its note. A `CONTROL` field shows an
ActiveX control, which is counted by its part (below), not again by the
field. Fields are counted in the body,
headers, footers, footnotes, endnotes and comments, a field in another's
code too. A linked picture that is the result of an `INCLUDEPICTURE`
field, and a `LINK` field whose object is itself a linked object, are
one place, counted once. Nothing is fetched or run.

A link to an address that runs a script (`javascript:` or `vbscript:`,
whatever its case, after any leading spaces: go-fast-core's
`fieldcode.ScriptAddress`) is `input.active_content` in each of the four
formats, counted as a `HYPERLINK` field to one is: a Word `w:hyperlink`,
a PowerPoint link of a shape or of text (`a:hlinkClick`,
`a:hlinkMouseOver`), an Excel cell's hyperlink or a link of a shape of a
sheet's drawing, each once for its relationship in the parts read,
however many elements name it; a Visio shape's link, each row of its
`Hyperlink` section, its own or its master's, once for each shape. The
address is the link's, as for any other. Nothing is followed.

An ActiveX control (a part of the package's `word/activeX`,
`ppt/activeX` or `xl/activeX` folder, of content type
`application/vnd.ms-office.activeX+xml`) is `input.active_content`,
counted once for each part as go-fast-rtf counts `\objocx` and
go-fast-msbin the object of one ("2 ActiveX controls; none of it is
run"): its code is not in the file, the program it names runs it. The
binary of its state that the part names (`activeXControlBinary`), if it
has one, is handed to `Options.Child` as an embedded file, unwrapped as
an OLE object is, as go-fast-rtf hands on the control's object; one
whose state is in the part (`persistPropertyBag`) has none.
