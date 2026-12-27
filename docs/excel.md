# Excel workbooks

**Cells are given in the format they are displayed in, with every digit
they hold.** A cell holding 1234.5 with the format `#,##0.00` is
`1,234.50`, and one holding 1234.5678 is `1,234.5678`; 0.29536178 as
`0.00%` is `29.536178%`. `Options.Rounded` (`-rounded`) gives the numbers
as Excel shows them, `1,234.57` and `29.54%`, and the digits not shown are
then in the output only with `Options.Cells`. A chart's values, in every
format, follow the same rule. The number-format
engine (go-fast-core's `numfmt`) handles sections for negative numbers,
zero and text, conditions, thousands and scaling, percent, scientific and
engineering notation, fractions, durations, currency and literal text. With
`Options.Rounded` it
agrees with LibreOffice on a table of 7,392 pairs of a format and a value,
and on the cells of 446 real workbooks, apart from the differences
`bench/README.md` lists.

Besides the digits, four things are not as displayed, on purpose:

- **Dates and times are in ISO 8601** whatever the format: `2026-03-04`,
  `2026-03-04T14:30:00`, `14:30:00`. `03/04/2026` is two different days
  depending on where the file was made. What is written follows the value,
  so nothing it holds is lost: a cell formatted to show only the date still
  gives its time of day if it has one. Durations (`[h]:mm`) are not dates
  and are given in their format, with the seconds it leaves out where there
  are any.
- **General numbers keep all fifteen digits** a spreadsheet stores. Excel
  shows a number of twelve digits or more in scientific notation; an
  account number should not become `1.23457E+11`.
- **Padding is one space.** Formats can ask for blank space as wide as some
  character, or for a character repeated to fill the cell. Neither is
  reproduced, and the white space a format adds at the ends of a cell's
  text (the accounting formats' `_(@_)`) is not written (go-fast-core's
  `numfmt.Format.TextKept`).
- **A value its format displays as nothing is written out**, with the
  reason `hidden`, except zero: formats blank zeros as a matter of
  course.

**A cell's text is what the cell holds, white space at its ends
included**: `  au bord  ` is `"  au bord  "`, and a cell of white space
alone is a cell, as Excel counts it not blank. In an `.xlsx` the white
space at the ends of a text element (`t`) is the cell's where
`xml:space="preserve"` is in force there: on the element, or inherited
from its run, string, cell, row, `sheetData`, the worksheet or the
shared strings (`xml:space="default"` ends it). Elsewhere it is
dropped, as the Word reader drops a `w:t`'s. An `.xlsb`'s strings, which have no
such mark, and a SpreadsheetML 2003 workbook's `Data` are kept as
written, as is a formula's text result (`v`). An
error's code and a date stored as text (`t="e"`, `t="d"`) are values, not
text, and white space around them is not kept. Comments and the
messages and lists of drop-down lists are blocks or labels, with no white
space at their ends.

A formula gives its stored result. Formulas are not evaluated, and one
stored without a result shows nothing, reported as
`table.formula_no_value`; with `Options.Cells` its formula is kept (see
below).

**What a cell holds besides its text** is in `Table.Cells`, an entry for
each cell that has something:

- with `Options.Spans`, where the cell links to: an address, or `#` and a
  place in the workbook;
- with `Options.Cells`, its formula as Excel shows it, without `=` (a
  formula a range of cells shares is moved to each cell, as Excel moves
  it), and the type of its value (`number`, `date`, `bool`, `error`,
  `text`) with the value where the text does not show it in full: 0.333 in
  a cell showing `33%`, a date's serial number. Across the 30,144 formulas
  and 1,326 links of the corpus's workbooks, these agree with openpyxl's
  (`TestExcelCellDetailsAsOpenpyxl`); openpyxl leaves out spaces some
  shared formulas have, which are kept here. On a sheet of numbers there
  is an entry for every cell: `large.xlsx` takes about half as long again
  to read with `Cells`, and allocates three times as much.

A cell that shows nothing keeps its entry with `Options.Cells`: a
formula whose result is the empty string or that has none, a number its
format shows as nothing (a format that blanks zeros). Its text stays
empty. In a table, the entry is the table's. The cells outside every
table make tables among themselves, found as the others are (cut along
empty rows and columns), with no text and an entry for each cell, at
their place on the sheet. The tables of the cells that show something
keep their shape, the blocks the sheet has without `Options.Cells` stand
in the same order with it (a note stays where it is without it), and
without `Options.Cells` such a cell gives nothing. Such a cell counts as
a cell: for `Extractor.MaxCells` and the text budget, so a sheet cut off
by a limit holds fewer of its other cells with `Options.Cells` than
without, and for a hidden row or column, which declares it `hidden`.
Where a file gives a cell twice, once showing something, that one is
read and the other gives no entry. A table of such cells is not text of
the sheet: a sheet that holds nothing else says `part.no_text` with
`Options.Cells`, and has those tables, as it says it without; read a
band of rows at a time (`File.Rows`), its last band says it.

Markdown writes the links of cells; formulas and values are only in the
document, since a formula can hold text nobody sees on the sheet.

**What a workbook stores and shows on no sheet** is in a last part of
kind `stored`: its defined names (`Rate: 0.2`; a name
can stand for a text that appears nowhere else), the code of its Excel 4
macro sheets, one formula to a line, the code of its VBA project, the
records of pivot caches whose source is gone and the formulas of
calculated fields, and custom XML data (see
[What a file stores and shows nowhere](display.md#what-a-file-stores-and-shows-nowhere)).
It is read as data, never evaluated, and comes with the whole document,
not with a range of parts.

**Drop-down lists** (data validations of type list) are `note` blocks of
type `choices` at the cells they are for, with those cells in `loc.range`:
the values of a list written out in the file, one per line, or the
reference a list is taken from (`=$D$1:$D$3`, `=Lists!$A$1:$A$12`), since
those values are in the text of their cells. A list whose arrow the file
hides, or whose cells are all in hidden rows or columns, has the reason
`hidden`. Both the older kind and the newer kind kept in the sheet's
extension list are read. The 56 lists of the corpus's workbooks agree with
openpyxl's (`TestExcelDropDownListsAsOpenpyxl`); openpyxl does not read
the newer kind. Other kinds of validation offer nothing to choose from and
are not read.

**Order.** A sheet's blocks follow the cells they sit at, row by row and,
in a row, from left to right:
- a table at its first cell;
- a comment at its cell, and a drop-down list at the first cell it is for;
- a shape, picture or chart at the cell it is anchored to.

At one cell, a table comes first, then notes, then what floats over the
sheet.

A picture placed in a cell (Excel 365's rich values: the cell's `vm`,
`xl/metadata.xml`, `xl/richData`) is an `image` block at that cell, with
the alternative text the rich value has (with `ImagesNone`, that text as
a note at the cell, `attribute` `Text`); the cell keeps the value it
holds for older programs (`#VALUE!`).

A sheet's page headers and footers (`headerFooter`: odd, even and first
page) are `header` and `footer` blocks of its part, the headers before
its cells and the footers after them, which the renderers leave out
unless asked for, as a Word document's are. Their left, centre and right
sections are a tab apart; the fields Excel fills in are written as its
dialog names them (`&[Page]`, `&[Pages]`, `&[Date]`, `&[Time]`,
`&[File]`, `&[Tab]`, `&[Path]`, `&[Picture]`), and what sets how the text
looks (fonts, sizes, colours, bold) is left out, as go-fast-core's
`headercode` reads the code, the same for go-fast-msbin's `.xls` sheets.
Their text, and a sheet's name, are written as a cell's text is
(ECMA-376's `ST_Xstring`): `_x000D_` is a line end, which the header a
sensitivity label adds ends with, and `_x005F_` an underscore that would
otherwise start such an escape (`_x005F_x000D_` is the text `_x000D_`).
A name another program made that way for its own use (SharePoint's
`Information_x0020_Type` for a property) is not such a string and is
given as written.
An even page's where odd and even pages do not differ, and a first page's
where the first does not differ, are declared `hidden`.

The messages of a data validation (any kind, a list or a number range
or another) are `attribute` notes at the cells it is for: a note for each
of its input message's title and text and its error message's title and
text, the attribute's name (`promptTitle`, `prompt`, `errorTitle`,
`error`) in `attribute`, as go-fast-msbin gives a `.xls` file's. The
notes carry what the file declares for those cells: `hidden` where they
are all in hidden rows or columns, as the validation's drop-down list
is, and on a hidden sheet as every block of it.

A comment, a drop-down list or a validation's message on a cell of a table follows that table
directly instead, as a note in a cell follows its table in go-fast-core's
rules 8 and 9. The table's notes come in the order of their cells, and at
one cell comments come before lists.

A note on a cell outside every table stays at its cell. `loc.range` is
always the note's own cell or cells.

**Tables.** A table the workbook declares is one table block, with its
header row. The other cells are grouped into blocks separated by empty rows
and columns; those boundaries are a reading of the layout, so such tables
have `origin: inferred`. Every block of a worksheet's cells and of what is
drawn on it records its location on the sheet in `loc.range`; a page
header or footer, which stands at no cell, records the bytes of its
element (`oddHeader`, `firstFooter`) in the sheet's part instead
(`loc.path`, `loc.offset`, `loc.length`), as go-fast-odf gives the place
of an element. A table has a row for each row of its range: row *i* of a
table (from 0) is
the first row of its `loc.range` plus *i*, and so `Table.RowLocs` is left
empty for a workbook's tables (go-fast-msbin gives a `.xls` sheet's the
same way). An area whose cells are so scattered that the rectangle around
them is nearly all empty is written as one table per run of adjacent cells,
with `table.region_split`. A table is one block however large: nothing is
cut into pieces by size (go-fast is not a text splitter or chunker, as
go-fast-core's documentation says); what bounds it are the limits below, which
cut it off.

**Limits.** Besides the limits of `gofastcore.Options`, `Extractor.MaxCells`
bounds the cells kept from a workbook (20 million by default), and the text
of the cells is bounded by `Limits.MaxTextBytes`, counted each time it is
used: a long string that a million cells refer to is small in the file and
large in the result. A sheet that reaches a limit is cut off there, with
`limit.exceeded`: a table it reaches keeps the rows that fit, as one
block, and nothing after it continues; the warning says which row of the
block is its last (see "A table the limit ends in" in [Text, damage and bounds](text.md)).

A chart's table is not cells of the sheet: its `loc.range` is the cell the
chart is anchored to, and its role is `chart` (see
[Charts and SmartArt](formats.md#charts-and-smartart)). A chart sheet is a part with
no cells; its chart's blocks have no `loc.range`: their location is the
sheet's drawing part, which holds the chart's frame (`loc.path`).

**Pivot tables.** A pivot table is the cells it fills, written when it was
last laid out: they are read as one table, like a declared table, with the
pivot table's name and `role` `pivot`, its header rows those above its
first row of values. A pivot table that is laid out only when the file is
opened has no cells yet, and gives no table. A pivot table is drawn from a cache, the records of its
source kept in the workbook. Where the source is a range or table of the
workbook, the records repeat cells that are read and are not read again.
Where it is another workbook, a connection to a database, scenarios, or a
sheet or name the workbook no longer has, the records are data the file
holds and shows nowhere: they are a table in the stored part, with
`stored` `pivot_cache`, the names of the cache's fields
as its header row and a row for each record (or, for a cache that keeps no
records, the values each field takes, a column each). Over the corpus and
the soak set, every pivot table openpyxl finds whose region has cells is
such a table, and every cache whose source is gone is in the stored part
with its fields and its number of records (`TestPivotsAsOpenpyxl`,
`GOFAST_PIVOTS_SOAK=1` for the soak set).

A cache whose source is outside the file counts once in
`input.external_reference`, as a reference of the workbook as a whole:
another workbook, named by a relationship of the cache's definition
(`worksheetSource` or the `rangeSet`s of a consolidation, however many
they name), or a connection (`connectionId`) to a database, an OLAP
cube, a web page or a file. A connection to the workbook's own data
model, to a range of it, or to a query it holds (Power Query, whose data
source is `$Workbook$`) is in the file and does not count; what such a
query reads is the query's, which is not read. A connection the workbook
does not list counts, the cache saying its source is outside. Two caches
drawn from one connection count twice. The connections of a binary
workbook (`connections.bin`) are records that are not read: its caches
drawn from one count only where it lists no connections. A relationship outside the file that a cache's definition has
and nothing in it names counts once, as in every part read.

**Binary workbooks (`.xlsb`).** Excel's binary format is the package of an
`.xlsx` file whose workbook, sheets, shared strings, styles, comments and
tables are records ([MS-XLSB](https://learn.microsoft.com/en-us/openspecs/office_file_formats/ms-xlsb/)) in place of XML; its theme, drawings and
charts are XML as in `.xlsx`. The records are read into what the XML
gives, so formats, dates, tables, display reasons, limits and reading by
bands are the same code for both: the same workbook written both ways
gives the same document (`TestXlsbAsXlsx`). The source's `format` is
`xlsx`, its `mime` that of `.xlsb`.

Formulas in this format are compiled: tokens in reverse Polish order,
functions by number. They are turned back into the text Excel shows:
cells' formulas (with `Options.Cells`), defined names, drop-down lists,
the code of macro sheets and the calculated fields of pivot caches. That
includes references to a table's columns by name (`Sales[Amount]`,
`Sales[[#This Row],[Amount]]`, `Sales[#All]`), to other workbooks by the
number of their link (`[1]Rates!A1`, `'[1]Q 2'!A1`, `[1]!Tax`), the
functions of add-ins by the name the workbook lists, and the functions and
commands of Excel 4 macro sheets (`GET.CELL`, `ALERT`), whose names are
those of the specification's tables. A formula that still cannot be read
back is left out and counted in `input.unread_content` ("3 binary
formulas not read back"): wrong text would be worse than none. That is one through
a DDE or OLE link, or that names a table, column, sheet or name the
workbook does not have.

How this is checked:

- Each feature is written as a workbook in both formats, and the two
  documents are compared whole (`TestXlsbAsXlsx`, `TestXlsbFormulasAsXlsx`,
  `TestXlsbPivotsAsXlsx`).
- Over the binary workbooks of the soak set, every cell pyxlsb reads holds
  the same here (905 cells, `TestXlsbAgainstPyxlsb`).
- Every formula read back is the one LibreOffice writes when it saves the
  workbook as `.xlsx` (324 formulas, `TestXlsbFormulasAgainstLibreOffice`).
  The exception is one reference to a workbook whose path the file
  records as missing: `[1]ab!C1` here, `#REF!` in LibreOffice.
- LibreOffice reads the test workbook's references to other workbooks
  with the same text, and resolves each reference to a table's columns to
  the same table, rows and columns, though it writes them as ranges of its
  own (`TestXlsbFormulasAgainstLibreOfficeToo`).
- LibreOffice reads neither another workbook's names nor the functions of
  macro sheets, so those two are checked against the specification only.

The pivot tables of the three soak-set workbooks that have them have the
same names and places as in LibreOffice's `.xlsx`, except one that
LibreOffice lays out again. Their calculated fields have the same
formulas, except that LibreOffice quotes every field's name.

**Not read:** dialog sheets (counted in `input.unread_content`), and the
formulas of a pivot table's calculated items. Macro sheets and VBA
projects are reported as `input.active_content`, and their code is read
as text, never run.
