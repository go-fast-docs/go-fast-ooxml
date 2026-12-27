# Development

## Layout

| Path | Content |
|---|---|
| `extract.go`, `file.go` | The public entry points: `Extract`, `ExtractFile`, `Extractor`; `Open` and `File`, for reading a part at a time |
| `cmd/gofastooxml` | The command |
| go-fast-core | The readers the go-fast libraries share: `xmlscan` (the XML scanner), `charset`, `opc` (the package container), `ziprecover`, `inflate`, `cfb` (compound files), `vba`, `clean`, `symbol` (symbol fonts translated to Unicode), `label` (bullets and numerals), `blocktext` (building a block's text and placing display reasons on blocks and spans), `numfmt`, `fieldcode` (the type of a Word field), `headercode` (the code of a sheet's page headers and footers) and `order` (the reading order of the shapes of a slide, a notes page or a Visio page, which go-fast-msbin sorts a `.ppt` file's shapes with too) |
| `internal/opc` | What is Office's own about a package, on go-fast-core's `opc` (the zip archive, content types, relationships, decompression budget; an archive that has lost its directory is read through `ziprecover`): which part is the document, a Visio package without content types, and a package written as XML ([Flat OPC](saved-as-xml.md#flat-opc)) or made of an Office 2003 file's elements, read by the same interface |
| `internal/wordml` | WordprocessingML 2003 translated into the parts of a `.docx` |
| `internal/xmlroot`, `internal/xmlindex` | Telling the Office formats saved as XML by their root element; finding where the elements of such a file are, without reading those not gone into |
| `internal/wml` | The Word reader: styles, numbering, body, tables, notes, character formatting, headers and footers, fields |
| `internal/sml` | The Excel reader: workbook, shared strings, cell styles, the streaming sheet reader, finding tables on a sheet, comments, shapes; the records of a binary workbook, and the elements of a SpreadsheetML 2003 workbook, read into the same |
| `internal/xlsb` | The records of a binary workbook (`.xlsb`): splitting a part into records, reading their fields, and turning a compiled formula back into its text |
| `internal/crypt` | The two encryption schemes of Office: reading the encryption information, verifying a password or a private key for a certificate, decrypting the package as it is read |
| `internal/vsd` | The Visio reader: pages, masters and stencils, the text of shapes, shape data, background pages, data recordsets |
| `internal/outside` | Counting the places in a file that refer outside it (`input.external_reference`) |
| `internal/pml` | The PowerPoint reader: presentation, layouts and masters, the shape tree of a slide, placeholders and what they inherit, tables, reading order, notes and comments |
| `internal/dml` | DrawingML, which all three formats use for what is drawn: colours and fills, where a shape lies, and the text of shapes with its list styles |
| `internal/chart`, `internal/diagram` | Charts, of both kinds, as tables of their data; SmartArt diagrams, from their data model and the drawing Office made of them. Shared by the three readers |
| `internal/theme`, `internal/media`, `internal/warn`, `internal/unit` | Shared by the readers: theme colours, pictures and embedded files, warning codes, what reading one part gives |
| `internal/omml` | Equations (Office Math) of Word and PowerPoint, written in UnicodeMath |
| `internal/formula` | Moving the references of a shared formula to each cell of its range; formulas in R1C1 notation read into A1 |
| `internal/stored` | What a package of any format keeps and shows nowhere (the code of its VBA project, read by go-fast-core's `vba`; its custom XML), for the stored part |
| `internal/props`, `internal/ns` | Document properties; namespace and relationship names |
| `internal/ooxmltest` | Test harness: in-memory package builder, scorers, oracle wrappers, manifest loader, the checks every extracted document must pass |
| `testdata/fixtures`, `testdata/expect`, `testdata/fixtures.json` | Small generated files with exactly known content, the expected result of each in the shared model's JSON form, and their manifest |
| `testdata/gen` | The fixture generator and the adapters for the comparison tools |
| `testdata/encrypted`, `testdata/encrypted.json` | Fixtures encrypted by msoffcrypto-tool and by LibreOffice, with their passwords |
| `testdata/fuzz` | The seed inputs of the fuzz tests |
| `testdata/api.txt` | The exported declarations of the package; a test fails when they change |
| `testdata/corpus.json`, `testdata/fetch.py` | Manifest of 788 real files from Apache POI's test suite and data.gov.uk, and the script that downloads them. The files are not in the repository |
| `testdata/soak.py` | Fetches the soak set: 5,915 Office files, 42 of them saved as XML, from the test suites of fifteen other projects, at pinned commits. Not in the repository |
| `bench` | Measurements: the comparison with the tools in use today, the soak run, the benchmarks; see `bench/README.md` |
| `SECURITY.md`, `CHANGELOG.md` | What is promised about untrusted files, and how to report a problem; what changes between versions |

## Running the tests

```sh
go test ./...
```

Tests that need LibreOffice, pandoc, the Python comparison tools or the
downloaded corpus skip themselves when those are absent. To run everything,
see `bench/README.md` and `python3 testdata/fetch.py`. A test that reads
`testdata/corpus` and finds it missing checks what it can without it (the
fixtures), then is skipped, saying so; with `GOFASTOOXML_CORPUS_REQUIRED=1`
it fails instead, for a run that is to cover the corpus. A git worktree
has no corpus: link it in, with a symbolic link to the directory or a
hard-linked copy (`cp -al`).

```sh
python3 testdata/soak.py && go test -run TestSoak -v .   # 6,703 files, under a minute
go test -run 'Budgets' -v -speed .                       # allocation budgets and the speed targets
```
