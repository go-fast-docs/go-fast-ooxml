# What is read

| Format | State |
|---|---|
| Word | Text and structure are extracted: headings, list items with their computed labels (counted by go-fast-core's `numbering`, the engine go-fast-msbin and go-fast-rtf use, so a document numbers its lists the same in .docx, .doc and .rtf; the labels made of a language's words and suffixes, Word's `ordinal`, `cardinalText` and `ordinalText` formats, are written in the language the file states for the label, in French for a French tag of any region (`fr`, `fr-CA`: `1er`, `Un`, `Premier`) and in English for every other language and for none (`1st`, `One`, `First`): the language is `w:lang`'s `w:val` in the run properties of the numbering level, else in those of the paragraph mark (`w:pPr/w:rPr`), else in the character style the mark names, else in the paragraph's style, else in the document defaults, each style with those it is based on; it is never guessed from the text, and the language of a run of the text is not the label's; the number of a footnote or an endnote in one of these formats is written in the language of the run that refers to the note: its own `w:lang`, else its character style's, else its paragraph's style's, else the document defaults'; a numbered paragraph with no text gives no block but counts in its list; in a table cell its label is the cell's text, a numbered column's "1.", "2.", as go-fast-rtf gives it; a paragraph in a cell merged into the cell above it, `w:vMerge` continue, is neither numbered nor counted, as Word shows the column and go-fast-msbin gives it), tables with merged cells, footnotes and endnotes with the numbers the document's settings and sections give them, comments, tracked changes, headers and footers, text boxes, pictures, embedded files, the data of charts and the text of SmartArt diagrams. What a drawing holds follows the paragraph it is anchored in, shape by shape: a shape that shows a picture and holds text (a VML shape with `v:imagedata` and a text box, a shape filled with a picture with a text box) gives the picture first, then the text, as go-fast-odf gives a frame's and as an Excel or Visio shape gives them here. A signature line (`o:signatureline`, in the shape whose picture is the line) gives, after that picture, a `note` of type `attribute` for each of the suggested signer's name, title and e-mail and the instructions to the signer, `Attrs["attribute"]` naming the attribute (`o:suggestedsigner`, `o:suggestedsigner2`, `o:suggestedsigneremail`, `o:signinginstructions`), whatever `Options.Images` says, as go-fast-odf gives LibreOffice's; the notes carry the display reasons the file declares for the shape, those its picture has (`hidden` for a shape declared hidden or one in hidden text). Word's Horizontal Line, a shape the file marks as one, is a `thematic_break` in the body (not in a table, text box, header or note); a paragraph that only has a border is not one, and section, page and column breaks are layout and give no block. What the file declares about the display of text is kept ([What the file declares](display.md#what-the-file-declares)). With `Options.Spans`, bold, italic, underline, strike-through, superscript, subscript and links are reported as spans. **Every block records its location**: the bytes of its element in its member (`Loc.Offset`/`Length`), the body's member named by `Part.Path` (`word/document.xml`) and a block from another member by `Loc.Path`, each named as the archive writes it, with its own capitals, so that a reader can open it by that name (a footnote, endnote or comment by its element in `word/footnotes.xml` and the like, a header's paragraph in `word/header1.xml`); a paragraph is its `w:p`, a table its `w:tbl` and each row its `w:tr` (`Table.RowLocs`), a picture its `w:drawing`, `w:pict` or `w:object`, a field's code note its field from begin to end mark (or its `w:fldSimple`), text a tracked change removed its `w:del`; Word's paragraph id is `Loc.Anchor` where the file has one. In a Flat OPC file the places are in the file itself (no path), but a part it holds in base64, whose place is in the part, named; a WordprocessingML 2003 file, translated into parts in memory, gives no byte place. `Loc.Page` is the page Word last laid the block out on (from its `w:lastRenderedPageBreak` marks and explicit page breaks), given only where those marks agree with the page count Word stored (`docProps/app.xml`): Word writes no mark where a page breaks between a table's rows, so a document whose marks fall short gets no page at all rather than wrong ones |
| Excel | Every sheet is a part; its cells are tables, with what each cell displays: numbers through their number formats, dates in ISO 8601, formulas as their stored results. Declared tables, pivot tables, merged cells, comments, drop-down lists, text in shapes, pictures, charts, chart sheets, SmartArt and embedded files are read. What the file declares about the display of text is kept ([What the file declares](display.md#what-the-file-declares)). Sheets are read in parallel. A binary workbook (`.xlsb`) gives what the same workbook as `.xlsx` gives, its formulas read back from their compiled form |
| Visio | Every page is a part, with the size of the page. Each shape's text is paragraphs or list items, at its place on the page, in reading order; a shape that is an instance of a master takes its text and its fields' values as Visio shows them. Pictures, comments, links and the text of background pages are read, and each shape's data is a stored table after its text. A stencil's masters are parts after its pages; the data recordsets a drawing keeps are tables in the stored part. What the file declares about the display of text is kept ([What the file declares](display.md#what-the-file-declares)). Pages are read in parallel |
| PowerPoint | Every slide is a part, with the size of the slide. Its title is a heading and the slide's name; body text is list items with their bullets or numbers, or paragraphs; tables keep their merged cells; pictures, charts, SmartArt, speaker's notes and comments are read, and so is what the layout and master put on every slide. Every block records its location on the slide, and one from a layout or master its place there too. What the file declares about the display of text is kept ([What the file declares](display.md#what-the-file-declares)). Slides are read in parallel |

## Embedded files and links

- **Embedded files are children** (`Options.Child`), each once. An OLE
  object (an `oleObject*.bin` part, a compound file) is unwrapped by
  go-fast-core's `oleobject`, as go-fast-msbin, go-fast-odf and
  go-fast-rtf unwrap theirs: the file the object packager wrapped is
  handed on with its own name; an Office Open XML file (`Package`) or
  what a program wrote (`CONTENTS`) with no media type, their bytes
  saying what they are; a Word, Excel or PowerPoint 97-2003 document as
  the compound file, named with its extension (`oleObject2.doc`) and
  media type. An equation of Equation Editor or MathType (`Equation
  Native`) is no file: it is counted in `input.unread_content`
  ("equation"). An object is unwrapped even with no `Options.Child`, so
  that it is listed by the name of the file it holds. A document lists
  at most 4,096 embedded files, over all its parts, as go-fast-msbin,
  go-fast-rtf, go-fast-odf and go-fast-pdf do: those past it are neither
  listed nor read, and the document says how many with
  `limit.exceeded`, in go-fast-msbin's words: "embedded objects past
  4096 were not listed (204 objects)".
- **A picture that is a link says where it links to** (`Image.Href`),
  whether or not `Options.Spans` is set: it is a field of the image, not
  a span (as go-fast-rtf gives it). It counts against the text a
  document may hold as a link's address does. In Word, a
  picture with a link of its own (`a:hlinkClick` of `wp:docPr` or of
  the picture's or shape's properties, a VML shape's `href`), else the
  hyperlink (`w:hyperlink`, `#name` for a bookmark) or the `HYPERLINK`
  field whose result it is in; in PowerPoint and Excel, a picture with a
  click link (`a:hlinkClick` of its `cNvPr`; Excel writes a place in the
  workbook as `#Sheet2!A1`), on a layout or master too; in Visio, a
  picture shape with a link, which is the shape's (its default link,
  else its first). An action that starts a program, opens a file or
  runs a macro, of a slide's shape or text or of a drawing in Word or
  Excel, is not a link: it is counted in `input.active_content`, and
  what it does is read as text ([What a file stores](display.md#what-a-file-stores-and-shows-nowhere)). `Markdown()` writes the link around the
  picture. A picture not in the file is named by `Attrs["href"]`, which
  is apart from this.

## Charts and SmartArt

The same in all three formats.

**A chart** is its data, as the chart's cache holds it: a `caption` block
with its title, then a `table` block with `role` `chart`, the chart's
type in `chart` (`bar`, `line`, `pie`; several, space-separated, for a
chart that combines them; the newer kinds by their layout: `waterfall`,
`sunburst`, `treemap`, `funnel`, `boxwhisker`, `clusteredcolumn` for a
histogram), its name in `name`, and the titles of its axes in `x_axis` and
`y_axis`. The header row has the names of the series; the first columns,
with an empty header, the categories, outermost first; then a column of
values for each series, written through their number formats as the
chart labels them (a date as a date, in ISO 8601). A bubble chart has a
second column for each series, the sizes of its bubbles. Series that do
not share their categories, such as those of a scatter chart, are tables
of their own. A title with no text of its own is the name of the chart's
one series, as Office shows it.

- The cache is what the chart was drawn from when the file was saved. The
  workbook a chart in Word or PowerPoint embeds is handed to
  `Options.Child` as an embedded file: it may hold more than the chart
  shows. Excel keeps the data of its newer charts on the sheet and none in
  the chart: such a chart's table has the names of its series only.
- **Series a chart's filter leaves out** are in the file, declared not
  drawn: they are read, in a table of their own with the reason `hidden`.
- A chart holds at most about two million points; a larger one is cut off
  with `limit.exceeded`.
- The data labels with text of their own (`c:dLbl` with `c:tx/c:rich`)
  and the text boxes drawn on a chart (`c:userShapes`) are paragraphs
  after the chart's tables, one each, its lines a line break apart; at
  most 4,096 of a chart, past which `limit.exceeded`. A label that shows
  a value, a category, a series' name or a cell's text says nothing the
  tables do not, and is not given.
- Across 1,413 series in the corpus and the soak set, the names,
  categories and values agree with python-pptx and openpyxl
  (`TestChartsAsOracles`).

**A SmartArt diagram** is the text of its data model, in the order and
nesting the model declares: a `list_item` for each paragraph of a node,
its level the node's depth. Office also keeps the drawing it made of the
diagram; where the file has it, each item has the place of the shape it
is drawn in (on a slide), and what the drawing declares is kept: a shape
marked hidden, text drawn with no ink. A node the layout draws nowhere is
in the file and on no slide, but nothing in the file switches it off: it
is an item with no reason, like any other. A drawing that is
empty, or draws none of the model, is out of date and is not used.
Text on the connectors between nodes (an arrow's label) is an item
between the nodes it joins. Against LibreOffice, which imports the
drawing, over the 111 presentations with SmartArt in the corpus and the
soak set, all 961 diagram paragraphs it shows are in this library's text
(`TestSmartArtAsLibreOffice`, `GOFAST_SMARTART_SOAK=1` for the soak set).
Where a diagram has no drawing, LibreOffice lays the model out itself and
may leave text out; that text is given here.

## Equations

Equations in Word and PowerPoint are written in UnicodeMath, the linear
form Word shows when an equation is switched to linear (Unicode Technical
Note 28): `x=(-b±√(b^2-4ac))/(2a)`, `∑_(k=0)^n▒((n¦k)x^k a^(n-k))`,
`lim┬(n→∞)⁡a_n`, `■(a&b@c&d)`. Every character of the equation is kept, in
order. A Word paragraph that is a display equation and nothing else is a
`formula` block with `notation` `unicodemath`; an equation in a sentence
stays in the sentence.
