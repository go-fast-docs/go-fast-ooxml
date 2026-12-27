# Office files saved as XML

## Flat OPC

Word and PowerPoint can save a document as one XML file in place of a zip
archive ("Word XML Document", "PowerPoint XML Presentation"): Flat OPC,
whose root is `pkg:package` in the namespace
`http://schemas.microsoft.com/office/2006/xmlPackage`. Each part of the
package is an element stating its name and content type, with its XML
inline or its bytes in base64. Such a file is read as the package it
stands for, by the same readers, and gives the same document: its
`format` and `mime` are those of the package (`docx`, `xlsx` or `pptx`),
and `metadata.extra["packaging"]` is `flat_opc`. Every file of the corpus
and of the soak set written as Flat OPC gives the document the file
gives (`TestFlatOPCReadsAsItsPackage`, 6,502 files; the others are refused,
or read by a recovery path, as packages).

A part's XML is read where it is in the file, with the namespaces
declared around it; a binary part is decoded as it is read, and counts
against `Limits.MaxDecodedBytes` as a decompressed part does. One pass
over the file finds the parts, reading only the package's own elements
and skipping over the parts' content, so a part whose XML is malformed
fails as that part, as in an archive. A file cut short is read up to the
last complete part, with an `input.repaired` warning saying where it
breaks off. A file in UTF-16 or a single-byte encoding is converted to
UTF-8 in memory first (Office writes UTF-8). A document type declaration
is passed over, as in every part: nothing it declares is read.

## SpreadsheetML 2003

Excel 2002 and 2003 saved workbooks as "XML Spreadsheet 2003": one XML
file whose root is `Workbook` in the namespace
`urn:schemas-microsoft-com:office:spreadsheet`. It is a schema of its own,
older than `.xlsx`, but what it says of cells is what `.xlsx` says, and it
is read into the same sheets by the same code: number formats, dates in
ISO 8601, cell types, merged cells, hidden rows, columns and sheets,
comments, links (with `Options.Spans`), drop-down lists, defined names
(in the stored part), sparse regions as tables of one row
(`table.region_split`), limits, `File.Sheets` and
`File.Rows`. Its `format` is `spreadsheetml` and its `mime`
`application/vnd.ms-spreadsheetml`. Every workbook of the corpus written as
SpreadsheetML 2003 by the test harness shows the cells, merged ranges and
hidden rows and columns its `.xlsx` shows (`TestSpreadsheetMLReadsAsXlsx`,
1,776 workbooks; the others are refused or read past damage as `.xlsx`).
The 37 SpreadsheetML files in LibreOffice's, PhpSpreadsheet's and Tika's
test suites are read (one, malformed on purpose, up to where it breaks
off).

What the format does differently, and how it is read:

- **Positions.** Rows and cells follow one another; `ss:Index` (from 1)
  jumps ahead, and `ss:Span` repeats a row or column. A cell with no index
  comes after the cell before it, past the cells merged with it or with a
  cell above.
- **Styles** are named (`ss:StyleID`) and inherit through `ss:Parent`. A
  cell with none has its row's, then its column's, then the style named
  `Default`. Number formats are format codes, or the names Excel gives
  its built-in formats there ("General Number", "General Date", "Long
  Date", "Medium Date", "Short Date", "Long Time", "Medium Time", "Short
  Time", "Currency", "Euro Currency", "Fixed", "Standard", "Percent",
  "Scientific", "Yes/No", "True/False", "On/Off"), which are those of
  Visual Basic's `Format` function. A date's format decides only whether
  a date, a time or both are shown, since dates are given in ISO 8601.
- **Dates** are written as dates (`ss:Type="DateTime"`) and read into the
  serial numbers `.xlsx` holds, in the workbook's date system (1900, with
  Excel's 29 February 1900, or 1904). A date whose style is General is
  shown as a date and time.
- **Merged cells** are the extra cells a cell covers: `ss:MergeAcross`,
  `ss:MergeDown`.
- **Formulas** are in R1C1 notation (`=R[-1]C+1`); with `Options.Cells`
  they are given in A1 notation (`=B4+1`), as are defined names and the
  cells a drop-down list is for.
- **Comments** are inside their cells (`Comment`), links are a cell's
  `ss:HRef`. Rich text is HTML inside `ss:Data`; its text is read, and
  its formatting is not.
- The format holds no pictures, charts or shapes.

The file is indexed once, as Flat OPC is (`internal/xmlindex`): its
worksheets, styles, names and properties are elements, each read as a
part, so a worksheet whose XML is malformed fails alone, and a file cut
short gives the sheets complete before the cut, with an `input.repaired`
warning. Document properties come from `o:DocumentProperties`, under the
keys the `.xlsx` properties use, and its custom properties from
`o:CustomDocumentProperties`, into the stored part as `.xlsx`'s are.

Files of this format written by programs other than Office declare many
encodings. The scanner, go-fast-core's `xmlscan`, reads every encoding of
the WHATWG Encoding Standard but `replacement`, by any of its names, and the code page names
`cp874`, `cp932`, `cp936`, `cp949`, `cp950` and `cp10000`, in every
format; as in that standard, ISO 8859-1 is read as Windows-1252.

## WordprocessingML 2003

Word 2003 saved documents as "XML Document": one XML file whose root is
`w:wordDocument` in the namespace
`http://schemas.microsoft.com/office/word/2003/wordml`. It is the direct
ancestor of the WordprocessingML of `.docx`, and is read by translating it
into the parts of the `.docx` it corresponds to, which the Word reader
then reads as any other (`internal/wordml`): headings from styles and
their `basedOn` chains, lists with their computed labels, tables with
merged cells, footnotes and endnotes, comments, tracked changes (text
given with insertions accepted, deletions as notes), headers and footers,
links, fields, hidden text, pictures. Its `format` is `wordml` and its
`mime` `application/vnd.ms-wordml`.

What is translated:

- Names 2003 hyphenates are camel-cased (`sz-cs` is `szCs`, `line-rule`
  `lineRule`, `h-ansi` `hAnsi`); `fareast` is `eastAsia`, `vmerge`
  `vMerge`.
- Styles (`w:styles`), lists (`w:lists`) and settings (`w:docPr`) are in
  the document; they become their parts. A paragraph's `w:listPr`
  (`w:ilvl`, `w:ilfo`) is `w:numPr`; `w:listDef` and `w:list` are
  `w:abstractNum` and `w:num`; a level's number format is a number
  (`w:nfc`), translated into its name by go-fast-core
  (`numbering.FormatOfCode`, as go-fast-msbin and go-fast-rtf translate
  theirs): the name `w:numFmt` has for the code ([MS-OSHARED] 2.2.1.3,
  MSONFC: 0 to 59, and 255 for none), so that 9 is `chicago`, 18
  `decimalEnclosedCircle` and 45 `hebrew1`, and a code the table does
  not have is `nfc` and the code (`nfc60`), a name that is not known,
  flagged as above and never passed off as decimal. A value that is no
  number is `nfc` and the value as written (`nfcx`), flagged the same
  way; an empty one is decimal, as a level with no `w:nfc` is.
- Footnotes, endnotes and comments are written where they are cited;
  they go into their parts, with a reference where they were. Headers and
  footers are written in their section's `w:sectPr`; they become parts the
  section names (`odd` is `default`).
- Revisions, comments and bookmarks are `aml:annotation` elements:
  `Word.Insertion` is `w:ins`, `Word.Deletion` `w:del`, `Word.Comment` a
  comment with `Word.Comment.Start` and `.End` around its range,
  `Word.Bookmark.Start` and `.End` a bookmark. Formatting changes are left
  out.
- Links are `w:hlink`, with the address in `w:dest` and a place in the
  document in `w:bookmark`.
- Pictures are VML whose `v:imagedata` names a `w:binData`, the picture in
  base64, by a `wordml://` name; each becomes a media part, counted
  against `Limits.MaxDecodedBytes`.
- The VBA project is `w:docSuppData/w:binData` named `editdata.mso`, in
  base64: an ActiveMime container that holds, compressed, the compound
  file a `.docm` keeps as `word/vbaProject.bin`. It becomes that part, and
  its modules' code is read into the stored part as a `.docm`'s is. One
  that is not such a container, or whose compound file cannot be found,
  is counted in `input.active_content` and `input.unread_content` ("VBA
  project (macros) not read").
- `wx:sect` and `wx:sub-section`, which only group, are left out around
  what they hold, as are smart tags and other elements of namespaces the
  format does not define; Word's hints (`wx:`) are dropped.

Word 2003 has no charts or equations of its own kind: it saves a picture
of each, which is read as a picture. Tika's test suite has one document
saved both ways, as Word 2003 XML and as Flat OPC from a later Word; the
two give the same blocks but for those pictures, a move that 2003 records
as an insertion and a deletion, and two citation fields and the
bibliography's sources, which the 2003 file does not hold. LibreOffice
was asked to write 200 corpus documents as Word 2003 XML and wrote 189;
their words agree with their `.docx` documents' at 0.75 on average, and
each difference looked at (the documents that differ most, and those
whose headings differ) came from what LibreOffice's writing lost or
changed: the text of text boxes, tables and content controls, tabs,
charts and equations
written as objects, and heading styles under LibreOffice's own names with
no outline level.

A body whose XML is malformed, or that a cut file breaks off in, is read
up to that place, with an `input.repaired` warning.

The root element decides: XML of any other kind is refused with
`ErrUnsupported`, its root named in the message, so that XML sent here by
mistake is seen to be. Office's `<?mso-application?>` instruction is not
needed, and not trusted.
