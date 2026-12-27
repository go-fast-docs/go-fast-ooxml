# Using the library

## Using it

```go
import (
    "github.com/go-fast-docs/go-fast-core"
    "github.com/go-fast-docs/go-fast-ooxml"
)

// The whole file as one document, in the model every go-fast library shares.
doc, err := gofastooxml.ExtractFile(ctx, "report.docx", nil)
doc, err := gofastooxml.Extract(ctx, readerAt, size, &gofastcore.Options{Spans: true})
fmt.Println(doc.Markdown())
```

`Extract` reads from anything that can be read at an offset (a file, bytes
in memory); the format is decided from the file itself, never from its
name. Options are `gofastcore.Options`; the settings only this library
has are fields of `Extractor` (`MaxCells`, `MaxArchiveMembers`,
`MaxSpinCount`), which implements `gofastcore.Extractor`. Errors wrap the
shared ones (`ErrMalformed`, `ErrUnsupported`, `ErrLimitExceeded`,
`ErrNoPartsSelected`, `ErrPasswordRequired`, `ErrWrongPassword`,
`ErrKeyRequired`). When `Extract` fails because its input could not be
read, `errors.Is` finds both `ErrMalformed` and the reader's own error;
when the context is done, the error is the context's. A file
that is damaged in part is not an error: what could be read is returned,
with warnings that say what could not.

## A part at a time

**A part at a time.** `Open` gives a `File`, which reads a part when it is
asked for: the body of a Word document, a sheet, a slide.

```go
f, err := gofastooxml.Open("deck.pptx", nil)   // also OpenBytes, OpenReaderAt
defer f.Close()
f.Format(); f.NumParts(); f.Metadata(); f.Sheets()

for part, err := range f.Parts(ctx) {          // gofastcore.Part, in order
    ...                                        // nothing holds on to it afterwards
}
part, err := f.Part(ctx, 12)                   // one part, by number
doc, err := f.Document(ctx)                    // everything: what Extract returns
f.Warnings(); f.Children(ctx)
```

The parts are the ones `Extract` returns, each complete, with its warnings
and what the file declares about the display of its text. With more than one worker, up to four parts a
worker are read ahead, and each is handed on as soon as it and those
before it are read; with `ImagesData` as many again may wait behind a picture
that is being turned or made RGB, until their XML has more than
64 MiB. What is held does not grow with the number of parts. A `File`
is safe for concurrent use, and each pass over it counts the limits afresh.

**A sheet too long to hold** is read a band of rows at a time:

```go
for band, err := range f.Rows(ctx, sheetNumber, 1000) {
    for _, b := range band.Blocks { ... }      // the tables of these 1,000 rows
}
```

Each band is a part like any other, with the sheet's number and name and
what the file declares about the display of its cells. Two million cells are read in 20 to 25 MB,
where the sheet read whole takes over 100 (`bench/README.md`). The price:
the sheet's part is read twice, a table that runs past the end of a band is
cut there, at the band end the caller chose, and continues in the next band
as a table marked `Continued` (the pieces a caller asks for are the only
pieces of a table: go-fast is not a chunker, and reading a sheet whole
gives each table as one block), declared
tables are not looked up, and comments, drop-down lists, shapes and
pictures are left to `Part`. Bands follow the order of the rows in the
file; a damaged file that gives its rows out of order has them sorted
within a band, not across bands. With more than one worker
(`Options.Workers`, all the CPUs by default) the sheet is decompressed on a
goroutine of its own, ahead of the reading of its rows: about 1.4 times as
fast, with the same bands.

The library sets no limit of time of its own: a program sets one by giving
`Extract` a context with a deadline (`context.WithTimeout`), and a service
that reads untrusted files must.
