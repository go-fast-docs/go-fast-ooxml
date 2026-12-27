# Word documents

- **Word forms give their names and choices**, as go-fast-rtf and
  go-fast-odf give theirs: a drop-down list or combo box (a content
  control's `w:dropDownList` or `w:comboBox`, a legacy `FORMDROPDOWN`
  field's `w:ddList`) gives its entries as a `choices` note after the
  block it stands in, one to a line, with its name in `field` (the
  control's title, else its tag; the form field's `w:name`); the note of
  a legacy form field's code carries its name in `field` too, and the
  macros it runs when it is entered or left (`w:entryMacro`,
  `w:exitMacro`) in `entry_macro` and `exit_macro`, as go-fast-rtf names
  them; the field is counted once in `input.active_content` as a field
  that runs a macro, however many it names, as go-fast-rtf and
  go-fast-msbin count it; one whose field has no code, and so no note,
  is counted in `input.unread_content` too ("field that runs a macro
  (what it runs)", go-fast-rtf's words). A content control's `choices`
  note, and the `checked` block of its check box, record as their
  location the bytes of the control's properties (`w:sdtPr`), which
  hold the entries and the state. What is
  chosen, or typed, is the text the document shows: a legacy drop-down
  field, which has no result text of its own, gives where it stands the
  entry its data says is chosen (`w:ddList/w:result`, counted from 0),
  else the one it starts with (`w:default`), else its first; an entry
  the list does not have, or one with no text, gives nothing, and a
  field that does have result text keeps that. A ticked check box
  gives a block `checked` after its paragraph, as go-fast-odf gives a form
  control's state, with its name in `field` and `control` `checkbox`: a
  legacy `FORMCHECKBOX` field (`w:ffData/w:checkBox`) and a check box
  content control (`w14:checkbox`). Excel's form controls do the same at
  their cell (`checked`, `mixed`; `control` `checkbox` or `radio`), and
  a list or combo box gives the entries of its range on the same sheet
  as a `choices` note; their labels are the text of their stand-in
  shapes, as before.
- **Word headers and footers stand around the body**: the headers
  (`header` blocks) before it and the footers (`footer` blocks) after
  it, in the order the document names them, each part once; one whose
  text is that of one already given and shown is not given again (each
  section may have parts of its own that say the same), as go-fast-msbin
  and go-fast-odf give them. One the document's settings switch off is
  given with the reason `hidden`.
- **Text typed between a Word document's text and its notes is read**:
  what an author typed in the separator of the footnotes or endnotes,
  their continuation separator or their continuation notice
  ("(continued on the next page)", a heading over the notes) is given
  as `footer` blocks after the document's footers, a block for each
  paragraph, with the bytes of the paragraph in the notes part
  (`loc.path` `word/footnotes.xml` or `word/endnotes.xml`): Word prints
  it on the pages that have notes, as it prints a footer. It is given as
  typed, a row of underscores too; the line Word itself draws there
  (`w:separator`, `w:continuationSeparator`) is no text and gives
  nothing. go-fast-rtf and go-fast-msbin do not read theirs
  (`\ftnsep`, `\ftncn` and the like).
- **WordArt is text** (`v:textpath string`; a watermark is one): the
  shape's text, a paragraph a line after the paragraph it is anchored
  in, a line of the header in a header, as go-fast-msbin and go-fast-rtf
  give it.
- **White space at the ends of a Word text element is kept only where
  the file marks it**: spaces, tabs and line ends at the start and
  the end of a `w:t` are dropped, as ECMA-376 part 1, 17.3.3.31 states
  of them, unless `xml:space="preserve"` is in force there: on the `w:t`,
  where Word writes it whenever a run begins or ends with a space, or on
  the root element of the part, where some programs that make a Word file
  of a PDF write it once for all. In a file another program wrote
  without either, the words of two runs can so read as one.
- **Word paragraph styles say what a paragraph is** by go-fast-core's
  table of style names (`KindOfStyle`), the same for .docx, .doc, .rtf
  and OpenDocument: Title and Subtitle are headings of level 1 and 2
  (`Attrs["style"]` `title`, `subtitle`), Heading 1 to 9 headings,
  Quote, Intense Quote, Quotations and Block Text quotes, Caption a
  caption, Preformatted
  Text, HTML Preformatted, Plain Text, Source Code, Code and Macro Text
  code. A style's own outline level says more than its name.
