# The command

```sh
go install github.com/go-fast-docs/go-fast-ooxml/cmd/gofastooxml@latest

gofastooxml report.docx                      # the document as JSON
gofastooxml -format markdown deck.pptx       # or html, or text
gofastooxml -format text -exclude-display contract.docx
gofastooxml ./archive > documents.jsonl      # every Office file under a directory
```

A directory stands for the Office files in it and below it: those named as
the formats are (`.docx`, `.xlsx`, `.pptx`, `.vsdx`, their variants,
`.xlsb`), and
the `.xml` files that are Office files saved as XML, told by their root
element; other `.xml` files are passed over without a word. A file named
on the command line is read whatever its name, and refused, with the
exit status 1, if it is not an Office file.

JSON is written a part at a time, a sheet or a slide as soon as it is
read, and within a part a block at a time and a table a row at a time, so
the command holds about one part and not its encoding as well; the output
is the same bytes as for the document read whole. A workbook of 64 MB of
text (`poc-shared-strings.xlsx` in the corpus) peaks at about 19 MB rather
than 1.7 GB, `large.docx` at about 43 MB rather than 110. Markdown, HTML and text are
written a part at a time too, the same bytes as for the document read
whole. With `-children=separate` a document is read whole, and written
with each embedded file after it.

What is written for a file is held until the file is read, so that one that
fails or takes too long leaves no part of a document: the first 64 MiB in
memory, a larger output in a temporary file. `-timeout 0` writes it as it is
read, and the peaks above are then the whole of it.

| Flag | |
|---|---|
| `-format json\|markdown\|html\|text` | What to print. JSON is the shared document; with several inputs, or with `-children=separate`, each document is one line |
| `-o file` | Write there instead of standard output |
| `-parts 3`, `-parts 2-5` | Only those parts: sheets, slides or pages by number |
| `-images meta\|data\|files\|none` | Pictures: a block for each, with its place, size and alternative text (the default); their bytes too, in JSON; saved to files, which Markdown, HTML and JSON (`src`) link to; or no block for a picture, its alternative text kept as a note. A picture with no file and no address of the web is the comment `<!-- image -->` in Markdown, with its alternative text on the next line, as a link where the picture stands in one |
| `-images-dir DIR` | The folder pictures are saved to, which stands for `-images files`; without it, one beside the output: `report.images` for `-o report.md`. A picture has one file, named after its bytes, and nothing in the folder is ever replaced (go-fast-core's documentation, Images) |
| `-spans` | Bold, italic and the like, and links, as spans; on for Markdown and HTML, which write them, unless `-spans=false` is given |
| `-emphasis` | In Markdown and HTML, write bold, italic, struck out, code, superscript and subscript text as such, and in Markdown escape the characters of the text that would be read as markup within a line; on by default, `-emphasis=false` leaves both out and keeps the links |
| `-cells` | What the cells of a workbook hold besides what they show: formulas, types and stored values, in the JSON's `Table.Cells` (see [Excel workbooks](excel.md), "What a cell holds besides its text"); `Options.Cells`. Off by default |
| `-rounded` | Numbers of a workbook's cells and of charts as the document shows them, rounded by their formats, and not with every digit they are stored with; `Options.Rounded`. Off by default |
| `-unused-masters` | In a presentation, also read the layouts and masters no slide uses, into the stored part as `master` (see [PowerPoint](powerpoint.md)); `Options.UnusedMasters`. Off by default |
| `-exclude-display`, `-exclude-display=hidden` | In Markdown, HTML and text, leave out text the file declares not shown or drawn with no ink: all of it (also `=true`, `=all`), or what has the reasons named (`hidden`, `no_ink`, joined by `,` or `+`); `=false` or `=` leaves nothing out. JSON always has everything |
| `-exclude-notes[=kinds]` | in Markdown, HTML and text, leave out notes: comments, text that tracked changes removed, speaker's notes and the rest, or only the kinds named (`=comment,deletion`); JSON always has everything |
| `-furniture`, `-part-markers` | In Markdown, HTML and text: include running headers and footers; put a line before each part saying which it is |
| `-loc-markers` | In Markdown, HTML and text, put a line before each block saying where it is in the source (its part, then page, box, cell range, member, byte offset and length, characters, anchor), as the JSON's `loc` gives them; in HTML these are data attributes of the block's element |
| `-fragment` | In HTML, write one `<article>` to put into another page, not a page of its own |
| `-stored`, `-stored=field_code,macro` | In Markdown, HTML and text, include what the file stores and shows nowhere: all of it (also `=true`, `=all`), or only the kinds named (joined by `,` or `+`; see [What a file stores](display.md#what-a-file-stores-and-shows-nowhere)); `=false` or `=` leaves it out |
| `-children` | In Markdown, HTML and text, the documents a file embeds, each after a line naming it (`[child 1: book.xlsx]`); on by default, `-children=false` leaves them out; `-children=separate` writes each, in every format, as a document of its own after its parent, its `source.origin` saying where it stands (JSON then a document a line) |
| `-workers n` | Sheets, slides or pages read at a time |
| `-max-cells n`, `-max-decoded-bytes n`, `-max-text-bytes n` | The limits: cells kept; decompressed bytes read from a file and the files embedded in it; bytes of text a document and the files embedded in it may hold. `0` for the default, `-1` for none |
| `-password p` | The password of an encrypted file, and of encrypted files embedded in it |
| `-key file` | A private key (RSA; PEM or DER, PKCS #1 or #8) for a file encrypted for its certificate, and for encrypted files embedded in it; may be given more than once. An encrypted key file is not read |
| `-max-spin-count n` | Rounds of hashing an encrypted file may ask for when a password is tried |
| `-timeout d` | The longest one file may take, with the files embedded in it (a duration such as `10s`; 30s by default, `0` for no limit): one that takes longer fails with a line that names it and the limit, nothing of it is written, and the next is read. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. |
| `-quiet`, `-version` | |

Only documents go to standard output. A file that cannot be read is
reported on standard error and makes the exit status 1; the other inputs
are still read. Unless `-quiet` is given, a line on standard error names
the files that have a warning of severity error. Office
files embedded in a document are extracted too, into its `children`.
To say whether each embedded Office file opens, the command decompresses
its directory and what its parts share — not its parts — and bounds that
at 256 KiB; a file whose main part is longer is not read, and the text
drawn in its picture is then given twice and not lost.
Embedded files of other formats are listed only, with `child.unsupported`, whose message says so: the umbrella command `gofast` of [go-fast](https://github.com/go-fast-docs/go-fast) reads documents with files of other formats in them.
