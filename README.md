# go-fast-ooxml

Reads Word, Excel, PowerPoint and Visio files into structured documents: headings, lists, tables, slides, notes, charts and pictures, each block traced to its source. No Office is needed. The library uses the standard library and go-fast-core only.

**Status: v0.21.0 (2026-12-27), on go-fast-core v0.19.0 (schema 0.5).** The module is before v1.0: a minor version may change the Go API. What changed in each release is in [CHANGELOG.md](CHANGELOG.md), and what is not yet released in [`changelog.d`](changelog.d).

## What it reads

| Files | |
|---|---|
| Word | `.docx` and its variants |
| Excel | `.xlsx` and its variants, and the binary `.xlsb` |
| PowerPoint | `.pptx` and its variants |
| Visio | `.vsdx` and its variants, stencils included |
| Saved as one XML file | any of these (Flat OPC), and the XML formats of Word 2003 and Excel 2003 |

Encrypted files are read with their password or key. [What is read](docs/formats.md) has the details. The older formats, `.doc`, `.xls` and `.ppt`, are read by [go-fast-msbin](https://github.com/go-fast-docs/go-fast-msbin).

To read files of every format, archives among them, use [gofast](https://github.com/go-fast-docs/go-fast), the command and package that bring the libraries of the series together.

## Use it from Go

```sh
go get github.com/go-fast-docs/go-fast-ooxml
```

```go
import (
	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-ooxml"
)

// A whole file.
doc, err := gofastooxml.ExtractFile(ctx, "report.docx", nil)

// A sheet or a slide at a time.
f, err := gofastooxml.Open("deck.pptx", nil)
if err != nil {
	return err
}
defer f.Close()
for part, err := range f.Parts(ctx) {
	// ...
}
```

The format is told by the content, never by the name. A sheet too long to hold is read in bands of rows with `File.Rows` ([Using the library](docs/library.md)).

It needs Go 1.26 or later. The document is the same for every library of the series; [go-fast-core](https://github.com/go-fast-docs/go-fast-core) says what it holds.

## Use the command

```sh
go install github.com/go-fast-docs/go-fast-ooxml/cmd/gofastooxml@latest

gofastooxml report.docx                       # JSON
gofastooxml -format markdown deck.pptx
gofastooxml archive/ > archive.jsonl           # every Office file below a folder, one line each
```

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE` | write to a file |
| `-parts 2-5` | only these sheets, slides or pages |
| `-images` | `meta` (the default): a block for each picture. `data`: the bytes too, in JSON. `files`: pictures saved to files that the output links to. `none`: no pictures |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-cells` | formulas, types and stored values of cells, in JSON |
| `-rounded` | numbers as the document shows them, not with every digit stored |
| `-exclude-display` | leave out what the file declares hidden or drawn with no ink |
| `-exclude-notes` | leave out comments, deleted text and other notes |
| `-stored` | include what the file keeps but shows nowhere (field codes, macros, custom properties) |
| `-children=separate` | write each embedded file as a document of its own |
| `-password` | for encrypted files |
| `-key FILE` | a private key, for files encrypted for a certificate |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofastooxml -h` lists every option, and [The command](docs/command.md) explains them.

## What to know first

- **A sheet, a slide or a page of a drawing is a part**; a Word document has one part, its body, since the file does not say where its pages end.
- **Cells are text as shown**, but with every digit that is stored; `-rounded` gives what Excel shows. Dates are ISO 8601, and a formula gives its stored result.
- **Every block can be cited**: by its cells, by its box on the slide or page, or by its place in the file's XML.
- **Damage is a warning, not an error.** What can be read is returned, and `Warnings` say what could not.
- **Hidden content is given, and marked.** What the file declares not shown carries `Display`, and can be left out. Nothing is judged from how it looks.
- **Nothing is run and nothing is fetched**, and there is no OCR.

## Limits

What a file may cost is bounded, and a document that reaches a limit is cut there, with the warning `limit.exceeded`. By default a file and what is embedded in it may hold 256 MiB of text and 8 times the size of the file (`Limits.MaxTextBytes`); a workbook keeps 20 million cells (`Extractor.MaxCells`). [Text, damage and bounds](docs/text.md) has the others. The library sets no limit of time: give `Extract` a context with a deadline where strangers send the files. [SECURITY.md](SECURITY.md) says what is promised about such files.

## Speed

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26), reading the text of 500 Word files took 0.71 s with one worker and 0.15 s with 24 (Kreuzberg 1.49 and 0.38 s), of 500 Excel files 1.66 and 0.30 s (Kreuzberg 8.20 and 1.93 s). On 300 PowerPoint files Kreuzberg is a little faster with one worker: 0.53 s against 0.59 s; with 24 it takes 0.11 s against 0.10 s. [Speed and memory](docs/speed.md) has more, and how to trade memory for time.

## Documentation

- [Using the library](docs/library.md): options, errors, a part or a band of rows at a time
- [The command](docs/command.md)
- [What is read](docs/formats.md): embedded files, charts, equations
- [Word](docs/word.md), [Excel](docs/excel.md), [PowerPoint](docs/powerpoint.md), [Visio](docs/visio.md)
- [Office files saved as XML](docs/saved-as-xml.md)
- [Pictures](docs/pictures.md)
- [Text, damage and bounds](docs/text.md), with the warnings
- [Encrypted files](docs/encrypted.md)
- [What the file declares, and what it stores](docs/display.md)
- [Development](docs/development.md): the packages and the tests

The documentation of each function is on [pkg.go.dev](https://pkg.go.dev/github.com/go-fast-docs/go-fast-ooxml).

## Licence

Apache License 2.0, see [LICENSE](LICENSE), with the credits to keep in [NOTICE](NOTICE). Releases up to v0.20.0 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for. The corpus files keep their own licences, recorded per file in `testdata/corpus.json`.
