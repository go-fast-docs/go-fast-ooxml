# Text, damage and bounds

How text is read in every format, and what is said of what is damaged, cut or not read.

- **Symbol fonts are translated.** Text in Symbol, Wingdings, Wingdings 2,
  Wingdings 3 or Webdings is codes of the font, not letters: "ü" in
  Wingdings is a check mark. It is written as the characters Unicode gives
  those symbols, in all three formats, whether the font is set on the run,
  its style or the cell, and for bullets. A code Unicode has no character
  for (the Windows logo) is U+FFFD, and the part says how many with
  `text.unmapped_glyphs`.
- **A character reference to no character** XML allows (`&#0;`, a
  surrogate, a number past U+10FFFF) is read as U+FFFD, in every format,
  and the document says how many with `text.unmapped_glyphs`. Every
  reference in the XML read is counted, also one in markup whose text
  does not reach the output; a part read twice is counted once.
- **A byte that is not part of a UTF-8 character,** in XML in UTF-8, is
  read as U+FFFD, one for each byte, in every format, and the document
  says how many with `text.unmapped_glyphs`: "N byte sequences are not
  valid UTF-8 and are read as U+FFFD". The bytes counted are those of the
  text and of the attribute values read, and of the names of elements,
  attributes and processing instructions, in all the markup read, also
  markup whose text does not reach the output; a name is counted once,
  an element's at its start tag, and a part read twice is counted once.
- **A file cut short** has lost the directory at the end of its archive.
  Its members are then found by their own headers, as far as they go: a
  file that lost only its directory gives the whole document, one cut
  inside its body gives the body up to there. The document carries
  `input.repaired`, which says how many members were found and which one
  breaks off. Where too little is left to tell what the file is, the
  error is `ErrMalformed`. The recovery is go-fast-core's `ziprecover`,
  shared by every go-fast library that reads zip archives, so a cut file
  is read the same way and reported in the same words in each.
- **A date of the document properties that is not a date that can be
  read** (`dcterms:created` or `dcterms:modified` not in the W3CDTF form;
  in Office 2003's XML formats `o:Created` or `o:LastSaved`) is kept as
  written in `Metadata.Extra`, under `created` or `modified`, and
  `Metadata.Created` or `Modified` stays empty. The document says so
  with `input.repaired`, severity info: "the dcterms:created of the core
  properties is not a date that can be read; it is kept as written in
  Metadata.Extra["created"]", as go-fast-pdf and go-fast-odf say it of
  theirs. When the document was last printed (`cp:lastPrinted`;
  `o:LastPrinted` in Office 2003's XML formats) is in
  `Metadata.Extra["printed"]`, go-fast-rtf's key for it, as the file
  writes it (`2026-03-01T09:21:44Z`); one that is not a date that can be
  read is there as written too, with the same warning. The core
  properties' `dc:identifier` is in `Metadata.Extra["identifier"]`,
  go-fast-html's key for an e-book's; their `cp:version` is not read.
- **A document holds at most `Limits.MaxTextBytes` of text**, by default
  256 MiB and 8 times the size of the file, counted as often as it occurs and together with the files
  embedded in it. A small file can say a long text many times (one string
  that every cell refers to); the part that reaches the limit is cut off
  there with `limit.exceeded`. Every block counts 128 bytes besides its
  text, every row of a table 48, every cell of a table 16, empty or not,
  and every cell's detail (`Table.Cells`) 24 besides its strings (core's
  `BlockCost`, `RowCost`, `CellCost` and `DetailCost`): a file decides
  how many there are as freely as how long a string is. **A table the
  limit ends in keeps the rows read whole.** A table's room is taken
  row by row as its rows are read (a table read whole has taken 128
  bytes, 48 for each row and 16 for each cell of its grid, besides its
  text). In a Word document and on a slide the row being read when the
  limit is reached is left out, a row being whole or not there at
  all, and the table is given with the rows before it; the warning says
  after which row, in go-fast-xml's words: "the limit on text
  (Limits.MaxTextBytes) was reached; the table is cut off after its row
  21; the document is cut off there" (on a slide "...; the slide is cut
  off there"). N counts the rows of the block, header rows with them. A
  table with no row before that one gives no block, and the warning
  names no table. A Word table that is cut records as its location its
  element as far as the last row kept (from `<w:tbl>` to that row's
  `</w:tr>`): the bytes that were read into it. A table in a cell of
  another table is that cell's text, so it is the outer table that is
  cut, before the row of that cell. A sheet's rows are read before its
  tables are made, so a sheet says one of two things, or both. Of a
  table that lost rows it had read, for which there was no room: "the
  table is cut off after its row 99; the sheet is cut off there". Of a
  table that has every row read, the last of them the last row read
  before reading stopped at the limit, where the reader does not know
  whether the table goes on: "reading stopped inside a table, which has
  its rows up to row 100; rows after it, if the file has any, are not
  read; the sheet is cut off there". Several tables of one kind are
  named together, at most eight: "reading stopped inside 2 tables, which
  have their rows up to rows 100, 100, in the order of their blocks;
  rows after those, if the file has any, are not read; the sheet is cut
  off there". While a sheet's rows are read, a row is counted as a row
  of one table (48 bytes once): which cells make which tables is known
  only when the rows are read. Where a row's cells make several tables
  (tables side by side), each takes its 48 bytes for the row when it is
  made, and the rows read can be more than the limit has room for: the
  tables are made one after another within the limit, in the order in
  which they are given (by their first cells, from the top of the sheet,
  then from the left), one made while there is room keeps every row
  read, the one there is no more room for is cut off, and any after it
  is left out, so what a limit leaves of a sheet's tables is their
  beginning, with no hole in it, and where a sheet is cut off no later
  sheet takes the room that is left ("the table is cut
  off after its row 82; reading stopped inside a table, which has its
  rows up to row 113; ..."). go-fast-xml ends these sentences with the
  bytes of input left unread; this library counts no such figure (a
  sheet's rows are all read before its tables are made) and ends them
  with what is cut off, as it did. A chart's table is taken row by row
  too, after its block with its name and the ranges of its columns, and
  one that is cut keeps the rows that fit. A chart's table, the building
  blocks of the stored part and a Visio page keep their own sentences.
  The targets of links count as text does,
  each time a link is written: one address may be linked to any number of
  times. An address is kept whole up to 8 KiB. The other limits are in
  [`SECURITY.md`](../SECURITY.md).
- **What a fixed bound leaves out is said.** Besides the limits a caller
  sets, the reader keeps to fixed bounds, far beyond what Office writes:
  16,384 columns of a slide's table, 64 KiB of a field code, 16,384
  defined names, 1,024 series of a chart (the list is in `SECURITY.md`).
  A file that goes past one keeps what fits, and the part says what was
  left out with `limit.exceeded`, severity error, once for each bound,
  with how many: "table cells past column 16384 were not read (3 cells)",
  and for text cut short, how many bytes: "(2 names, 90 bytes left out)".
  Names and labels that reach the output (authors, names of sheets and
  shapes, a cell's stored value) are kept to 4 KiB and said the same
  way. The 4 KiB, and an address's 8 KiB, bound the name as it is
  written (go-fast-core's `clean.Label` and `clean.Address`), and the
  bytes left out are counted as written too: a code point from U+0080
  to U+009F, two bytes in the file, is written as a character of three,
  so a name of 1,400 of them (2,800 bytes read, 4,200 written) is cut,
  with 105 bytes left out; and a name whose bytes past the bound are
  only control characters that cleaning removes is not cut, and nothing
  is said of it. The bounds on a document property's value (64 KiB), a
  field code (64 KiB), a formula (32 KiB) and a list label (64 bytes)
  hold for the text given too: text within its bound as read and past
  it as written is cut there, at the start of a character, and counted
  as cut. What belongs to no part (sheets past the 65,536th, links to other
  workbooks, document properties) is said on the document.
  `limit.exceeded` is the only code for a cut, so its absence means
  nothing was cut. What the XML scanner's own bounds cut (attributes past
  the 1,024th of one tag, values, names and namespace declarations cut,
  elements nested too deep, and tags, processing instructions, document
  type declarations and references longer than 16 MiB) is said on the
  document with go-fast-core's words, each with its number ("bounds of
  the XML scanner reached: 76 attributes past the most kept of one tag
  not read", "1 tag longer than the token limit cut"). In every part (a
  Word document's, a sheet, shared strings, comments, a drawing, a slide,
  notes, a layout or master, a chart, a diagram, a Visio page,
  WordprocessingML 2003), elements nested deeper than 512 are read as
  any other, their end tags counted and not matched to their start tags,
  and their number is in that warning ("43474 elements nested too deep
  read without their end tags matched to their start tags"); their text
  is read where the reader's own bounds do not cut it. What is nested
  too deep inside an element the reader passes over (the properties of
  a table, a part of a sheet it does not read) is not counted, as none
  of it is given and so nothing of it is cut (go-fast-core v0.8.0). The Word
  reader reads tables and text boxes inside one another as such to 64
  deep, rubies and alternate content to 64 and the elements of an
  equation inside 511 of its elements, and reads what is nested deeper
  without the structure around it, each said in `limit.exceeded` on the
  body with its count: a paragraph in tables past 64 is a line of the
  cell around them, one in text boxes past 64 a paragraph of plain text,
  a ruby past 64 the text of its runs, alternate content past 64 by
  every choice it holds and none of its fallbacks, an element of an
  equation inside 512 or more of its elements, with all it holds, the
  text of its runs. The PowerPoint reader reads groups and alternate
  content that start within 512 elements of a slide, notes page, layout
  or master as such, and those that start deeper without recursion, said
  in `limit.exceeded` on the part with their count: the shapes in them
  placed as the group around them places its own, without the
  transforms of the groups in them, the actions of those groups given
  before their shapes, and of alternate content every choice read and
  none of its fallbacks. The Visio reader reads groups to 64 deep as
  such, and the shapes in groups nested deeper without recursion, as
  shapes of the group 64 deep, said in `limit.exceeded` with their
  count: placed as that group places its own shapes,
  without the transforms of the groups in it; each still takes after the
  shape of its own master, and a comment on a group in it follows the
  shapes the group holds. WordprocessingML 2003 is translated without
  recursion, however deep it nests. Neither the stack nor the memory the
  readers take grows with the depth, but for a file of one XML (Flat
  OPC, SpreadsheetML and WordprocessingML 2003): it is indexed first
  (`internal/xmlindex`), which keeps the names of the elements open in
  what it passes over, and the translation of WordprocessingML 2003
  keeps those of the elements it copies that are open. Both keep elements
  of one name open inside one another as one name and a count; elements
  whose names alternate take some bytes each.
  A tag longer than 16 MiB (an attribute value that long) keeps its
  element's name and the attributes that fit, the rest of the tag passed
  over, and the element, what it holds and the rest of the part are read
  on. A reference that long is kept as written; a processing instruction
  or document type declaration that long is passed over, as the reader
  passes over one that fits.
- **A document type declaration is passed over: nothing it declares is
  read.** No entity is expanded but the five of XML, and nothing it names
  outside the file is fetched; a reference to an entity it declares is
  kept as written. go-fast-core's scanner stops at the first one, before
  the root element, if it declares anything (an internal subset): the
  part is then read again from its start, with the scanner giving comments,
  processing instructions and the declaration as tokens, which the
  readers pass over, so that the part is read whole. One out of place,
  inside the root element or after another, the scanner passes over
  where it is, and the part is read on. The document says so with `input.repaired` (severity warning), in
  go-fast-core's words: "1 document type declaration with an internal
  subset passed over: nothing it declares is read, so a reference to an
  entity it declares is kept as written and counted as one to an entity
  not declared", each part's declarations counted once. A file that is
  one XML file (Flat OPC, SpreadsheetML and WordprocessingML 2003) is read
  the same way. Up to v0.14.0 such a part was lost and such a file
  refused.
- **One warning for each shared code on a document**, as go-fast-core
  asks: `input.active_content` names every kind the file holds in core's
  words (`ActiveContentMessage`): "12 actions that start a program, open
  a file or run a macro, 1 VBA project (macros) (read as text into the
  stored part); none of it is run". The kinds are go-fast-msbin's: VBA
  project (macros), DDE field, action (of a slide, or of a drawing in
  Word or Excel), action named by other than text, macro sheet (Excel
  4.0 macros), address that runs a script (a Word `HYPERLINK` field, or
  a link of any of the four formats, to a `javascript:` or `vbscript:`
  address), field that sends code to the printer (a Word `PRINT`
  field), ActiveX control (go-fast-rtf's kind for `\objocx`); and
  go-fast-odf's field that runs a macro (a Word form field's entry or
  exit macros, or a Word `MACROBUTTON` field). What each runs is read
  as text: a VBA project's code and a macro sheet's formulas into the
  stored part, a DDE, `MACROBUTTON` or `PRINT` field's code as its
  field's note, a form field's macros on its note, a script's address
  as its link's, an action as a `macro` code block where it is ([What a file stores](display.md#what-a-file-stores-and-shows-nowhere)),
  or in the stored part for the notes master's and the handout master's;
  an ActiveX control's code is not in the file (the binary of its state
  is handed to `Options.Child`). An
  action that names nothing of what it runs as text is counted in
  `input.unread_content` too ("action whose target is not text"), as
  go-fast-msbin counts it, and so is a VBA project whose code
  cannot be read, and so is
  each module of a project whose source text is empty ("VBA module with
  no source text (its compiled code not read)": removed, so that only
  its compiled code runs, or none at all), in every format. Two warnings of another code on the document become one:
  their numbers added, each kind with its own in brackets, or their
  messages joined. Only `limit.exceeded` is given once for each bound
  reached. The text and decode budgets word it with core's
  `TextLimitMessage` and `DecodeLimitMessage` ("the limit on text
  (Limits.MaxTextBytes) was reached; the sheet is cut off there").
- **`input.unread_content` is worded by core** (`UnreadContentMessage`),
  as in every go-fast library: each kind with its number, named for one
  or for more ("2 audio or video clips, 1 equation"), the most
  numerous first. The kinds of speaker notes are go-fast-msbin's word
  for word.
- **An event every go-fast library can meet has the shared code.**
  Control characters removed, content of a kind not read, a supporting
  part or the document properties damaged, a formula with no stored
  result, a sparse area of a sheet written a row at a time, a file
  decrypted: `text.control_characters_removed`, `input.unread_content`,
  `input.stream_damaged`, `table.formula_no_value`, `table.region_split`,
  `input.decrypted` (go-fast-core v0.1.2). Only `ooxml.table_flattened`
  and `ooxml.integrity_mismatch` are this library's own.
- **A code point from U+0080 to U+009F is read as the windows-1252
  character of its value**, as in every go-fast library (go-fast-core's
  documentation, Text conventions): U+0080 is the euro sign, U+0092 the
  apostrophe, U+0085 the ellipsis, which is text and not white space or
  a line end, and the five windows-1252 leaves undefined are U+FFFD;
  none is removed. It is so in every text the library gives: paragraphs,
  cells and shared strings, formulas, comments, a sheet's page headers
  and footers, field codes, alternative text, names, the document
  properties and what is in the stored part. `text.c1_read_as_windows_1252`
  (warning) says how many, and `text.control_characters_removed` (info)
  how many control characters with no meaning as text were removed
  (the C0 controls and U+007F), both in go-fast-core's words
  (`C1ReadAsWindows1252Message`, `ControlCharactersRemovedMessage`):
  "3 characters in the range U+0080 to U+009F in the text were read as
  the windows-1252 characters they stand for (U+0080, for example, as
  the euro sign)". A part says it of its text ("the text"), with the
  formulas, comments and other values read with it; the document of
  the document properties ("the document properties"), of a workbook's
  shared strings ("the shared strings") and of names and values its
  parts share ("names and values": the names of sheets, number formats,
  the names of a presentation's sections); the stored part of the custom
  properties ("the custom properties"), of a template's building blocks
  ("the building blocks") and of the rest it holds ("names and values").
  **Only text that is given is counted, where it is given**, as in
  go-fast-msbin: what a limit leaves out is not (a paragraph that does
  not fit, the rows of a table past the cut, the cells of a sheet that
  no table gives), nor is what the file holds and no block gives (a note
  no text refers to, a table row a tracked change deleted, a header
  given already), and of a text cut at its bound (a field's code, a
  formula) only the part given is. The name of the author of a Word
  or PowerPoint comment is counted with each comment that gives it. A shared string of a workbook
  is counted once for the document, where a cell that is given first
  gives it, however many cells do; a formula, which has the names it
  uses in its text, with each cell that gives it, one shared by several
  cells too. Counted though the blocks may not hold it: text that
  cleaning left nothing of, for which no block is given; a number
  format's code, where the workbook's formats are read; a custom
  property's name and value, when the file is opened, where the text
  limit leaves the block out; and the texts of a chart that gives a
  block, where the limit cuts its table. Not counted, though given: the
  text a slide takes from its layout and master, and a printed page from
  the notes and handout masters, and what a Visio page takes from its
  background pages. Not
  counted, though read by the same rule: a name or an address kept
  through go-fast-core's bounded functions (`clean.Label`, `clean.Name`,
  `clean.Address`: the name of a part, of a shape, of a form field, a
  link's address), which give no count; the text of a list level's label;
  the names of the sheets of a SpreadsheetML 2003 file; the values of a
  binary workbook's pivot cache; and the alternative text of a picture
  in a cell.
- **A label number in a numbering format that is not known is written
  in decimal, and flagged**: `text.numbering_format_unknown` (warning),
  in go-fast-core's words (`numbering.UnknownFormats`), as every go-fast
  library that numbers Word's lists says it: "3 label numbers in the
  numbering format "hebrew1" were written in decimal, as the format is
  not known", or, for several formats, each with its number. A Word
  document names a level's format in `w:numFmt`, and a note's in
  `w:footnotePr` and `w:endnotePr`; go-fast-core writes 13 of them as
  they ask (`numbering.Known`: `decimal`, `decimalZero`, `upperRoman`,
  `lowerRoman`, `upperLetter`, `lowerLetter`, `ordinal`, `cardinalText`,
  `ordinalText`, `decimalEnclosedCircle`, `chicago`, `bullet`, `none`)
  and any other in decimal: the third item of a list numbered in Hebrew
  letters has the label "3.". No number is missing and each has its
  value; it is not written as the document shows it. Only the numbers
  of labels given are counted, of list items, numbered headings and
  notes, each number of a label of several ("3.1)" is two): a numbered
  paragraph that counts in its list and gives no label (one with no
  text, a title) is not. The body says it once, of all its labels; the
  stored part says it of a template's building blocks. The labels of a
  table row that is not given (the row the text limit is reached in, a
  row deleted with its change tracked) are not counted. The automatic
  numbers of DrawingML's list items
  (`a:buAutoNum`) are flagged the same way: in the text of a slide's
  shapes and of the shapes on a sheet, the only DrawingML text whose
  items are given their label. 19 of the 41 schemes are written as they
  ask (`alphaLc`, `alphaUc`, `romanLc` and `romanUc` with `ParenBoth`,
  `ParenR` or `Period`; `arabicParenBoth`, `arabicParenR`,
  `arabicPeriod`, `arabicPlain`; `circleNumDbPlain`,
  `circleNumWdWhitePlain`, `circleNumWdBlackPlain`); any other
  (`thaiAlphaPeriod`, `hebrew2Minus`, `ea1ChsPeriod`, `arabicDbPlain`
  and the like) is written in digits with a full stop, "3.", and
  counted under the scheme's name. Each slide and each sheet counts its
  own, and the document says it once (in `Document.Warnings`, where a
  Word document's body says it of itself), the slides or sheets joined
  in their order, so the warning is the same for any number of workers.
  Text that is given no label raises no count: a cell of a slide's
  table, SmartArt text, speaker's notes, what a layout or a master puts
  on every slide.
- **A part's name with a control character is a path with the character
  escaped**, as go-fast-core's `PathEscape` writes it. A path
  (`Part.Path`, a block's `loc.path`, an embedded file's
  `source.origin.loc.path`) names a member of the archive as the archive
  writes it, and a path holds no control character; a member's name may
  hold one. Such a name is given with each control character as a
  percent sign and the two hexadecimal digits of each of its bytes, and
  each percent sign of such a name as `%25`: `word/docu%C2%80ment.xml`
  for a name with U+0080. `gofastcore.PathUnescape` gives the name back,
  to open the member by. A name with no control character is given as
  it is written, percent signs included, as before. Such a part gave no
  path before, and its blocks no place. Only a name that is not valid
  UTF-8 still gives none.
- **`input.external_reference` counts the places in a file that refer
  outside it**, as every go-fast library counts them: each picture,
  object, field or action that does, and each reference of the file
  itself (an attached template, a mail merge's data source, a link to
  another workbook, the source of a pivot cache outside the workbook)
  once. The same address used in two places counts
  twice. Nothing is fetched. The message is core's
  (`ExternalReferenceMessage`), the same in all four formats and in
  every go-fast library: "3 references to files or addresses outside
  the document; nothing was fetched". It names no kinds: what is
  counted is not told apart by kind. A part of an Office file names what is
  outside by relationships (hyperlinks are not counted, nor one with no
  target, empty or missing, which refers to nothing): each element of
  its content that names one is a place, where it is read. That is a
  picture (`a:blip`, `v:imagedata`) and a picture that fills a shape, a
  group, a table cell, a background, a part of a chart or a node of a
  SmartArt diagram (`a:blip` in a fill, `v:fill`); an OLE object, on a
  slide, in Word or on a sheet (`oleObject`); a sound or video clip; a
  Word subdocument (`w:subDoc`); the workbook of a chart linked to one
  (`c:externalData`); a Visio shape's foreign data. The two forms of
  alternate content (`mc:AlternateContent`) are one place, and a
  relationship that nothing read names is one place. A part is counted
  where it is read: in Word the body, headers, footers, footnotes,
  endnotes, comments and settings; in PowerPoint the presentation and
  the slides, and the layouts, masters, notes master and handout master
  once each, however many slides show them (speaker notes are text with
  its formatting, in `.pptx` as in `.ppt`: nothing on a notes page is
  counted, and its relationships are read only for the addresses of
  links); in Excel the workbook, each sheet and its drawings, and the
  definitions of the pivot caches; in Visio
  the pages, and the background pages and masters once each; in all
  four, the charts and SmartArt diagrams read. A Word field that brings
  in a file is a place, one with the picture or object of its result
  (see [What a file stores and shows nowhere](display.md#what-a-file-stores-and-shows-nowhere)). What is not read is not
  counted: what is in Excel's legacy VML drawings beside the pictures, the frames of a Word document
  saved as a web page (`webSettings`). An action that opens a file (`ppaction://hlinkfile`, or
  `ppaction://hlinkpres`, another presentation at one of its slides) is
  not counted here: it is counted in `input.active_content`, as an
  action that starts a program is, and on text its address is given as
  a link's.
- **A warning that could repeat is said once.** Parts that could not be
  read to their end, and drawings that name a chart or diagram the file
  does not have, are one `input.stream_damaged` warning each, with how many
  and the first eight: "12 parts could not be read to their end (a, b,
  …, and 4 more)". A relationships part that breaks off is one of
  them, named once, and the relationships read before the damage are
  used; the package's own (`_rels/.rels`) has a message of its own.
  Core keeps at most 1,000 warnings on a part or a
  document and counts the rest in `warnings.omitted`.
