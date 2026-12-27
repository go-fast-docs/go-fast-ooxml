# Changelog

## v0.21.0 (2026-12-27)

- **The licence is the Apache License 2.0**, where it was MIT. Commercial use, changes and forks are free as before, and nothing you build with it has to be opened. New are a grant of patent rights, credits in `NOTICE` that stay with every copy, a note in files that somebody changed, and the plain statement that the licence gives no right to the go-fast name and logo ([TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md)). Releases up to v0.20.0 stay under MIT.
- **On go-fast-core v0.19.0** (was v0.18.0), under the same licence. The code is the same.

## v0.20.0 (2026-12-27)

- **A paragraph in Word's built-in style Caption is a `caption`**, where it was a `paragraph`. The text, and the Markdown written of it, are the same; in HTML it is `<p class="caption">`. In a list, a table cell, a header or a note it is what it was, and so is an equation. The four word-processing libraries change together, by the one table of style names in go-fast-core (`KindOfStyle`).
  - New cases in `TestWordHeadingsAndStyles`; they failed before the change.
- **Text that a tracked change removed is struck out in Markdown** (`~~March~~`), where it stood as an ordinary paragraph; HTML had it in `<del>` already.
- **`-exclude-notes[=kinds]`** (`RenderOptions.ExcludeNotes`, `ExcludeNoteKinds`) leaves notes out of Markdown, HTML and text: comments, deleted text, speaker's notes, or only the kinds named, as in `-exclude-notes=comment,deletion`.
- **On go-fast-core v0.18.0** (was v0.16.0).

## v0.19.4 (2026-12-27)

- **`TestFlatOPCWorstCase` and `TestSpreadsheetMLWorstCase` no longer fail on a busy machine.** They compare two times, and measure up to ten times before they fail; the bound is the same.
- **Comments and names say what is so now.** Comments that named phases of the work, tests that no longer exist or people are corrected, and parameters, results and functions nothing used are gone.
- **The code is written as Go 1.26 has it.** `go fix` was run over it (`min` and `max`, ranges over numbers and the like). Nothing it gives changes.
- **The workflow that fuzzes is named Weekly.** It was still named Nightly, and has run once a week since 2026-12-24.
- **Code this library had a copy of comes from go-fast-core.** The tables of a sheet (`grid`), the parts of formulas that .xlsb and .xls files share (`formula`), the counting and wording of what was left out (`loss`), equations' parentheses (`mathtext`), the words and characters of fields (`fieldcode`), the reader that keeps a read's error (`input`), and the command's `-timeout` and held output. What the library gives is the same.
- **Office 2003 XML spreadsheets: the font of a part of a cell is read.** A run in a symbol font (`html:Face="Symbol"`) in a cell of another font gives its characters (`•` for `·`), and a run in an ordinary font in a cell whose font is a symbol font is no longer translated into Greek letters or signs.
  - New cases in `TestSpreadsheetMLValues`; they failed before the change. The test that holds .xlsx files to the same workbooks as 2003 XML now writes the fonts of runs, and all 1,774 comparable workbooks agree.
- **On go-fast-core v0.16.0** (was v0.15.3), which counts a reference to white space outside the root element of an XML file (`&#32;`) as text outside it.
- **The README is short, and what it said in detail is in `docs`**, in a file for each subject: the command, the library, how each kind of file maps, the warnings, the limits, speed. The detailed text is what it was, but for its references to other sections, which are links now.

## v0.19.3 (2026-12-26)

- Built on go-fast-core v0.15.3: a compound file whose container of short streams ends inside its last 64-byte sector is read; an encrypted document or an embedded object of this kind was not (go-fast-core #194). The output for the 2,600 files of the series' comparison is the same.

## v0.19.2 (2026-12-25)

- **`.pptx` read about 4.5% faster.** The room for a large drawing (EMF, WMF) is made at once, by the size the archive gives, when 2 MiB of it are there, and not doubled and copied as it comes; this holds for `.docx`, `.xlsx` and `.vsdx` too. A slide master whose own content is pictures alone is read once: it was read a second time for the text styles after its shapes, which only text takes from. The output is the same on 1,800 `.pptx`, `.docx` and `.xlsx` files.
- Built on go-fast-core v0.15.2, which builds the text of blocks faster. The output is the same.

## v0.19.1 (2026-12-23)

- **The number of a footnote or an endnote in a format made of a language's
  words (`ordinal`, `cardinalText`, `ordinalText`) is written in the language
  of the run that refers to the note**, as a list's label is in the label's:
  `1er`, `Un`, `Premier` in a French text. It was English whatever the file
  said.
  - New `TestWordNoteNumberLanguage`; its French cases failed before the
    change.

## v0.19.0 (2026-12-23)

- **A spreadsheet's numbers have every digit the file stores.** A cell
  was written as Excel shows it, rounded by its format: 841 for 840.582,
  with nothing in the output to say so unless `Options.Cells` was set. It
  is now `840.582`, and `29.536178%` in a cell that shows 29.54%: the
  percent sign, currency, thousands and scaling are as they were. The
  values of charts follow the same rule, in Word and PowerPoint too. Dates
  are unchanged. `Options.Rounded`, and `-rounded` in the command, give
  the numbers as before, as the cells show them.
- **Excel: the font of a run is read wherever it stands in the run's
  properties.** It was read only as the first of them, and Excel writes
  bold, size and colour before it. In a workbook with a symbol font, a
  cell in Symbol with its words in Arial was given in Greek letters
  ("Πλεασε εντερ" for "Please enter"), and a check mark in Wingdings within a
  cell of ordinary text as "ü".
  - `TestTextInSymbolFonts` has a run as Excel writes it; it failed before
    the change.
- **The name of a sheet is written in Markdown, plain text and HTML**, as a
  heading of level 2 before the sheet's first block (in plain text a line
  of its own), by go-fast-core v0.15.0. It was only in the JSON
  (`Part.Name`) and in the comments of `PartMarkers`.
- **Word: `xml:space="preserve"` on the root element of a part is
  followed.** Some programs that make a Word file of a PDF write it there
  once, and each space between two words as a `w:t` of its own with no
  mark. The spaces were dropped and the words read as one
  (`CityofPlainwell`); they are now kept, in the body, headers, footers,
  notes and comments. A `w:t` that says `xml:space="default"` drops its own.
  - New `TestWordSpaceKeptByRoot`; it failed before the change.

## v0.18.0 (2026-12-22)

- **The command writes HTML**: `-format html`, a page for one document and one page of all for several. It has what the Markdown has,
  and merged cells, underlining, the numbers of a list and the places that links lead to (go-fast-core's README, HTML).
  `-fragment` writes an `<article>` in place of a page, and with `-images files` or `data` drawings of Windows (WMF, EMF) are SVG.
- go-fast-core is v0.14.0. Its room for making pictures as the document shows them is 16 times `MaxDecodedBytes`, from 8.
- Reading a presentation allocates 64 bytes less for each slide: what v0.17.0 had added to the record of a part, and more.

## v0.17.0 (2026-12-20)

- **Pins go-fast-core v0.12.1 (from v0.10.0)**: `gofastooxml` takes its shared flags for formatting and pictures (README; go-fast-core's README, Inline Markdown, Images and Commands).
  - **Markdown has the formatting and the links of the document: `-spans` is on for it, and `-emphasis` with it.** `-emphasis=false` leaves out bold, italic and the like and keeps the links; `-spans=false` leaves out the links of text too, and gives the text as it was but for pictures and the end of a heading like `Code #`, now `Code \#`. No option brings back two things: the line of a picture with no address was `![](its ID)`, a link that led nowhere, and is `<!-- image -->` with the alternative text on the next line, as a link where the picture stands in one; and a link to a script (`javascript:`, `vbscript:`, `data:`), which `-spans` wrote, is its text alone. The Markdown a Go program gets has the formatting when it sets `Options.Spans`, and the escapes in any case; `RenderOptions.NoEmphasis` leaves both out.
  - The Markdown of the 1,372 development files grows by 0.1%, that of the 191 documents by 1.5%. In JSON only pictures change, as the next entries say.
  - **`-images files` and `-images-dir` save pictures to files, which Markdown and JSON link to.** A picture has one file, named after its bytes; nothing in the folder is ever replaced or removed; a document whose picture cannot be saved fails; nothing of it is written unless `-timeout 0` is given, where what was written before the picture stays.
  - New `TestPicturesAndFormatting` in the command.
- **The text drawn in WMF and EMF pictures is read, in Word, Excel, PowerPoint and Visio files.** It was left out without a word. It is a `note` of type `picture_text` after the picture, with the picture's place, for every value of `Options.Images`: the labels of a diagram, or the cells of a worksheet that a slide shows. A drawing that is shown many times has it once. Of 1,372 development files, 30 have 81 such notes.
  - With `ImagesNone`, these pictures are read for their text; no other picture is.
  - A drawing whose records are of EMF+ alone, that is damaged, or whose text cannot be turned into characters is counted in `input.unread_content`. Compressed drawings (`.emz`, `.wmz`) are not opened.
  - The text of a drawing is held until it is known where it goes, and what is held counts against the text the document may hold (`Limits.MaxTextBytes`); a drawing whose text is past that bound is left out, and `limit.exceeded` says of how many drawings the text is left out.
  - A context that ends while a drawing is read ends the reading with its error; what a `File` has read by then is not kept as if it were all.
- **A WMF or EMF file that paints one bitmap and nothing else is given as that bitmap**, a PNG turned as the document shows it, with `-bitmap` in its `Image.ID`. It was given as the WMF or EMF file.
- **The `MIME` of these pictures is `image/wmf` or `image/emf`**, the registered names. It was whatever the file states, mostly `image/x-wmf` and `image/x-emf`.
- **In PowerPoint and Excel, the picture of an embedded file names the file it stands for** in `Attrs["child"]`, its number in `Document.Children`, as in Word. Where `Options.ReadsChild` says that the file is read, the text drawn in its picture is left out. The label of an icon is given all the same: the file does not have it.
  - The command sets `Options.ChildReads`, asking whether the file opens. It tells whether a file opens from its directory and what its parts share, not its parts, bounding that at 256 KiB; a file whose main part is longer is not read, and the text drawn in its picture is then given twice and not lost. With `-children=false` in Markdown and text, which leaves the embedded files out, the text is given. With it, 16 of the 82 notes that the command gives of the development files (those of the embedded files among them) are left out, each of a file that is read, and of the others only the 6 labels of icons stand beside a file that is read.
  - New `TestPreviewText` and `TestReads` of the command.
  - New `TestDrawings`, `TestDrawingNotRead`, `TestDrawingHiddenFirst`, `TestObjectPictures`, `TestObjectPictureLimits`, `TestDrawingTextLimit`, `TestUnreadDrawings`, `TestDrawingStopped`, `TestDrawingTextHeld`, `TestObjectShownAsIcon`.
- **The data of an image is the picture as the document shows it, in Word and PowerPoint files.** `Options.Images` at `ImagesData` gave the picture as the file stores it: a photograph taken with the camera on its side, which the document turns upright, came out lying down. It is now turned and mirrored as the document shows it, to the nearest of the eight positions that right angles and mirrors give (go-fast-core's README, Images). A picture shown as it is stored is still the file's own bytes, but for a JPEG of printing inks (below).
  - **The ID of an image says its position** where that is not the one it is stored in: `-r90`, `-r180`, `-r270` (turned clockwise), `-m` (mirrored), `-m90`, `-m180`, `-m270` after the name of the resource. A picture shown in two positions is two images, each with its data once. A program that takes the ID for the name of a member of the file takes the position off first. `Image.Width` and `Image.Height` are those of the picture as it is shown, with `ImagesMeta` too.
  - The schema version is 0.5 (go-fast-core): `id`, `width`, `height` and `data` of an image were those of the picture as the file stores it. What cannot be given as the document shows it has the ID and the size of the picture as it is stored.
  - New warning `image.as_stored` (severity `warning`): an image is turned or mirrored in the document and its data is not, and why: its format is not decoded here (only PNG and JPEG are), it is damaged, or a limit leaves no room for it.
  - A PNG that is turned is written with the same pixels, a JPEG again at quality 92; a photograph of 8 megapixels takes about a quarter of a second as JPEG and a second as PNG. Nothing is decoded without `ImagesData`, or for a picture shown as it is stored that is not a JPEG of printing inks.
  - In Word and PowerPoint the rotation and the flips of the picture (`a:xfrm`) are followed, in PowerPoint those of the groups it is in too. A picture in Excel or Visio, or a legacy (VML) one, is given as it is stored, and a Word group's turn is not followed: none of the files looked at turns a picture so.
  - The data of a picture is with the first block that shows it, in the order of the document; that was the first one read, which in a Word file could be a later block (two development files). A part read by `File.Part` has the data of each of its pictures once, where a picture that stood in it twice had it twice.
  - New `TestPictureAsShown`, `TestPictureAsShownInGroups`, `TestPictureAsShownOnEverySlide`, `TestPictureAsStored`; they failed before the change. New `TestPictureAsShownElsewhere` (Excel, given as stored) and `TestPictureAsShownCancelled`.
- **`Image.Crop` says what a document cuts off a picture, and the picture is given whole, as before**, in Word, PowerPoint and Excel files. What is cut off was not said.
  - `Image.Crop` says what is cut off at each side, as parts of the picture stored, and the size of that picture, with `ImagesMeta` too; it is absent for a picture that is not cropped. `Image.ID`, `Image.Width` and `Image.Height` are those of the whole picture. A border that a document adds (a side below zero) is not said, a crop of less than half a pixel is none, and a picture shown in another shape than a rectangle is given as the rectangle around it.
  - Read are `a:srcRect` in the three formats and the crop of a legacy (VML) picture (`v:imagedata`) in Word. Of the development files, 37 of 185 presentations, 6 of 970 workbooks and 2 of 191 documents crop a picture.
  - New `TestPictureCropped`, `TestPictureCroppedOnEverySlide`; they failed before the change. New `TestPictureNames`: a picture whose own name ends as a turn or a crop does has `-r0` after it, so that it is not taken for another that is turned.
- **A JPEG of printing inks (CMYK) is given as an RGB JPEG** in Word, PowerPoint, Excel and Visio files, also where the document neither crops nor turns it: the data was the file's own bytes, of which few programs show the colours and some show them inverted.
  - `Image.ID` and the size are the same as before. The colours are made as go-fast-pdf makes them (`picture.Inks`), not by the profile in the file. One that cannot be decoded, or that a limit leaves no room for, is given as it is stored, with `image.as_stored`.
  - Of the development files, 1 of 185 presentations has one, and no document or workbook does.
  - New `TestPictureInks`; it failed before the change.
- **Pictures that are turned or made RGB are made several at a time**, on the workers of `Options.Workers` (go-fast-core, `picture.NewDelivery`), with up to 256 MiB for all that are made at once. `File.Parts` and `File.Part` do so too. The document and its warnings are the same with any number of workers.
  - `File.Parts` reads on while a picture is made. The parts that wait behind it are no more than those read ahead, four a worker, and have up to 64 MiB of XML (README, "A part at a time").
  - New `TestPictureAnyWorkers`, `TestPictureInLastPart`, `TestPicturePartsLeft` and `TestSheetsBehindAPicture`.
- **The picture of an embedded object, an ActiveX control or a signature line is given where only the VML drawing of a sheet or a slide has it.** Nothing was given for it, with no warning.
  - In Excel every such picture is of this kind. It is an `image` at the cell its shape begins at, `hidden` where the shape is. Notes on cells, which are shapes of the same drawing, are read from their own part, as before.
  - A picture in a group (`v:group`) is at the cell the group states, wherever in the group that stands, or at its own; where neither states a cell it has no place, and follows all that has one.
  - In PowerPoint it is of this kind where the object (`p:oleObj`) has no `p:pic` and names its shape (`spid`), as PowerPoint wrote until 2010. The image is at the object's place on the slide.
  - In PowerPoint the picture of an ActiveX control (`p:control`) is given too: the picture in it, else that of its shape in the drawing, found by the control's `spid`, at the place the drawing states.
  - With `ImagesNone`, the alternative text of such a picture is the note that other pictures give.
  - Of the development files, 13 of 970 workbooks and 7 of 185 presentations have such pictures. A sheet with nothing but notes in its VML drawing does not have that drawing read.
  - A VML drawing that many slides name is read once.
  - The pictures of a sheet's header and footer (`legacyDrawingHF`) are still not read.
  - New `TestExcelVMLPictures`, `TestPowerPointVMLPictures`; they failed before the change. New `TestExcelVMLGroups`, `TestPowerPointControls`, `TestSharedVMLDrawing`.

## v0.16.1 (2026-12-16)

- **A file that the limit on decoded bytes cuts says so, whatever the limit cut first, and its parts are cut at the same place for any number of workers** (`Limits.MaxDecodedBytes`). A file could lose pages, slides, rows or stored data to the limit with no `limit.exceeded` anywhere, where the reader that met it took it for the end of a part or for damage. Now the package itself knows that a read went over the limit; the parts are then read again in order, and the document says `limit.exceeded` where no part does ("the limit on decoded bytes (Limits.MaxDecodedBytes) was reached; what had not been read by then is left out"). `Extract`, `File.Document`, a loop over `File.Parts` with `File.Warnings` and `File.Children`, and the command say the same. A file within its limits gives what it gave.
  - What a reading that was given up had found no longer counts in the document's warnings: names that XML does not allow, references to no character and the like, in sheets that only the first reading had reached. Nor does what its embedded files took of the limits: a Word document with embedded files and stored data could give less of them with several workers than with one.
  - **`File.Children` has what the parts left of `MaxDecodedBytes`**, as it has of `MaxTextBytes` and as `Document` always did; before, it had the whole limit again. For a file near the limit, a caller who reads the parts and then calls `Children`, as the command does, now gets embedded files cut or listed as not read (`child.not_extracted`) where they came whole, with `limit.exceeded`: the same as `Extract` gives. Within a loop over `Parts`, and after one that was left early, `Children` has the whole limit.
  - An embedded file that the limit cuts or keeps from being opened (`child.failed`) has the document say `limit.exceeded` too, and the files after it are listed, not read.
  - A file that a limit cuts may be read a second time, as before: with more than one worker the parts read until then are given up where they had not been handed on, and all are read again by one worker. At most that is the time of the first reading and of one worker's together, about twice the time one worker takes. New is that this happens wherever the limit is met, so a Word document with stored data, in which only an embedded file was cut, is now read twice too. Files embedded in one another are each read twice at most, however deep, and a password in them is tried twice at most; of the first of the two readings `Options.Child` may see an error that the document does not have.
  - Passes that run on one `File` at the same time no longer cut each other short: one that meets a limit reads its parts again by itself, and `Rows`, called while another pass runs, has an opening of the file to itself. That is made once and used again: a loop over `Parts` that calls `Rows` for each sheet opens the workbook twice in all, and calls that run at once open it as often as there are of them (shared strings included), which the first calls wait for. One in which a limit was met is not used again. When no pass runs, the `File` holds one opening at most besides its own. `File.Document` says only what its own parts gave rise to, not what other parts of the same `File` did before; `File.Warnings` says all of it. With `Options.Parts` or `Limits.MaxParts` set it therefore opens the file again where something was read from the `File` before.
  - A presentation, drawing or workbook of which nothing was read before the limit says `part.failed` ("nothing was read before the limit"), not that it has no slides, pages or sheets. Custom XML whose first value does not fit the limit on text, a picture whose size could not be read for the limit, and an OLE object that holds more than is left are said to be cut; the settings part of a Word document, an Excel 4.0 macro sheet, the records of a pivot cache and the connections of a workbook that the limit cut are no longer called damaged.
  - New `TestLimitAlwaysSaid` (each format at limits on decoded bytes and on text from one too small to open the file up, read whole and a part at a time, with one worker and several), `TestGivenUpReadingCountsNothing`, `TestLimitOfOneReading`, `TestChildrenBeforeBetweenAfter`, `TestLimitOfPassesAtOnce`, `TestDocumentSaysItsOwn`, `TestRowsWithinParts`, `TestRowsOpenOnce`, `TestChainReadTwiceAtMost` and `TestChainCutAlike`. They fail on v0.16.0, `TestLimitOfOneReading` only in some runs, as the workers happen to run.

## v0.16.0 (2026-12-16)

- **An attribute note carries the display reasons the file declares for its element** (go-fast-core's README, The model, note types: "No `Display` reason of its own: it carries the reasons the file declares for the element the attribute is on, those a block of that element's content has"; README, Word, Excel and "With `ImagesNone` a picture's alternative text is kept"). The note of a picture's alternative text already did. The library's two other attribute notes had no reason, so text of an element the file declares hidden read as shown:
  - The messages of a data validation (`promptTitle`, `prompt`, `errorTitle`, `error`) are `hidden` where the cells they are for are all in hidden rows or columns, as the validation's drop-down list is, by the same code; not where only some of the cells are. On a hidden sheet they were `hidden` already, as every block of it.
  - The notes of a signature line (`o:suggestedsigner`, `o:suggestedsigner2`, `o:suggestedsigneremail`, `o:signinginstructions`) are `hidden` in a shape declared hidden and in a hidden run, where the shape's picture is.
  - New `TestExcelValidationMessagesDisplay`; `TestWordSignatureLine` gains a signature line in a hidden run and expects `hidden` on the notes of both hidden lines. Both fail on the main branch.
  - Over the development corpus (15,045 files, 0 missing, by hash, against the main branch; JSON and Markdown, each with and without `-images none`, and JSON with `Options.Cells`, with and without `-images none`): no file changes, so no note gains a reason. Its 6,696 files that are read hold 646 notes of validations, 88 of them `hidden`, all on hidden sheets, none for cells all in hidden rows or columns of a sheet that is shown; and 7 notes of signature lines, none in a hidden shape or run. The 2,735 held-out files, by hash: none changes.
  - `part.image_only` is as go-fast-core's README now words it (a part of pictures alone, whether they have alternative text or not, whatever `Options.Images` is): the code did so already, and the README says it in those words.
  - `BenchmarkExtract`, least of 4 runs by turns, main branch and this change: `large.docx` 52.2 and 51.1 ms (single), 38.5 and 39.3 ms (all); `large.xlsx` 505 and 498 ms, 148 and 151 ms; `large.pptx` 49.0 and 47.7 ms, 23.6 and 23.4 ms.
- **With `Options.Cells`, a cell that shows nothing keeps what it holds** (README, "What a cell holds besides its text"). A formula whose result is the empty string, a formula stored without a result, and a number its format shows as nothing (a format that blanks zeros) gave no entry in `Table.Cells`: the formula, the type and the stored value were lost, in `.xlsx`, `.xlsb` and SpreadsheetML 2003. Now, in the form go-fast-msbin has for `.xls`:
  - Each such cell has its entry: its formula, its type and the value stored (`0` for a zero a format blanks); a formula stored without a result has its formula and no type. Its text stays empty. A link on it is in the entry, as on any cell.
  - In a table, the entry is the table's, at the cell's place.
  - The cells outside every table make tables among themselves, found as the others are (cut along empty rows and columns), with empty text and an entry for each cell, at their place on the sheet. They take from the text budget as other tables do, and a hidden row or a hidden column declares them `hidden`.
  - The tables of the cells that show something keep their shape, the blocks a sheet has without `Options.Cells` stand in the same order with it (a note follows only a table of cells that show something), and without `Options.Cells` nothing changes.
  - Such a cell counts as a cell does: it is charged to `Extractor.MaxCells` and, while the sheet is read, to the text budget, so a sheet of such cells is cut off at a limit with `limit.exceeded` and is not kept in memory past it; a sheet cut off gives no entry past the cut. A sheet that a limit cuts off therefore holds fewer of its other cells with `Options.Cells` than without.
  - Where a file gives a cell twice, once showing something and once showing nothing, the cell that shows something is read, as without `Options.Cells`, and the place has one entry at most; of two that show nothing, the first gives the entry.
  - New `TestExcelCellDetailsOfCellsThatShowNothing`, `TestExcelCellThatShowsNothingAndTextAtOnePlace`, `TestExcelCellsThatShowNothingCountAsCells`, `TestExcelCellsThatShowNothingAreNotKeptPastTheLimits`, `TestExcelLoneCellThatShowsNothing` and `TestExcelCellsThatShowNothingMoveNothing` (`.xlsx`, `.xlsb` and SpreadsheetML 2003) fail on the main branch, and a new seed of `FuzzXlsx` (a cell given twice).
  - Over the development files (15,045 in the list, 0 missing, of which 6,696 are read and the others refused as not Office files), against the main branch (core v0.8.1), by hash: JSON and Markdown the same for every file; JSON with `Options.Cells` changes in 65 files, which gain 35,436 entries, each of a cell with no text, and lose none. 4,825 are in existing tables (34 files), and 30,611 in 201 new tables of cells that show nothing (46 files); in every one of the 65 the tables of the cells that show something are the same, in the same order. By kind: 25,803 formulas whose result is the empty string, 7,004 numbers and 2,339 results of formulas that a format shows as nothing (each a `0`), 290 formulas stored without a result. In those 65 files, the JSON with `Options.Cells` grows from 8.5 MB to 12.2 MB. The most in bytes is a GOV.UK workbook (`govuk/c36e1b7200a08957.xlsx`), from 565 KB to 2,012 KB: 13,706 cells in one new table; the most in proportion is LibreOffice's `forcepoint107.xlsx`, from 12 KB to 998 KB: its sheets have columns of formulas such as `IF(COUNTBLANK(C2)=1,"",…)` that show nothing until their rows are filled in, 6,822 cells in 29 tables. With the entries and the new tables taken out, the document read with `Options.Cells` is the document read without it in every file but two (and one that differs on the main branch too, by a count in a warning): two workbooks of ClosedXML's tests whose one sheet holds nothing but a formula stored without a result no longer say `part.no_text`, the sheet now having a table. The held-out list (2,735 files, 0 missing) holds no workbook: 12 of its files are read, none changes, and none has an entry, so it says nothing of this change.
  - Time, with `Options.Cells`, one worker, least of 7 readings, two turns each, main branch and this change: the GOV.UK workbook above 11.4 to 11.5 ms and 13.5 to 14.0 ms; `forcepoint107.xlsx` 4.5 to 4.6 ms and 5.6 to 6.0 ms. Without `Options.Cells` the same: 9.4 to 9.6 ms and 9.8 to 10.0 ms; 2.4 to 2.5 ms and 2.4 to 2.5 ms. `BenchmarkExtract` (without `Options.Cells`), one run each: `large.docx` 47.8 and 47.7 ms (single), 36.8 and 35.6 ms (all); `large.xlsx` 475 and 474 ms, 141 and 142 ms; `large.pptx` 46.5 and 46.8 ms, 23.6 and 23.0 ms.

- Tests only: `TestSpreadsheetMLReadsAsXlsx` no longer leaves out of its comparison a workbook whose only repair is to its metadata, a property date kept as written in `Metadata.Extra` (`input.repaired`, the messages of #175 alone); any other repair still does. With the corpus: 1,863 workbooks, 1,775 the same as SpreadsheetML 2003, 0 differ, 87 not comparable, as before #175. PhpSpreadsheet's `issue.2331c.xlsx`, left out with #175 (88 not comparable), is compared again and is the same. New `TestMetadataRepair`.

- Tests only: `TestXlsbAgainstPyxlsb` compares a string as pyxlsb gives it, white space at its ends included, since a cell's text is what the cell holds; it trimmed pyxlsb's string, and failed on the main branch in 4 cells of 2 workbooks of the soak set whose strings begin with spaces. Only an empty string is passed over. With the corpus: 24 workbooks, 905 cells, the same.
- **`part.no_text` no longer depends on `Options.Cells`** (README, "Excel workbooks"). A sheet that holds only cells that show nothing (a formula whose result is the empty string or that has none, a number its format shows as nothing) said `part.no_text` without `Options.Cells` and not with it, since it then has the tables of those cells. The warning states a fact about the text the sheet shows, and an option that adds details does not change it: such a sheet now says `part.no_text` with `Options.Cells` in exactly the cases it does without, in `.xlsx`, `.xlsb` and SpreadsheetML 2003, and its tables of cells that show nothing are still given. The warning's code, severity, text and location are as they were. Whether a sheet has text is decided from what it shows, not from whether it has blocks: the tables of cells that show nothing are not counted. Read a band of rows at a time (`File.Rows`), a sheet of such cells alone says it once, on its last band, which has no blocks where the rows end with a band; without `Options.Cells` nothing changes.
  - New `TestExcelSheetOfCellsThatShowNothingHasNoText` (`.xlsx`, `.xlsb` and SpreadsheetML 2003, read whole and in bands): a sheet of such cells alone gives the warning with and without `Options.Cells`, and with it its table; a sheet with one cell that shows something gives none either way. It fails on the main branch. `CheckDocument`, which every test and fuzz target of the library applies, now holds that a sheet whose only tables are of cells that show nothing says `part.no_text`.
  - Over the library's spreadsheet files (10,312 development files in the list, 0 missing: the 2,013 `.xlsx`, `.xlsm`, `.xltx`, `.xlsb` and `.xml` files of the corpus and the soak set, and the 8,299 `.xml` files of the shared corpus; 1,991 are read and the others refused as not Office files), against the main branch, by hash: JSON and Markdown the same for every file; JSON with `Options.Cells` changes in 2 files, in each of which 1 sheet now says `part.no_text` and nothing else changes: two workbooks of ClosedXML's tests (`Formulas/ArrayFormula.xlsx`, `ChangeRichTextToFormula/output.xlsx`) whose one sheet holds nothing but a formula stored without a result. With that, the sheets that say `part.no_text` are the same with and without `Options.Cells` in all 1,991 files (on the main branch they differ in those 2). The held-out list (the 2,723 `.xml` files of the shared corpus, 0 missing) holds no workbook: none is read, so it says nothing of this change.

- **`gofastooxml -cells`.** The command had no flag for `Options.Cells`; `gofastmsbin` and `gofastodf` have `-cells`. The command now has it, described as go-fast-msbin's is: "report what the cells of a workbook hold besides what they show: formulas, types and stored values". With it the JSON has `Table.Cells` with each cell's formula, type and stored value, and the tables of the cells that show nothing; Markdown and text have none of it: the renderers write no formula or value. Off by default.
  - `TestOptions` reads a workbook with and without `-cells`; `TestStreamedJSONIsTheSame` has a variant with `Options.Cells`: the JSON the command writes a part at a time is that of the document read whole, over the 6,678 files of the fixtures, the corpus and the soak set.
- **The warning of the limit on cells names its field**, as those of the limits on text and on decoded bytes do: "the limit on the number of cells (Extractor.MaxCells) was reached". The line on standard error for such a file can then name the option that raises it, `-max-cells`. The text of that `limit.exceeded` changes; its code and the document do not.
- **Pin go-fast-core v0.8.0** (from v0.7.2). What the release changes in what this library gives, each named by its entry in go-fast-core's CHANGELOG:
  - Markdown: each list item is an item, a nested one under its parent's text column (CORE-R8); footnotes are paragraphs and the escapes are core's (CORE-R2, CORE-R3); a table with no text is left out. `ExampleExtractFile` and the command's `TestMarkdownAndText` are updated for CORE-R8 (`- Status`, then `  - Milestones reached` two columns in).
  - A block of a hidden sheet that also has a hidden row or column carries a region over its whole table, first in the list (CORE-R1).
  - `xmlscan`'s `Skip` counts nothing it passes over (CORE-R11): an element nested too deep inside an element the reader passes over is no longer counted among the elements "nested too deep". `TestWordDeepTables` (383 such elements, 444 before: those in `w:tblPr`, `w:tcPr` and `w:trPr` are passed over), `TestWordDeepTextBoxes` (171, 173 before: `w:del`) and `TestDeepNesting` (a sheet whose 92 deep elements are all in an `extLst` gives no `limit.exceeded` now) are updated, and the README's figure for POI's `deep-table-cell.docx` (43,474 elements, 57,965 before).
  - Over the development corpus (15,045 files, 0 missing, by hash, against the main branch; 6,696 read and 8,349 refused by both, no exit status and no line of standard error changes): JSON changes in 4 files (3 workbooks with hidden sheets, CORE-R1; `deep-table-cell.docx`, CORE-R11). Markdown changes in 553 files, a file counted under each kind it shows: list items (CORE-R8) in 256, tables with no text left out in 174, footnotes as paragraphs (CORE-R3) in 124, escapes (CORE-R2) in 30, a blank line more or fewer beside a list or a table left out in 33. The 2,735 held-out files, by hash: none changes in JSON or Markdown.
  - `BenchmarkExtract`, least of 4 runs by turns, main branch and this pin with the changes below: `large.docx` 51.7 and 50.8 ms (single), 40.0 and 39.1 ms (all); `large.xlsx` 499 and 514 ms, 149 and 154 ms; `large.pptx` 48.2 and 47.7 ms, 24.1 and 24.2 ms. The command's processor time on `large.xlsx`, least of 12 runs by turns: 0.602 and 0.585 s. `opc.Package.HasContentType`, which walks every part of the package from this release on (CORE-R10), is asked once for a document, in its summary of active content, not for each part: a workbook of 8,000 sheets takes the command 0.090 s of processor time on the main branch, 0.095 s with the pin alone and 0.092 s with these changes (least of 8 runs by turns), and one of 2,000 sheets 0.024, 0.025 and 0.024 s; the output is the same.
- **Word list labels in the language the file states (`numbering.Lists.Language`)** (README, Word). A level numbered in words (`ordinal`, `cardinalText`, `ordinalText`) is written in the language of its run: the `w:lang` of the level's run properties, else of the paragraph mark's (its own, its character style's, its paragraph style's), else of the document defaults; French for any `fr` tag, English otherwise, as core writes them. Before, every such label was English ("First", where a French document shows "Premier"). The order is go-fast-msbin's and go-fast-rtf's; `.docx` has the document defaults (`w:docDefaults`), which `.doc` has not.
  - New `TestWordListLabelLanguage` (17 cases), `TestWordListLabelLanguageEachItem` and `TestWordListLabelLanguage2003` (Word 2003 XML); the French cases failed before.
  - Over the corpus no file changes for it: none numbers a list in words in a French run.
- **`ImagesNone` keeps a picture's alternative text as a note** (README, "With `ImagesNone` a picture's alternative text is kept"; go-fast-core's README, Options). With `ImagesNone` a picture gave nothing, and its alternative text, text its author wrote, was lost. It is now a `note` of type `attribute` where the image block would stand, with the image block's location; `Attrs["attribute"]` is the format's own name for the text: `descr` (Word, PowerPoint, Excel drawings), `title`, `alt` and `o:title` (Word), `Text` (a picture placed in an Excel cell). A picture with no alternative text gives nothing. The notes stand for their pictures: a part of pictures alone is still `part.image_only`, and a picture a Word file holds for new readers and for old (`mc:AlternateContent`) is read once, as with pictures.
  - New `TestImagesNoneKeepsAlternativeTextWord`, `...PowerPoint` and `...Excel`, which compare what `ImagesNone` gives with what the default gives, block by block; all failed before. `TestWordImages`, `TestWordSignatureLine` and `TestPowerPointPictures` updated.
  - Over the development corpus read with `-images none`, 338 files change against the main branch: 328 gain notes (1,160 notes: `descr` 1,069, `alt` 48, `o:title` 43). Read with pictures and with none, the 6,696 files that are read give the same blocks, image blocks with alternative text apart, in all but 6, where a picture with no alternative text stood between blocks that the reader orders or joins by what lies between them (4 presentations, 1 document, 1 embedded document), as on the main branch. Held-out: 1 file changes (a Visio drawing, next entry), none has such a note.
- **`ImagesNone`: the note of a picture carries the picture's display reasons** (the same in every library of the series; README, as above). A picture declared hidden, in a hidden drawing or in hidden text gives a note with `hidden`, as its image block has: the one attribute note with a display reason. An alternative text that is empty or all white space gives no note, and nothing else of the picture (where it links to, its name, its size) is carried over.
  - The three tests above compare each note's display reasons with the image block's, and `TestWordSignatureLine` expects `hidden` on the note of the hidden drawing; all four failed before. New cases: a picture in a hidden run, descriptions of white space alone.
  - Over the corpus: 56 of the 1,160 notes of the development files carry a display reason, each the image block's; the held-out files have no such note.
- **Visio: no image blocks with `ImagesNone`.** The Visio reader gave its image blocks whatever `Options.Images` was. With `ImagesNone` it gives none now, and a page of pictures alone is `part.image_only` as before. The reader reads no alternative text of a Visio shape, so there is no note.
  - New `TestImagesNoneVisio`; it failed before. Over the corpus, with `-images none`: 3 development drawings change (36 image blocks fewer), 1 held-out drawing.
- **PowerPoint: a layout's or master's picture counts for its slides with `ImagesNone`.** A slide whose only content is a picture its layout or master puts on it was `part.image_only` with pictures and `part.no_text` with `ImagesNone`; it is `part.image_only` with both, as go-fast-core's README has the warning reported whatever `Options.Images` is.
  - New `TestImagesNoneLayoutPicture`; it failed before. Over the development corpus, with `-images none`: 9 slides of 6 presentations.
- `FuzzDocx` has a seed with list labels in a stated language and reads each input a second time with `ImagesNone`, where it checks that no image block is given.
- **Pin go-fast-core v0.8.1** (from v0.8.0). The release changes nothing this library gives: its documentation, the speed of `xmlscan`, through which every part is read here (the duplicate-attribute check, CORE-R6; a start tag, `Skip` and `AppendText` at what they cost before v0.8.0), and a new package, `langid`, which this library does not use. No code and no test changes here.
  - Over the corpus, the soak set, the fixtures and the shared corpus's Visio and XML files (16,084 development files), the shared corpus's held-out Visio and XML files and the Common Crawl sample of `bench/batch` (5,076 files, compared by hash), 0 files missing, against the main branch, as JSON, as Markdown and as JSON with `-stored -spans -unused-masters`: no file changes, in its output, in its messages or in its exit status. Of the development files 6,696 are read and 9,388 refused by both (the 9,335 XML files, which are of other formats, and 53 others), of the others 1,991 and 3,085; no file that is read gives an empty output.
  - `BenchmarkExtract`, one run each, main branch and this pin: `large.docx` 49.0 and 48.0 ms (single), 36.9 and 35.7 ms (all); `large.xlsx` 488 and 478 ms, 120 and 123 ms; `large.pptx` 45.8 and 45.2 ms, 16.9 and 17.2 ms. User-space instructions of the command with one worker, JSON, least of 5 runs by turns: `large.docx` 941.5 and 940.7 million (0.08% fewer), `large.xlsx` 12,352 and 12,230 million (0.99% fewer), `large.pptx` 929.5 and 923.5 million (0.64% fewer).
- **A failed read reports its cause and `ErrMalformed`.** When the input cannot be read (a disk or a connection that fails), `errors.Is` and `errors.As` find the reader's own error in the error `Extract` returns, beside `gofastcore.ErrMalformed`; it was in the message only. The message is the same, but where the failed read made the package look cut short or of another kind: it has the reader's error in place of that. When the read fails because the context is done, the error is the context's alone, where it was `ErrMalformed`. It is so in every library of the series.
  - A read that fails once the package's directory is read is damage to the part it was in, as before: what was read is given, with a warning.
  - New `TestReadError`; it failed before the change.
- **The text of a slide's older comments counts against `Limits.MaxTextBytes`.** It was not counted, so that a presentation could hold more than the limit; that of threaded comments was. The comments there is room for are given, and the slide is cut off there with `limit.exceeded`, as at any other block.
- `TestRowsMemoryDoesNotGrowWithTheSheet` measures what is live as a band is begun and all that is allocated for it, and no longer the size of the heap: its result is the same whenever the collector runs (it failed with `GOGC=off`).
- **Pins go-fast-core v0.10.0 (from v0.9.2)**, which brings the default limit on text that grows with the size of the file, `Document.WriteJSON`, and the command's options in the line on standard error. What each changes here is said in an entry of its own.
- **Pin go-fast-core v0.9.1** (from v0.8.1), and take up what v0.9.0 and v0.9.1 change for this library: the entries below, one for each.
  - Over the learning files (1,382: the development files of the benchmark sets, 0 missing), the soak set (6,895 files, 0 missing) and the held-out files (1,411, 0 missing, counted only), against the main branch, by hash, exit status and message, as JSON, as JSON with `-spans -cells -unused-masters` and as Markdown with `-stored -furniture -loc-markers -part-markers` (29,064 readings a side), at the default limits: 26 files change, 3, 18 and 5, each by one entry below (15 by the first, 11 by the third); no exit status changes, no file that is read gives an empty output, and no file loses a character of text that is not white space. No file that was refused is read now: core's `ziprecover` reads more archives that are cut short, and none of these files is one. No path changes: no part of these files has a control character in its name. No file reaches the text limit of 256 MiB, so none changes by what a row and a detail now cost.
  - The same files with `-max-text-bytes 20000`, as JSON and as JSON with `-spans -cells -unused-masters` (19,376 readings a side), to see the rows and details counted: 797 files change (416, 200 and 181), and no exit status. With the detailed output, 96 files reach the limit that did not (45, 27, 24), and every file that gives fewer strings, and is the same at the default limits, says that the text limit was reached; 684 files only give less (345, 170, 169). 81 files that are the same at the default limits (70 learning, 11 soak) give less and also some strings they did not: a sheet's tables are made once its rows are read, from its last band of rows to its first, and can take more than was counted while the rows were read (tables side by side take a row's cost each, and a table the cost of every cell of its grid, filled or not); where that is past the limit, the table the limit ends in is one above those kept, left out or cut short. With rows costing more it is another table: a title or a table the limit left out before is given, and one below it is not. This is the main branch's way at the limit too: of the 385 learning files that change as JSON, 117 keep a table on a sheet below one that is left out, and 129 do now. Taking `RowCost` and `DetailCost` as 0 in this code gives, at `-max-text-bytes 20000`, the readings of this library on core v0.9.0 with every other entry here, but for one presentation (`a:buAutoNum`, below): the files change at that limit by what rows and details now cost. 1 presentation only gives more, a row of a chart's table: a chart takes the room of its rows before their text, and fewer rows are asked for. With the plain output, 3 Visio drawings give the same strings in another order, as the shapes held while a page is read reach the limit at another shape, and 2 workbooks give the same and say it in the other of a sheet's two sentences ("reading stopped inside a table, which has its rows up to row 8", where it was "the table is cut off after its row 8").
  - `BenchmarkExtract`, in instructions per operation, counted by the processor (`perf_event_open`; the machine has no `perf` tool), median of 3 to 7 runs by turns, against the main branch: `large.docx` -0.5% with one worker, +1.8% with all; `large.xlsx` +0.26% and +1.9%; `large.pptx` +0.5% and +0.06%. With all workers the counts of one side differ by up to 4% from run to run (threads that wait for work count too); with one worker by less than 0.3%. The workbook's 0.26% with one worker (29 million instructions of 11,384 million) is the trimming of a number cell's raw text with `clean.TrimSpaceBytes`, which keeps a U+0085, where it was `bytes.TrimSpace`: the same code with `bytes.TrimSpace` there takes 24 million fewer. The main branch's code on core v0.9.1 takes what it took on v0.8.1 (11,382 and 11,384 million), and the 0.7% of time measured when v0.9.0 was pinned was mostly what two runs of one side differ by. A document allocates what it did: 48,694 to 48,698 allocations for the Word document, 982 to 993 for the workbook and 211,637 to 211,672 for the presentation on every side.
- **A character from U+0080 to U+009F is read as the windows-1252 character it stands for, counted and flagged** (go-fast-core's README, "U+0080 to U+009F"; core #155). These code points are control characters in Unicode, and in files they are nearly always windows-1252 bytes written as if they were code points: U+0092 for an apostrophe, U+0096 for a dash, U+0085 for an ellipsis. They were removed, and counted in `text.control_characters_removed` with every other control character. Now each is read as its windows-1252 character, and the five with none (U+0081, U+008D, U+008F, U+0090, U+009D) as U+FFFD, in every text this library gives: body text, cells, shared strings, names, properties, notes, alternative text.
  - New `text.c1_read_as_windows_1252` (warning), in core's words (`C1ReadAsWindows1252Message`), on the part whose text it is, and on the document for its properties and for what belongs to no one part (shared strings, custom properties, a template's building blocks): how many were read so and how many replaced. `text.control_characters_removed` no longer counts them, and its message is core's too (`ControlCharactersRemovedMessage`): "1 control character with no meaning as text was removed from the shared strings" where it was "1 in shared strings".
  - Text that was cleaned and not counted is counted: the titles of a presentation's outline, the names of slides, sheets, authors, styles, number formats, pivot fields and items, table columns, the alternative text of shapes, the record sets and comments of a drawing, macros and custom XML. Their counts are said on the part with "names and values". Not counted, as core gives no count for them: the names and addresses kept within a bound (`clean.Label`, `Name`, `Address`), the text of a list level, the sheet names of a SpreadsheetML 2003 index, the items of a binary workbook's pivot cache and the alternative text of a picture in a cell.
  - U+0085 is an ellipsis now, and no longer white space: raw text is trimmed and split with go-fast-core's `clean.TrimSpace`, `TrimSpaceBytes`, `Fields` and `IsSpace` (Unicode's white space less U+0085; core v0.9.1) wherever this library trimmed or split it with the standard library's, so that an ellipsis at an end of a field code, a reference, a format code, a header or a cell is kept. Core's `headercode.Text` keeps it too. A number followed by one is not read as the number (a chart's value: new `TestChartNumberBesideU0085`), and the ranges of a data validation are not split at one (new `TestRangesNotSplitAtU0085`, which fails before the change).
  - Counted where the text is given: a document property that is not read, a page count, and a custom property that is not given (one with no name, one past the 256 kept) raise no count, and a value cut at its bound counts the characters kept.
  - A cell's text given as written (`Options.Cells`) follows `clean.Verbatim`: a line end written as a lone carriage return, a form feed, a vertical tab or U+2028 is a line feed, where it was removed.
  - New `TestWordC1ReadAsWindows1252`, `TestExcelC1ReadAsWindows1252`, `TestPowerPointC1ReadAsWindows1252` and `TestVisioC1ReadAsWindows1252`, which hold a U+0085 at an end of a field code, of a cell and of a shape's text; they fail before the change.
  - Over the files above: 15 files change by this entry. 10 hold such characters, 61 of them in all (1 learning file with 1; 8 soak files with 58; 1 held-out file with 2): 25 are read as their windows-1252 character and 34 replaced by U+FFFD in the 9 files that may be opened, each with the warning. A surname written `O`, U+00C2, U+0092, `Connor` was given as "OÂConnor" and is "OÂ’Connor"; a range of pages written with U+0096 was "95107" and is "95–107"; Cyrillic text stored as UTF-8 bytes, one code point for each byte, lost every byte from 0x80 to 0x9F, and keeps those windows-1252 has a character for. 3 files change only in the words of `text.control_characters_removed`, and 2 binary workbooks gain it for 6 control characters in names and values that were removed and not counted.
- **A name that is cut is counted as it is written, and reported where core says it was cut.** go-fast-core v0.9.0 bounds what `clean.Label`, `Name` and `Address` return, and says a cut exactly when something other than white space was left out. This library counted the bytes left out on the bytes read: a name of 1,400 characters U+0080 was cut and not reported, one of 3,000 was said to leave 1,904 bytes out where 4,905 are, and a name followed past its bound by control characters alone, which is not cut, was reported cut. The count is core's own form now (`opc.Package.Label`). Every charge to the text budget was read: each charges the cleaned text, none the bytes read, and nothing changes there.
  - New `TestCutNamesCountedAsWritten`; it fails before the change. No file above changes by this entry.
- **A label number in a numbering format that is not known is counted and flagged** (go-fast-core's README, `numbering`; core #158). Such a number is written in decimal, and was so silently: the third item of a list numbered in Hebrew letters has the label "3.". New `text.numbering_format_unknown` (warning), in core's words (`numbering.UnknownFormats`): "3 label numbers in the numbering format "hebrew1" were written in decimal, as the format is not known". Only the numbers of labels given are counted, of list items, numbered headings and notes; a numbered paragraph that counts in its list and gives no label is not, nor are the labels of a table row that is not given (the row the text limit is reached in, a row deleted with its change tracked). The body says it once; the stored part says it for a template's building blocks. No label changes.
  - WordprocessingML 2003 gives a level's format as a number (`w:nfc`), and every code this library did not list was read as `decimal`: nothing could be flagged, and two formats core writes as they ask were written in decimal (9, `chicago`; 18, `decimalEnclosedCircle`). The names are core's now (`numbering.FormatOfCode`, v0.9.1; [MS-OSHARED] 2.2.1.3): each code from 0 to 59 has the name `w:numFmt` has for it, 255 is `none`, and any other is `nfc` and the code (`nfc60`), flagged as not known. A value that is no number is `nfc` and the value as written (`nfcx`), flagged likewise, the form go-fast-rtf gives a code it has no name for; an empty value is `decimal`, as a level with no `w:nfc` is.
  - **The automatic numbers of DrawingML's list items (`a:buAutoNum`) are flagged too.** A scheme this library does not write as it asks was written in digits with a full stop, silently. The label of a list item of a slide's shapes or of a shape on a sheet is now counted under the scheme's name: each slide and each sheet counts its own, and the document says it once, in `Document.Warnings`, the parts joined in their order (`numbering.UnknownFormats.AddAll`), so the warning is the same for any number of workers. 19 of the 41 schemes are written as they ask (`dml.KnownScheme`). Text that is given no label raises no count: a cell of a slide's table, SmartArt text, speaker's notes, what a layout or a master puts on every slide. `circleNumWdBlackPlain` has its numbers in black circles (U+2776 to U+277F, U+24EB to U+24F4), where it had the white ones of the other two circle schemes.
  - New `TestWordNumberingFormatUnknown`, `TestWordML2003NumberingFormatUnknown`, `TestWordNumberingFormatUnknownInRowsLeftOut`, `TestPowerPointNumberingSchemeUnknown`, `TestExcelNumberingSchemeUnknown` and `TestKnownScheme`; they fail before the change.
  - Over the files above: 11 files gain the warning and nothing else. 10 are Word documents (7 soak files, 3 held-out), with 120 label numbers in the 7 that may be opened: Chinese, Japanese and Korean counting formats (`ideographTraditional`, `ideographZodiac`, `ideographLegalTraditional`, `taiwaneseCountingThousand`, `koreanDigital2`), Hebrew (`hebrew1`, `hebrew2`) and Arabic (`arabicAlpha`, `arabicAbjad`). 1 is a presentation of the soak set, with 1 number in `ea1JpnKorPeriod`. No file changes by the numbers in black circles.
- **A part's name with a control character is a path, with the character escaped** (go-fast-core's README, "A name with a control character is a path with the character escaped"; core #159). Such a part gave no path: the body's `Part.Path` was empty, its blocks and its notes had no `loc`, and a file embedded under such a name no `source.origin`. The name is now given as `gofastcore.PathEscape` writes it (`word/docu%C2%80ment.xml` for a name with U+0080), and `gofastcore.PathUnescape` gives the name back. A name with no control character is the same bytes as before, percent signs included. Only a name that is not valid UTF-8 still gives no path.
  - `TestPartNamesWithControls` pins the path of the body, of a footnote and of an embedded file, and that each unescapes to the member's name; it fails before the change. No file above changes by this entry.
- **A row of a table and a cell's detail count against the text limit** (go-fast-core v0.9.1: `RowCost`, 48 bytes; `DetailCost`, 24). A table took 128 bytes for its block and 16 for each cell, so a row with no cell took nothing and a row of one empty cell 16 bytes, whatever a row holds; and a cell's detail (`Options.Cells`) took its strings alone. A file of rows that say nothing, or of cells that are numbers, was read to far more memory than the limit is meant to allow. Every table now takes 48 bytes for each row, in all four formats (Word, slides, sheets and their pivot tables, charts, Visio's shape data, sections, record sets and connections), and every detail 24.
  - Measured with core's `limittest.CheckRows` and `CheckDetails` (new `TestRowsTakeTheirCost` and `TestCellDetailsTakeTheirCost`; both fail before the change, with 38 findings). A Word table of 2,097,152 rows of one empty cell, at a limit of 4 MiB: 262,136 rows were kept, 65,534 are; of 2,097,152 rows with no cell, 904 MiB were held while reading, 41 MiB are. A sheet of 524,288 cells that are numbers, read with their details at 4 MiB: the tables cost 21,957,852 bytes by `limittest.TableCost`, and now 4 MiB or less (47,125 rows kept).
  - A document under the limit reads as it did. One that reaches the limit is cut earlier than it was, by the rows and details now counted: see the first entry for the files that change with `-max-text-bytes 20000`.
  - On a sheet with tables side by side, the rows are read before the tables are made, and what is counted while reading is the least the tables can take. At the limit the table made first keeps the rows read and the next is cut short ("the table is cut off after its row 82; reading stopped inside a table, which has its rows up to row 113"), where the two were cut at the same row; later tables are left out, as before. `TestTextLimitInTwoTablesOfASheet` pins it, and that the document costs no more than the limit.
- **The library's own bounds on a value hold for the text given.** A document property's value (64 KiB), a custom property's name (4 KiB), a field code (64 KiB), a formula (32 KiB) and a list label (64 bytes) were cut to their bound as read and cleaned after. Cleaning reads a code point from U+0080 to U+009F, two bytes, as a windows-1252 character of up to three, so a title of 64 KiB of them was given at 96 KiB. Each is held to its bound after cleaning too (`warn.CleanBounded`), cut where a character starts and counted as cut, once.
  - A formula was cut at 32,768 bytes wherever that fell: inside a character, the cut made U+FFFD and counted bytes that are not UTF-8, which the file does not have. It is cut where a character starts.
  - The code of a field written in one piece (`w:fldSimple`), an attribute, was given whole; it is held to the field code's 64 KiB.
  - New `TestBoundsHoldAfterCleaning`, `TestFormulaBoundKeepsCharacters` and `TestCleanBounded`; they fail before the change. No file above changes by this entry.
- **Other changes of core v0.9.0 and v0.9.1.** The stored kind `outside_parts` is for messages with attachments outside their parts (go-fast-email); this library has no such content and does not give it. `ziprecover` reads more archives that are cut short: no test here pins one, and no file above is read that was refused. `internal/space`, which this library wrote for white space less U+0085 while it was pinned to v0.9.0, is deleted for core's `clean` functions, with its test (core's `TestSpaceIsNotU0085` is the same).
- **The help of the flags the go-fast commands share: the reference sentences.** The commands word the flags they share differently (`-spans`, `-images`, `-password`, `-max-decoded-bytes`, `-max-input-bytes`). This is the first re-pin of the round to core v0.9.0, and these are the sentences the other commands take, changing only what is their format's own (a default, what a picture's block carries, what is embedded). Two of this command's change:
  - `-images`, was: "pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no blocks for them; their alternative text is kept as notes)". Is: "pictures: meta (a block for each, with its place, size and alternative text), data (their bytes too) or none (no block for a picture; its alternative text is kept as a note)", as gofastmsbin and gofast word it: one picture, one note.
  - `-max-decoded-bytes`, was: "decompressed bytes read from a file (0: the default, 2 GiB; -1: no limit)". Is: "decompressed bytes read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit)": the limit is one budget for a document and what it embeds, as `-max-text-bytes` says of its own.
  - `-format`: "what to print: json, markdown or text".
  - `-o`: "write to this file instead of standard output".
  - `-spans`: "report bold, italic and the like, and links, as spans".
  - `-password`: "password of an encrypted file, and of encrypted files embedded in it".
  - `-max-text-bytes`: "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB; -1: no limit)"; a command whose format embeds no file: "bytes of text a document may hold (0: the default, 256 MiB; -1: no limit)".
  - `-max-input-bytes`, which this command does not have: "size of a file read (0: the default, 256 MiB; -1: no limit)", with the command's own default.
  - `-workers`: "sheets, slides or pages read at a time (0: one for each CPU)", naming what the format reads side by side.
  - `-quiet`: "say nothing about files that were read; failures are still reported". `-version`: "print the version and exit".
  - New `TestSharedFlagHelp` pins the sentences this command has; it fails before the change.
- **Excel: `_xHHHH_` escapes in page headers, footers and sheet names are decoded.** A sheet's `oddHeader`, `oddFooter` and the other four, and a sheet's `name`, are text of the type cell text has (ST_Xstring), where `_x000D_` is a carriage return; only cells and shared strings were decoded, so the header a sensitivity label writes read `OFFICIAL#_x000D_`. They are decoded before the header codes are read, and a sheet's name before it is cleaned; through the name, a defined name local to the sheet. `_x005F_x000D_` is the literal `_x000D_`. The names SharePoint gives custom properties (`Information_x0020_Type`) are not such text and stay as written.
  - New `TestExcelEscapesInHeadersAndSheetNames`; it failed on the main branch.
  - Over the 788 development files and the 569 benchmark spreadsheets and presentations (0 missing), against the main branch: 571 header and footer blocks change in 18 workbooks, and one more workbook's sheet name with the defined name on it; the only words that leave any output are the escapes themselves (`_x000D_` 571 times, `_x000a_` once).
- **A table the text limit ends in keeps the rows read whole** (README, "A table the limit ends in"). In a Word document and on a slide a table's cost was taken when the table had been read to its end, so a table the limit (`Limits.MaxTextBytes`) ended in was lost whole, with everything read of it. The cost is now taken row by row as the rows are read: the row being read when the limit is reached is left out, and the table is given with the rows before it, in a Word document with a location that ends at its last kept row. The warning says which row is the last, in go-fast-xml's words: "the limit on text (Limits.MaxTextBytes) was reached; the table is cut off after its row N; the document is cut off there" (a slide: "the slide is cut off there"). A sheet says the same of a table it had to shorten, and, where reading stopped at the limit with every row read kept, "reading stopped inside a table, which has its rows up to row N; rows after it, if the file has any, are not read; the sheet is cut off there"; several tables of one sheet are named together, "N tables are cut off: after their rows a, b, in the order of their blocks". A table read whole costs what it cost. Reading a band of rows at a time (`File.Rows`) is not bounded by the text limit and is as it was.
  - New `TestTextLimitInATable` (Word, PowerPoint and Excel, four limits each for the first two; whole rows only, the cost within the limit, the same document for 1 and 8 workers) and `TestTextLimitInTwoTablesOfASheet`; they failed on the main branch.
  - Over the same files: one development workbook, which reaches the default limit, changes its warning's words and nothing else.
- **Word: a `SYMBOL` field with no result text gives its character**, as go-fast-rtf gives it. The field's instruction names the character (`SYMBOL 183 \f "Symbol"`), and Word may save no result for it; the field then read as nothing. Where the field has no result text (no separator, an empty result, `w:fldSimple` with no run), its character is text where the field stands: with `\f` naming Symbol, Wingdings, Wingdings 2, Wingdings 3 or Webdings, the character the font draws for the code; else with `\u` the code point; else with `\j` the code in code page 932; else the byte in windows-1252. A field that has result text keeps it, and the note with the field's instruction stays.
  - New `TestWordSymbolFieldWithNoResult`; it failed on the main branch.
  - Over the same files: no output changes.
- **Embedded files are listed up to 4,096 for a document.** The only bound on a document's children was the archive's member count (100,000 by default), where go-fast-msbin, go-fast-rtf, go-fast-odf and go-fast-pdf stop at 4,096. Past 4,096, counted over the whole document, embedded files are neither listed nor read, and the document says so with `limit.exceeded`: "embedded objects past 4096 were not listed (N objects)". `File.Children` and `File.Warnings` say the same.
  - New `TestEmbeddedObjectsCap` (a Word document and a presentation with 4,096 and with 4,300 embedded files, read whole and by parts); it failed on the main branch.
  - Over the same files: no output changes.
- **Blocks at no cell and in no box record where they are in the file.** A sheet's page headers and footers, a slide's speaker notes and comments, a content control's `choices` note and every block of the stored part had no location. They now have one in the form go-fast-odf gives an element's: `loc.path` with `loc.offset` and `loc.length`. A page header or footer has the bytes of its element in the sheet's part; the blocks of a notes page those of their shape's element in the notes page's part, and a slide's block whose shape has no box those of its shape in the slide's part; a comment those of its `cm` or `reply` element; a content control's `choices` note and `checked` block those of `w:sdtPr`; a chart sheet's blocks the sheet's drawing part. In the stored part a defined name has the bytes of its `definedName` in the workbook's part (a binary workbook's: the part), a custom property those of its `property`, a document variable those of its `w:docVar`; custom XML data, a VBA module and an Excel 4 macro sheet have their part. No text changes. The README said that every block of a sheet has `loc.range`; it now says which blocks have it and what the others have.
  - New `TestPlacesOfHeadersNotesAndStoredContent`; it failed on the main branch. `TestFlatOPCReadsAsItsPackage` holds the new locations of a package and of its Flat OPC form to the same bytes (6,615 files, 6,490 compared, 0 differ).
  - Over the same files: 18,421 blocks in 477 files gain a location and change in nothing else: 632 page headers and footers, 315 speaker notes, 2 comments, 3 `choices` notes, 17 blocks of chart sheets, 25 other blocks of slides and notes pages, and in the stored part 16,050 defined names, 992 custom properties, 265 blocks of custom XML data, 109 macro modules and 11 document variables. No block of the 1,342 files that are read is then without a location. Of the 1,411 held-out Word files, 272 gain locations (1,560 blocks) and change in nothing else by it.
- **Word: the entry chosen in a legacy drop-down form field is read.** A `FORMDROPDOWN` field has no result text: its choice is an index in its data, and it read as nothing, while the README said that what is chosen is the text the document shows. The entry `w:ddList/w:result` names (counted from 0), else the one `w:default` names, else the first, is now text where the field stands. The `choices` note stays; a field with result text keeps it; an entry the list does not have, or one with no text, gives nothing.
  - New `TestWordLegacyDropDownChosenEntry`; it failed on the main branch.
  - Over the same files: no output changes.
- **When a document was last printed is in `Metadata.Extra["printed"]`.** `cp:lastPrinted` of the core properties, and `o:LastPrinted` of Office 2003's XML formats, were not read. They are kept under `printed`, go-fast-rtf's key, as the file writes them (`2026-03-01T09:21:44Z`); a value that is not a date that can be read is kept as written too, with the warning the other dates have ("the cp:lastPrinted of the core properties is not a date that can be read; it is kept as written in Metadata.Extra["printed"]"). The core properties' `dc:identifier` is kept under `identifier`, go-fast-html's key for an e-book's. `cp:version` is still not read: no library of the series names a key for it.
  - New `TestPropertyLastPrinted` (`.docx`, SpreadsheetML 2003 and WordprocessingML 2003); it failed on the main branch.
  - Over the same files: 264 files gain `printed` and 2 `identifier`; of the 1,411 held-out Word files, 631 gain `printed`.
- **README: white space at the ends of a `w:t` is dropped unless the element marks it.** The reading is ECMA-376's (part 1, 17.3.3.31) and was said only in the Excel section; the Word bullets now say it. No code changes.
- **Text typed in a notes page's date placeholder, and between a Word document's text and its notes, is read.** On a notes page the date placeholder was skipped whole: text an author typed there in place of the date field was lost. The date field (`a:fld`), which PowerPoint fills in when it prints, is still not read; typed text is read as notes. In a Word document, text typed in the separator of the footnotes or endnotes, their continuation separator or their continuation notice ("(footnote continued on next page)") was skipped as layout; it is now given as `footer` blocks after the document's footers, each with the bytes of its paragraph in the notes part, as typed, a row of underscores too. The line Word itself draws there gives nothing. go-fast-rtf and go-fast-msbin do not read theirs.
  - New `TestPowerPointNotesDateTypedIsRead` and `TestWordNoteSeparatorText`; they failed on the main branch. `TestPowerPointNotesAreTheTextOfEveryShape` had typed text in its date placeholder and expected nothing of it; its date is now a field.
  - Over the same files: 1 presentation gains 1 note, the only Markdown that changes, and 3 Word documents gain 5 footer blocks; of the 1,411 held-out Word files, 1 gains 3.
- **"1 part", "1 sheet", "1 slide"** in the error that a range of parts selects nothing (`File.Document`, `File.Part`, `File.Rows`), which said "the workbook has 1 sheets".
  - New `TestNoPartsSelectedCountsInWords`; it failed on the main branch.
- **A sheet read a band of rows at a time no longer loses what its last rows count.** Where the rows after the last band handed on gave no block (rows that hold only formulas stored without a result, which give no cell without `Options.Cells`), what was counted while they were read was dropped: `table.formula_no_value`, and in the same way `table.region_split`, `text.control_characters_removed` and `text.unmapped_glyphs`, where the sheet read whole says them. The last band, a part with no blocks if need be, now says them. Reading a sheet whole is unchanged.
  - New `TestRowsLastBandWithoutBlocksKeepsItsCounts` (two rows of numbers, then two of formulas without a result, in bands of 1, 2, 3, 4 and 10 rows: the two formulas are said whatever the band, as the sheet read whole says them); it failed before the change for bands of 1 and 2.
  - Over the corpus's workbooks (464 files of up to 3 MB, 1,273 sheets, in bands of 25 rows): no sheet ends in such rows, so none changes; the warnings of formulas without a result add up to the whole sheet's count on every one.
- **The tables of a sheet take the text limit in the order in which they are given** (README, "A document holds at most `Limits.MaxTextBytes` of text"). Where a worksheet holds several tables, they were charged to the text limit (`Limits.MaxTextBytes`) in the order in which they are found: the declared ones first, then the bands of rows between empty rows from the last to the first, then, with `Options.Cells`, those of cells that show nothing. Where the limit was reached, a table near the top could be missing or cut short while one below it was given whole. The tables are now found first and then written in the order of their blocks, by first row and then by first column: what a limit leaves of a sheet's tables is their beginning, up to one cut. The same change in go-fast-ooxml and go-fast-msbin. Nothing changes where the limit is not reached.
  - New `TestTablesOfASheetTakeTheLimitInOrder` (declared tables, tables side by side, tables of cells that show nothing, at limits from 1 byte to the cost of the whole sheet); it failed before ("limit 596 of 4228: block 0 is C7:C7 and not A1:B5"); `TestTextLimitInTwoTablesOfASheet` has the cut in the second of two tables side by side, where it was in the first.
  - Over the files of the corpus with the command, against the main branch, by hash, exit status and message, 0 missing: the learning files (1,382), the soak set (5,873 Office files) and the held-out files (1,411, all Word, counted only). At the default limits, as JSON, as JSON with `-spans -cells -unused-masters` and as Markdown, no file changes, by this entry or another here. With `-max-text-bytes` at 20000 and at 100000, as JSON (the learning and held-out files) and as JSON with the same three options, no exit status changes, no held-out file changes, and 212 learning files and 54 of the soak set do: 185 and 44 by this entry, 33 and 4 by the next, 3 and 9 by the one on charts, 3 and 3 by the one on cleaning (a file can change by several).
  - Every document of the learning files that reaches one of these limits, against the same one without a limit, cell by cell: 150 of the 452 that reach 20000 bytes, and 79 of the 245 that reach 100000, had a table missing or cut short above one that was given (154 of 475 and 91 of 268 with the three options); none has now, and every cell given has the text it has without a limit. Where the rows below the cut join what is above into one table, the rows read can be several tables (5 files at most): they are in their order, and the last is the one cut. The headers, comments and pictures of a sheet take the limit after its tables, as before, so where it is reached one above the cut can be missing.
- **Nothing follows a sheet the text limit cuts off.** Where the reading of a sheet's rows stopped at the limit, the room left was less than the next row takes, and a comment of the sheet or the table of a later sheet small enough for it was still given after the cut. The limit is now reached there for all that follows, as it is where a table is cut off. The same change in go-fast-ooxml and go-fast-msbin.
  - New `TestNothingFollowsASheetTheLimitCuts`; it failed before.
- **A chart's table keeps the rows there is room for, and a row that is not given takes nothing.** The room of a chart's rows was taken for as many as could fit with no text in them, and their text after that: where the text ended the table sooner, the room of the rows left out was not given back, and the ranges of its columns (`Table.ColLocs`) or its attributes found no room, or were given past the limit. The block is now charged first, with its attributes and ranges, and then each row with its cells and its text, and the table ends before the first row that does not fit. The limit is then reached, as everywhere else, and nothing follows; before, what came after the chart could still be given. The same change in go-fast-ooxml and go-fast-msbin.
  - New `TestBlocksKeepTheRowsThatFit` (limits from 1 byte to the cost of the whole chart); it failed before.
- **What cleaning counts is the text that is given, once** (README, "A code point from U+0080 to U+009F"; go-fast-msbin's rule). `text.control_characters_removed` and `text.c1_read_as_windows_1252` counted characters where text was read: those of a paragraph, a table row, a cell or a shape the limit left out, of a note no text refers to, of a table row a tracked change deleted, of a header given already, and of every shared string of a workbook, given or not. They now count where a block gives the text. A shared string is counted once for the document, where a cell that is given first gives it. A formula is counted with each cell that gives it, one shared by several cells too, where it was counted once, as read. The name of the author of a Word or PowerPoint comment is counted with each comment that gives it, in the warning of the part that gives the comment, where it was counted once for the document. A number format's code and a custom property are counted as before.
  - New `TestCleaningCountsTextGiven` (Word, `.xlsx`, `.xlsb`, PowerPoint and Visio, without a limit and at limits up to the size of each, with 1 and 4 workers) and `TestExcelSharedTextCountedOnceWhereGiven`; both failed before (a Word document at a limit of 1 byte counted 10 characters and gave 1).
  - Cost, in instructions: 0.4% more over 499 workbooks read by the command; within the noise on the large generated document and presentation.
- **Excel: less work for a cell that is a number.** The white space around a number (`clean.TrimSpaceBytes`) is looked for only where the first or the last byte can be some: 1.2 ns a cell instead of 2.4, and 0.3% fewer instructions over a workbook of two million cells. The large generated workbook takes 0.9% fewer instructions with this entry and the others.
  - New `TestTrimNumber`: the same result as go-fast-core's.
- **Pins go-fast-core v0.9.2** (from v0.9.1), which changes only the test package `limittest`: it measures under the collector's default settings, whatever `GOGC` and `GOMEMLIMIT` are set to.
- **The default of `Limits.MaxTextBytes` grows with the size of the file: 256 MiB and 8 times its bytes** (go-fast-core's `Limits.TextLimit`). It was 256 MiB for a file of any size, which cuts large files that are simply full of text. Of a workbook of 78 MiB (1,258,383 rows) 30% of the text was given, and of one of 43 MiB the end was cut off; both are read whole now, the first in 2.5 s with 4 processors, where the command peaks at 1.4 GiB and took 0.8. With `Options.Cells` (`-cells`) the first needs 1,001 MiB and is still cut, at 881: `-max-text-bytes` raises it. A value that is set is used exactly as given, and -1 is no limit, as before. An embedded document has the default of its own size, and no more than the document it is embedded in has left. What a hostile file may take grows with its size too: a document may take 16 times the limit in memory (go-fast-core's README, "How much text a file may become"), so a service that reads files from strangers sets `MaxTextBytes` itself.
  - What the shapes of a Visio drawing may hold before it shows them follows the same limit.
  - New `TestTextLimitGrowsWithTheFile`, in the library and in `internal/vsd`.
- **`-timeout`: the longest one file may take, 30 s by default.** A file that takes longer, with the files embedded in it, fails with one line that names it and the limit; nothing of it is written, the next file is read, and the exit status is 1. The time counts from when the reading of the file starts, not while it waits for its turn. A file could hold up a batch for as long as it liked. `-timeout 0` is no limit, as before. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. Every go-fast command has the flag, with the same sentence in its help.
  - New `TestTimeout` and `TestStartFile`; they failed before the change.
  - The library sets no limit of time of its own, as before: the README says how a program sets one, and that a service reading untrusted files must.
- **The output of a file is held until the file is read.** `gofastooxml` wrote a document as it read it, so a file that failed partway left the beginning of a document in the output, and ended the run. What is written for a file is now held, the first 64 MiB in memory and a larger output in a temporary file that only the user can read and that is gone however the command ends; a file that fails leaves nothing, and the next is read. On the ten largest outputs measured (16 to 314 MB) it takes up to 8% longer, 0.03 s longer for one of 264 MB, and up to 68 MB more memory. `-timeout 0` writes a document as it is read, as before. When the temporary file cannot be made or written, the file fails with a line that says so and names `-timeout 0`.
  - New `TestHeldOutput`, `TestHeldPieces` and `TestHeldOutputFails`; they failed before the change.
- **A Visio page stops when the context is done, also between its shapes.** Each shape can be an instance of a large master, and the context was looked at only before a page.
  - New `TestStopsInVisioShapes`; it failed before the change.
- **With `-children=separate` the command writes the JSON of a document as it goes, not made whole first** (go-fast-core's `Document.WriteJSON`), as it does without the option. The bytes are the same.
  - New `TestJSONWrittenInPieces`; it failed before the change.
- **A date of the document properties that cannot be read is kept, and said (the rule go-fast-pdf and go-fast-odf follow)** (README, "A date of the document properties that is not a date that can be read"). A `dcterms:created` or `dcterms:modified` of the core properties not in the W3CDTF form, or an `o:Created` or `o:LastSaved` of Office 2003's XML formats, was dropped without a word. It is now kept as written in `Metadata.Extra`, under `created` or `modified`; `Metadata.Created` or `Modified` stays empty. The document says so with `input.repaired` at severity info: "the dcterms:created of the core properties is not a date that can be read; it is kept as written in Metadata.Extra["created"]". A date that can be read fills its field as before.
  - New `TestPropertyDateNotReadIsKept` (a `.docx` and a SpreadsheetML 2003 workbook) fails on the main branch.
  - Over the development corpus (15,045 files), against the main branch, JSON, JSON with `Options.Cells` and Markdown, 0 files missing: 2 files change, in their metadata and warnings only, both from the test suites of other libraries: `BadDocProps.docx` of the Open XML SDK's tests (`2014aaa-10-28T11:34:00Z`, `2015sss-06-20T07:40:00Z`) and PhpSpreadsheet's `issue.2331c.xlsx` (`2021- 8- 2T20:24:17Z`, `2021- 9- 3T20:25:22Z`). The 2,735 held-out files, by hash: none changes.

- Tests only: **`TestSpreadsheetMLReadsAsXlsx` passes with the corpus again, and the tests that read `testdata/corpus` no longer pass on their fixtures alone when it is missing.**
  - Since D21 (#172) the test failed on 11 workbooks of the corpus and the soak set (2,823 cells), all with white space at the ends of a `t` with no `xml:space="preserve"` in force, written by other programs than Excel (the Open XML SDK, NPOI, a Java writer, generators, LibreOffice 5.1's runs). The SpreadsheetML 2003 twin the harness writes (`ooxmltest.SpreadsheetML2003`) read the `t` with `encoding/xml`, which keeps all white space, and wrote it into `Data`, which is kept as written: the two readings applied different rules to the same text. The twin now takes each `t` as the library does (`preserve` on the element or around it, `default` ending it); its shared strings are read a token at a time, the `t` of the item and of its runs only, as before. Over the corpus: 1,863 workbooks, 1,775 the same as SpreadsheetML 2003, 0 differ, 87 not comparable.
  - The test walked `testdata/fixtures` and `testdata/corpus` and passed over a missing directory without a word, so in a git worktree, where the corpus is not, it passed on the 4 fixtures' workbooks. New `ooxmltest.CorpusDir` and `ooxmltest.MissingCorpus`: a test that reads `testdata/corpus` checks what it can without it (the fixtures), then is skipped, saying the corpus is missing and what was checked; with `GOFASTOOXML_CORPUS_REQUIRED` set it fails instead. A symbolic link to the corpus is resolved, so a walk goes into it. The same in `TestFlatOPCReadsAsItsPackage`, `TestRowsTheSameWithAnyWorkers`, `TestLargePartsTheSameWithAnyWorkers`, `TestSoak`, the `.xlsb` oracles, `TestStreamedJSONIsTheSame`, `TestStreamedMarkdownIsTheSame`, `internal/media`'s `TestNameObjectAsUnwrap`, and the chart, macro, SmartArt and pivot oracles (with their soak options).

- **Visio shapes in groups nested more than 64 deep are read.** They were left out with all they held, counted in `limit.exceeded` ("shapes in groups nested more than 64 deep were not read", one for each shape at the bound, whatever it held). The reader now reads groups to 64 deep as before, and the Shapes element of a group 64 deep without recursion: every shape in it, at any depth, is read as a shape of that group, in the order of the part. Each is placed as the group 64 deep places its own shapes, without the transforms of the groups in it, and the page says so in `limit.exceeded` at severity `error`, with the count of shapes in groups nested deeper ("shapes in groups nested more than 64 deep were read without recursion: placed as the group 64 deep around them places its own shapes, without the transforms of the groups in it (12 shapes)"); those of a master are said where its other bounds are (on the document, and on the master's own part for a stencil's master). A shape of an instance of a master still takes after the shape of its own master: the master in force at each level is kept on a stack of the groups open, four bytes for each, so that a shape in an instance nested in an instance takes after its own, not after the master of the group 64 deep. A shape deleted from an instance leaves out what it holds, and a comment on a group in it follows the blocks of the shapes the group holds, as before the bound. The page's other walks over its shapes (the walk that gives blocks, the count of places that refer outside the file, the index of a master's shapes by ID) still recurse, now to 65 levels at most, as the tree the reader builds is no deeper.
  - A page of groups nested a million elements deep (500,000 groups) is read with no recursion growing with the depth: the bound on the shapes of a page (262,144) is reached first, its shapes past it left out and said as before; reading it allocates 136 MB, against 130 MB for the same elements side by side.
  - Over the corpus, the soak set, the fixtures and the shared corpus's Office and XML files (15,042 dev files, 2,735 held-out), JSON and Markdown against the main branch, 0 files missing: every file the same, its output, messages and exit status (the held-out files by hash); no file of them nests groups 64 deep. Instructions over the 89 dev Visio files, the least of five readings of each file, one worker, the collector off, two runs of each: 747.39 to 747.46 million against 747.11 to 747.88 million on the main branch, within the machine's noise; 0.4 percent fewer allocations (137,871 to 137,882 against 138,441 to 138,447: a group's list of shapes is no longer copied when it is read).
  - `TestVisioDeepGroups` (text and comments of every level, 70 and 600 deep), `TestVisioDeepGroupsPlaced` (where the shapes past the bound are), `TestVisioDeepMasterGroups` (instances of a master at each level, groups of no master among them, and a master whose own shapes nest 70 and 600 deep) and `TestVisioDeepGroupsHostile` (skipped under the race detector, as `TestDeepPartsHostile` is) fail on the main branch; the former `TestVisioDeepGroups`, which held that the text past the bound was left out, is replaced. `FuzzVsdx` has a seed nested past the bound on the page and in the master.

- **A spreadsheet cell's text keeps the white space at its ends, where the file says it is the cell's** (README, "Excel workbooks"). Every text cell was trimmed: `  au bord  ` gave `"au bord"`, and a cell of white space alone was no cell, though Excel counts it as not blank. Now:
  - In an `.xlsx` (and `.xlsm`, `.xltx`, `.xltm`), the white space at the ends of a text element (`t`) is the cell's where `xml:space="preserve"` is in force there: on the `t`, or inherited from its run, its string (`si`, `is`), the cell, the row, `sheetData`, the worksheet's root or the shared strings' root; `xml:space="default"` ends it. Elsewhere it is dropped, as this library's Word reader drops a `w:t`'s (XML lets a reader drop white space not marked to be kept). Each `t` of a string of runs is taken so: `<r><t>two </t></r><r><t>runs</t></r>` with no attribute gives `"tworuns"`.
  - An `.xlsb`'s strings, which carry no such mark, and SpreadsheetML 2003's `Data` are kept as written, as is a formula's text result (`v`).
  - A cell of white space alone is a cell, and its white space is its text.
  - What a number format adds at the ends of the text (the accounting formats' `_(@_)`) is not written, with go-fast-core's new `numfmt.Format.TextKept`; the cell's own white space is kept through any format.
  - An error's code and a date stored as text (`t="e"`, `t="d"`) are values: white space around them is not kept. Comments, and a drop-down list's messages and values, are blocks or labels: they keep no white space at their ends, as before.
  - `Markdown()` writes the cell as it is: a Markdown table does not show the spaces at a cell's ends, and a line break there is a `<br>` (core's renderer, unchanged).
  - Tests: new `TestExcelCellTextSpace` (the attribute on each element that may carry it, inherited and ended, through the accounting format, a formula's result, white space alone), `TestExcelCellTextKeptAsWritten` (`.xlsb` and SpreadsheetML 2003). `TestExcelCellKinds` now writes `xml:space="preserve"` on its runs that end in a space, and expects `"two runs "` and `"  inline  "`.
  - Over the development corpus (15,042 files), against the main branch, JSON, JSON with `Options.Cells` and Markdown, 0 files missing: 391 files change, the same in each form (170 `.xlsx`, 21 `.xltx`, 4 `.xlsm`, 1 `.xltm`, 2 `.xlsb`, 4 SpreadsheetML 2003; and the charts' workbooks of 108 Word documents, 80 presentations and 1 presentation template, where Office writes a cell of one space). 41,824 cells gain white space at their ends, and 14,344 cells of white space alone are given where they were left out; in 35 files the ranges, number or rows of tables change with them, as a cell of white space alone now belongs to a region. Exit statuses and messages are the same. In Markdown 38,936 lines change, 38,275 of them only by white space. The 2,735 held-out files, by hash: none changes. In the 1,974 development workbooks (1,862 `.xlsx`, 46 `.xltx`, 36 `.xlsm`, 27 `.xlsb`, 3 `.xltm`), 2,813 text elements have white space at an end without `xml:space="preserve"` in force (2,643 of them spaces, 135 line breaks), and 13,708 with it: that white space stays out.
  - Cost: over the same 1,974 workbooks, one worker, the least of three readings, user-space instructions: 73.401 billion against 73.209 billion on the main branch, 0.26% more. Keeping all white space with no rule took 0.26% fewer (the trimming goes); the rule costs the lookup of `xml:space`, made only on an element with attributes, and on an inline string's cell only where it has attributes besides `r`, `t` and `s`. A first version, which looked it up on every inline string's cell, took 0.71% more, and 2.0% more on a generated workbook of 3 million inline strings, which now takes 0.31% more.
  - Needs go-fast-core v0.7.2 (`numfmt.Format.TextKept`).
- **The text of every other part nested deeper than 512 elements is read.** Sheets, shared strings, comments, drawings, slides, notes, layouts, masters, charts, diagrams, Visio pages, document properties, SpreadsheetML 2003 and Word 2003 XML are read with `xmlscan.Options.DeepNames`, as a Word document's parts are since D19: elements past 512 are given as any other, their end tags counted and not matched to their start tags, and counted in the scanner's `limit.exceeded` ("... elements nested too deep read without their end tags matched to their start tags"). With `FlattenDeep` their tags were passed over, and the text was lost wherever the reader takes it only from a tag of its own: a run of a shared or inline string or of a comment nested in runs, a shape in groups past 512 in a drawing, slide, notes page, layout or master, a run in alternate content in a paragraph, a chart's title, a diagram's point, and Word 2003 XML in smart tags, tables, links or revisions. SpreadsheetML 2003 read its text before, as part of the cell's value; only the count's words change.
  - The PowerPoint reader reads groups and alternate content that start deeper than 512 elements without recursion, and says so in `limit.exceeded` at severity `error` on the part, with their count ("groups and alternate content nested deeper than 512 elements were read without recursion: the shapes in them placed as the group around them places its own, without the transforms of the groups in them; the actions of those groups given before their shapes, at no place; of alternate content every choice read and none of its fallbacks (1491 elements)"). A hidden group hides what it holds there too.
  - Word 2003 XML is translated without recursion (`internal/wordml`), however deep it nests; the names of the elements it has open are kept as one name and a count for a run of one name. The index of a file of one XML (`internal/xmlindex`) keeps the names of the elements open in what it passes over the same way: a Word 2003 file of smart tags nested a million deep allocated 94 MB to be read, and now 5 MB. Elements whose names alternate still take some bytes each.
  - Visio reads shapes in groups to 64 deep, as before ("shapes in groups nested more than 64 deep were not read"), a bound the reader reaches before the scanner's. (They are now read: the entry above.)
  - A part nested a million deep (half a million, or a third, for levels of two or three elements), in each of 19 ways of nesting, is read with its text: the test holds what reading it allocates to 16 MB, or to what reading the same elements side by side allocates with an eighth to spare, and a file of one XML to 16 bytes for each of its bytes. Every case fails on the main branch.
  - Over the corpus, the soak set, the fixtures and the shared corpus's Office and XML files (15,042 dev files, 2,735 held-out), JSON and Markdown against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash). Instructions, the least of five readings of each file, one worker, the collector off, two runs of each: over the 6,701 dev Office files 102.369 to 102.375 billion against 102.367 to 102.381 billion on the main branch, and over the 8,341 dev XML files 0.702 to 0.704 billion against 0.704 to 0.706 billion (the 42 of them read as Office files 0.3652 billion against 0.3650 to 0.3651 billion), within the machine's noise.
  - `TestDeepParts` (19 ways, 30 and 600 levels) and `TestDeepPartsHostile`; `TestDeepNesting` and `TestPowerPointDeeplyNestedGroups` now hold the text past the bound. `FuzzXlsx`, `FuzzPptx`, `FuzzWordML`, `internal/chart`'s `FuzzChart` and `internal/diagram`'s `FuzzDiagram` have seeds nested past the bounds.

- Tests only: **a corpus score for Word tables, `TestWordTableCorpus`**, against python-docx. python-docx's `row.cells` repeats a merged cell in every grid position it covers, so the new adapter `python-docx-tables` (`testdata/gen/tools.py`) reads the grid from python-docx's own model of the XML (each cell's grid column and span, a vertical merge down to its last row) and gives each merged region once, with the text of its first cell and of those merged into it. Scored: each table python-docx lists (those directly in the body), matched with this library's at the same `w:tbl`; its shape; its merged regions; and the text of each cell python-docx reads in full as Word shows it, white space collapsed. Cells holding what python-docx leaves out (list labels, fields, content controls, nested tables, tracked changes, symbols and the like) and tables it does not see whole or cannot lay out are counted, not scored; `bench/README.md` lists exactly what is. Dev (the corpus, 175 Word files): 128 of 128 tables the same shape, 266 of 266 merged regions, 5,878 of 5,878 cells; the floors (0.99 for tables and merges, 0.999 for cells) let one table, two regions and two to five cells differ. Held out (the 1,411 Word files of the Common Crawl sample in `.testdata/bench/ooxml`, designated held out for this score, scored and never inspected, no floor): 3,089 of 3,090 tables the same shape, 12,613 of 12,613 merged regions, 172,415 of 172,421 cells (0.99997). `TestWordTableScore` shows on the tables fixture that a changed cell and a changed merge are counted. The library is unchanged.

- **The text of a Word document nested deeper than 512 elements is read; pins go-fast-core v0.7.1.** The body, headers, footers, notes, comments and glossary are read with go-fast-core's new `xmlscan.Options.DeepNames`, where elements past 512 are given as any other, their end tags counted and not matched to their start tags. With `FlattenDeep`, as before, their tags were passed over and their text was lost wherever the reader takes text only from a tag of its own: Apache POI's `deep-table-cell.docx` (5,000 tables, each in a cell of the one before, nested 15,005 deep) gave 507 of its 15,000 words, and now gives them all. The scanner's count in `limit.exceeded` now reads "57965 elements nested too deep read without their end tags matched to their start tags" (it read "... read as part of their ancestor"). Every other part (sheets, slides, diagrams, charts, Word 2003 XML) was left as it was, for D20 (above).
  - What the Word reader nests it reads without recursion past a bound, in memory that does not grow with the depth, and says so in `limit.exceeded` at severity `error` on the body, with its count: tables and text boxes inside one another past 64 ("tables nested more than 64 deep in tables and text boxes were not read as tables: each paragraph in them was read as a line of the cell around them, or in a text box as a paragraph of its own (4936 tables)" for `deep-table-cell.docx`; text boxes: "... were read as plain text, a paragraph for each of theirs, without their formatting, field codes, links, notes, pictures or what they declare hidden"), rubies past 64 (the text of their runs, each guide before its base), alternate content past 64 (every choice it holds, none of its fallbacks) and the elements of an equation inside 512 or more of its elements (the text of their runs, without their structure). Paragraphs in tables past the bound are read by the paragraph reader, so deleted text and field codes (`w:delText`, `w:instrText`) stay apart from the text, as anywhere in the body, and a row deleted with tracked changes is left out of the cell and counted with the deletions; in text boxes past the bound, deleted text and field codes are left out, the deletions counted.
  - A part nested a million deep, in each of ten shapes (tables, text boxes, rubies, content controls, alternate content, hyperlinks, an equation, drawing groups, hidden VML groups, tables in text boxes), is read allocating at most 3 MB; the test holds it to 16 MB.
  - Over the corpus, the soak set, the fixtures and the shared corpus's Office files (6,743 dev files, 12 held-out), JSON and Markdown against the main branch, 0 files missing: every file byte for byte the same, exit statuses too, but `deep-table-cell.docx` (the held-out files by hash). Instructions, the least of five readings of each file, one thread, the collector off: 0.09% more over the 3,356 Word files (20.078 to 20.080 billion against 20.060 to 20.063 billion), 0.14% over the 3,386 others (82.377 to 82.379 billion against 82.260 to 82.263 billion), in two runs of each set, all of it go-fast-core v0.7.1's (its CHANGELOG says where).
  - `TestWordDeepTables`, `TestWordDeepTextBoxes`, `TestWordDeepRubies`, `TestWordDeepEquation`, `TestWordDeepHostile` and `internal/omml`'s `TestLinearDeep` (each fails on the main branch); new `FuzzLinearDeep` (in CI and the nightly list), and `FuzzDocx` seeds nested past the bounds. `TestWordCorpus` skips files the bounds cut, but for `deep-table-cell.docx`, which it now scores (at least 15,000 words); `TestWordDamageAndLimits` holds the text past the bound.

- **A PowerPoint layout or master no slide uses is read only when asked, by go-fast-core v0.7.0's `Options.UnusedMasters` (flag `-unused-masters`), and is then in the stored part by the stored kind `master`; pins go-fast-core v0.7.0.** Without the option, the default, nothing changes: a layout or master no slide uses is not read, and nothing of it is given or counted, the actions of its shapes neither; the output is the main branch's, byte for byte, and reading it costs what it did. go-fast-msbin and go-fast-odf read a `.ppt`'s masters and an `.odp`'s master pages under the same option, so that the three give the same. With the option, every master the presentation lists and every layout each master lists that no slide uses is read when the file is opened: its own text, pictures and tables are given in the stored part as a slide that used it would be given them, a master's before its layouts', each block with `stored=master`, its name in `name` (`p:cSld name`, or for a master that names none its theme's name, `a:theme name`, which PowerPoint shows), its box and the place of its shape's element in the part; what the actions of its shapes do with them, as `macro`, and its placeholders' with the others'. Each counts once in `input.active_content` and the other warnings; damage in such a part is said as in any other. Its placeholders and their prompt text are not given; a slide-number field in its own text shows what the file writes ("‹#›"). A stored part of pictures alone says `part.image_only`, as a slide of pictures does (it said nothing; only such a master's pictures make one). The code of a VBA project is in the stored part with the option or without it, as before. New flag `-unused-masters` in `gofastooxml`, from go-fast-core's `AddUnusedMastersFlag`. `TestPowerPointUnusedLayoutsAndMasters` (fails on the main branch), `TestPowerPointUnusedLayoutsAndMastersOff` (without the option, a presentation whose master lists a layout no slide uses, and that lists a master no slide follows, gives what the slide alone gives; it replaces `TestPowerPointUnusedLayoutActions`), `TestOptions` (the flag), `TestFinishSaysWhatThePartHolds`.
  - Over the corpus and the shared corpus's Visio files (814 dev, 12 held-out), JSON, against the main branch, 0 files missing: without the option, every file byte for byte the same, exit statuses and messages too (the held-out files by hash). With `-unused-masters`: 13 dev presentations change, no held-out file; no slide changes. They gain 80 stored `master` blocks (26 pictures, 54 texts), 4 of them in a stored part they did not have; 4 stored parts hold pictures alone (`part.image_only`); one damaged file now says its unused master could not be read to its end. JSON +0.008% over all 826. Instructions over the 116 dev presentations, the whole command, the collector off, one thread, each file the least of five runs: without the option 0.02% more than the main branch (2.1825 to 2.1829 billion, the go-fast-core pin with it), within the machine's noise; **with it 27% more** (2.78 billion), reading the parts no slide reads, most of it decompressing and scanning them.
- **go-fast-core v0.7.0 (from v0.6.6), pinned with the entry above: reading allocates a little less, and the output is unchanged.** v0.7.0 makes `Location.Chars` and `CharsLength` `uint32`, not `int64`, so that a `Block` is 248 bytes again, not 256: an object of more than 512 bytes that holds pointers carries an 8-byte header inside its size class, so from 256 bytes every array of a `[]Block` grown by append from 3 blocks up took the next size class (go-fast-core: 10 to 20 percent more bytes for such arrays). This library does not name the two fields; the JSON and schema 0.4 are unchanged. Measured with one worker, the collector held off, each file's least of 15 readings (5 rounds of 3; a round of 3 alone varied by up to a few percent from one run to the next), in MB of 10^6 bytes: over the corpus (788 files) and the shared corpus's 26 development Office files, 915.19 MB allocated where it was 917.27 (0.2% less; 392 files less, 25 more), and 4 allocations more. Over the corpus (788 files) and the shared corpus's Office files (26 development, 12 held out), JSON with default options, against the main branch before this pin: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.
- **Pins go-fast-core v0.6.6 (from v0.6.5): reading allocates a little less, and the output is unchanged.** v0.6.6 declares the fields of `Block`, `Span` and `Part` in the order that leaves the least padding: a `Block` takes 256 bytes where it took 264, a `Span` 56 where it took 64, and a `Part` 112 where it took 120; go-fast-core measured 0.19 percent fewer bytes allocated over the corpus (788 files). core's `AppendJSON` and `JSONWriter`, which the command writes with, write the keys in the order of the schema as before; `encoding/json` on a document now gives the same keys and values in another order. The command's tests that compare the JSON written a part at a time with the whole document's (`TestStreamedJSONIsTheSame`, `TestCommandJSONIsTheSame`) now write the whole document with `AppendJSON`, not `encoding/json`. In `TestAllocationBudgets`, measured with the collector held off, one more slide costs 7,568 bytes in each of 20 runs (77 allocations), where it cost 7,600, and its budget is lowered from 7,650 to 7,600, 0.4 percent over it; one more paragraph costs 763 bytes, where it cost 780 (its comment said 1,290). v0.6.6 also adds the stored kind `master`, which this library gives with `Options.UnusedMasters` (the entry above). Over the corpus (788 files) and the shared corpus's Visio files (26 development, 12 held out), JSON with default options, against the main branch: byte for byte the same, exit statuses and messages too, the held-out files compared by hash.
- **What a PowerPoint master or layout puts on a slide follows go-fast-core's rule for a master's content, the same in `.pptx`, `.ppt` and `.odp`.**
  - Each block from a layout or master records its place there as well as its box on the slide: `Loc.Path` names the layout's or master's part, `Loc.Offset` and `Loc.Length` the bytes of its shape's element (`p:sp`, `p:pic`, `p:graphicFrame`). It had only its box.
  - A slide that switches off what its layout and master put on it (`showMasterSp="0"`), or whose layout switches off its master's, is given it all the same, with the reason `hidden`, as the file declares; it was left out. Text the layout repeats from its master in the same place is then given twice, the copy shown and the one hidden.
  - A slide-number field in the text a layout or master has of its own shows the number of each slide, as in the notes master's text, and one in the handout master's, given with the first slide, the first slide's number, as go-fast-msbin fills a `.ppt` file's; they gave the "‹#›" the file saves there.
  - The actions of a layout's or master's shapes are given on every slide that shows those shapes, after their text, those of the notes master after its text on every notes page and those of the handout master with its text, after the first slide, each at its place in the part and counted once, as before. They were in the stored part (an Unreleased entry below). The actions of a layout's or master's placeholder, which no slide shows, stay in the stored part.
  - Each copy of what a master puts on a slide has spans and table regions of its own, so that marking one hidden writes nothing the others share.
  - `TestPowerPointMasterSlideNumber`, `TestPowerPointMasterBlocksPlace`, `TestPowerPointMasterSpansOnHiddenSlides`, `TestPowerPointPlaceholderActionOnTheMaster` (each fails on the main branch); `TestPowerPointFurniture`, `TestPowerPointActionsOnLayoutsAndMasters`, `TestPowerPointPaperMasterActions` and `TestPowerPointNotesMasterSlideNumber` now hold the new behaviour.
- **A Word document's places, and those of the stored actions of a presentation, name each member as the archive writes it**, with its own capitals, so that a reader can open it by that name: `Part.Path` and a block's `Loc.Path` (a footnote's, a header's, a comment's), and a part a Flat OPC file holds in base64. They were in lower case, as parts are matched (`opc.Package.Written`; a chart's data and a picture's origin already used it). `TestWordPlacesNameMembersAsWritten` (fails on the main branch).
- Over the corpus (788 files) and the shared corpus's Office files (26 dev, 12 held-out), JSON with default options, against the main branch: 23 of the 814 dev files change, all presentations, and none of the 12 held-out files. In all 23, the blocks from layouts and masters gain their place; in 5, 21 slide numbers are filled where "‹#›" was (one of them a handout master's); in 4, 11 blocks are added with the reason `hidden`, from masters whose layouts switch them off. No dev file has an action on a layout or master, or a Word member named with capitals. The JSON is 0.014% larger over all of them. Instructions over the 116 dev presentations, one worker, the whole command, three runs each: 0.1% to 0.2% more.
- **Pins go-fast-core v0.6.5: reading `large.pptx` no longer allocates 2 MB more in some runs, and `TestLargeFileBudgets` no longer fails at random.** core's decompressor put back in its pool a buffer too small for the part it read; the pool gave that buffer out again first, so every larger part after it had a buffer made for it (about 3,000 buffers and 2 MB more for `large.pptx`), and the pool kept those too until a collection. v0.6.5 drops such a buffer. `TestLargeFileBudgets`, 200 runs each at the default `GOGC` on the same day: on v0.6.4, `large.pptx` took 211,592 to 214,653 allocations and 23 to 25 MB, over its ceiling of 24 MB in 38 runs; on v0.6.5, 211,592 to 211,614 allocations and 23 MB in every run, 0 over (and in 20 runs after the other budget tests). The comment above its entry blamed pools emptied by a collection in the middle of the reading; it now names the stuck buffer. Over the corpus, the soak set and the shared corpus's Office and XML files (16,008 dev files, 2,735 held-out), JSON with default options, against the main branch: the output and every message are the same, byte for byte, for all of them.
- Tests only: `TestAllocationBudgets` measures what reading allocates with the collector held off (`debug.SetGCPercent(-1)`, and no memory limit, for the measured readings only, set back after), so the figures no longer depend on `GOGC` or `GOMEMLIMIT`. At `GOGC=25` and `50`, one more slide cost 7,802 to 8,014 bytes and the test failed in every run (budget 7,650), where it cost 7,599 to 7,603 at 100, 200 and off: a collection empties the runtime's pools, go-fast-core's xmlscan keeps its windows (4 to 64 KiB) in pools, and the 400-slide document, read through about twice as many collections as the 200-slide one, had more of them made again, a cost of each collection that the difference between the two sizes charged to each slide. Now, in 20 runs at each of `GOGC=25`, `50`, `100`, `200` and off: one more slide costs 7,600 bytes in every run (77.04 to 77.05 allocations), one more paragraph 780 bytes (1.002 allocations), one more cell 65 bytes (0.000). No budget changes; `TestLargeFileBudgets` is measured as before. Held off, the collector lets the heap grow to at most 28 MB during a measurement.
- **A `Block` is 16 bytes larger with go-fast-core v0.6.5**, whose `Location` gains `PageLabel` (a string; `Block` is 264 bytes where it was 248); this library does not fill it. One more slide costs 7,600 bytes where it cost 7,472 (on v0.6.4 with only v0.6.5's fix of the decompressor's pool), at the default `GOGC`, with 77 allocations as before: a slide copies about 8 blocks. `TestAllocationBudgets`' budget of bytes for one more slide is raised from 7,500 to 7,650 for it.

## v0.15.0 (2026-12-10)

- **A part with a document type declaration that declares anything is read, not lost; a file that is one XML file with one is read, not refused.** Pins go-fast-core v0.6.4. go-fast-core's XML scanner, without `Markup`, stopped at a document type declaration with an internal subset, or one out of place (`xmlscan.ErrDTD`), and the part was lost from there: a Word body, a sheet, a slide or a Visio page said `part.failed` "… cut off: xmlscan: a document type declaration with an internal subset, or out of place, is not accepted", a part the others hang on was named in `input.stream_damaged` and nothing of it was used (the styles; the workbook, whose sheets were then not found), and a Flat OPC, SpreadsheetML 2003 or WordprocessingML 2003 file with one before its root element was refused as unsupported ("XML with a document type declaration"). Now every part is read without `Markup` as before, and only where the scanner stops at the first declaration, before the root element, with an internal subset (still `ErrDTD` in v0.6.4), is the part read again from its start with `Markup`, where the declaration, and the comments and processing instructions, are tokens that the readers pass over (`opc.Package.Again`); a declaration out of place, inside the root element or after another, is passed over where it is by the scanner itself (go-fast-core v0.6.4), counted as one out of place, and the part read on. Nothing it declares is read: no entity is expanded but the five of XML, and nothing is fetched; a reference to an entity it declares is kept as written and counted as one to an entity not declared. The document says so with `input.repaired` (severity warning), in core's words (`xmlscan.InternalSubsetMessage`): "1 document type declaration with an internal subset passed over: nothing it declares is read, so a reference to an entity it declares is kept as written and counted as one to an entity not declared", each part's declarations counted once however often it is read (`opc.Counts.Doctypes`: the scanner's `Stats.InternalSubsets` for those out of place, the Doctype tokens of a part read again; in a WordprocessingML 2003 document, of what was translated, `wordml.Result.Doctypes`), with those core's package counts in the parts it reads itself (`Package.SetDoctypesFunc`). The bytes the reading that stopped took from the decompression budget are given back (core's `opc.Charged` and `Package.Refund`), so the part is charged once. The index of a file that is one XML file passes over a declaration, its literals and its internal subset with the comments and processing instructions in it, wherever it is, and counts it; the check of what such a file is reads past one (`xmlroot.Detect`). The Word reader takes the place of a block from before the comments and processing instructions that come before it, as a reading without `Markup` does. `TestDoctypeInWordBody`, `TestDoctypeInSheet`, `TestDoctypeInSlide`, `TestDoctypeCountedOncePerPart`, `TestDoctypeLessThanInLiteral`, `TestDoctypeInOneXMLFile`, `TestDoctypeReadAgainWithinBudget` and `TestDoctypeOutOfPlace` (each fails on the main branch); `TestDoctypePassedOver` (the index); `TestSpreadsheetMLDoctype`, `TestDamageAndRefusals` and `TestFlatDamage` now hold that such a file is read, `TestExtractSurvivesDamagedProperties` that the reference to an entity declared out of place in the document properties is kept as written (`&b;`: the properties stopped at the declaration), and `TestAgain` and `TestDetectPastDoctype` hold the package's reading again and the check of what a file is. `TestMarkupReadsTheSame` holds that the readers pass over the tokens a reading with `Markup` gives: each fixture, each file of the fuzz corpora put in a package as its main part or sheet, and each fixture with a comment and a processing instruction between every two tags, reads the same, JSON byte for byte, with every part read with `Markup` (`opc.MarkupAlways`, for tests) and without; so do the 16,011 dev files of the corpus check below (the corpus, the soak set and the shared corpus's Office and XML files), the 7,686 of the corpus and the soak set with a comment and a processing instruction put between every two tags, and the 2,735 held-out files, and the ten fuzz targets, each run for a minute with the two readings compared (from 31,000 to 930,000 inputs each). Instructions of one reading, one worker, least of five, against the main branch: `large.docx` 0.12% more, `large.xlsx` 0.11% fewer, `large.pptx` 0.05% fewer. Over the corpus, the soak set and the shared corpus's Office and XML files (16,011 dev files, 2,735 held-out), JSON with default options, against the main branch: 44 dev files change by this entry. 6 are Office files with a declaration that declares entities: `ExternalEntityInText.docx` (Apache POI), whose body was lost (`part.failed`), now gives its paragraph with `&testent;` kept as written; `54764-2.xlsx`, refused (the table of content types has one, which go-fast-core's package now reads), is read; `54764.xlsx` gains its properties and three tables; the two XML bomb files of Apache POI (`poc-xmlbomb.xlsx`, `poc-xmlbomb-empty.xlsx`) and `sec937c.xlsx` (PhpSpreadsheet) each gain the table of their shared strings, the references to the entities they declare kept as written (50,000 in each XML bomb file) and counted in `input.repaired`, where the shared strings were said to be damaged. The other 38 are XML files of other kinds with a declaration (US patents, S1000D modules), refused as before, now with their root named ("XML whose root is us-patent-grant") where it said "XML with a document type declaration"; so are the 12 held-out files that change.
- **A relationships part that breaks off is never passed over in silence.** Where a part's relationships could not be read to their end, the relationships read before the damage were used and the error dropped, with nothing said, for: a chart's relationships and those of the shapes drawn on it (in all three formats), a SmartArt diagram's data model, the pictures placed in cells, a sheet's relationships read for the tables a pivot cache may be drawn from (in `.xlsx` and `.xlsb`), a pivot cache's definition read for its records (`.xlsx` and `.xlsb`), a Word document's main part read for its stored part, and the package's own relationships (`_rels/.rels`), read for the main part and the properties. Each now keeps what was read and names the part in `input.stream_damaged`, once ("… could not be read to their end"); the package's own relationships with "the package's relationships (_rels/.rels) could not be read to their end; the relationships read before the damage are used". Where the decompression budget ran out in them, it is `limit.exceeded`, as elsewhere: a pivot cache's relationships cut by the budget were said to be damaged. `TestDamagedRelsOfChart`, `TestDamagedRelsOfChartShapes`, `TestDamagedRelsOfDiagram`, `TestDamagedRelsOfPicturesInCells`, `TestDamagedRelsOfSheetForTables`, `TestDamagedRelsOfWordStoredPart`, `TestDamagedRootRels`, `TestBinaryTablesDamagedRels` (each fails on the main branch). Over the same files, 2 dev files change by this entry, both made by a fuzzer (Apache POI's `clusterfuzz-testcase-minimized-POIXSLFFuzzer-5611274456596480.pptx` and `clusterfuzz-testcase-minimized-POIXSSFFuzzer-5265527465181184.xlsx`): each gains the warning of its package's relationships; none of the held-out files changes.
- `bench/soak.json` is recorded again, with the two entries above: 6,653 files read (one more, `54764-2.xlsx`), 50 refused, 2 of them as a damaged package (it was 3); `input.repaired` on 62 documents (57), `input.stream_damaged` on 38 (41), `part.failed` on 46 (47).
- **A tag longer than 16 MiB no longer loses the rest of the part.** Pins go-fast-core v0.6.3, whose XML scanner cuts a tag, processing instruction, document type declaration or reference longer than its token limit (16 MiB) there, counts it (`xmlscan.Stats` `TagsCut`, `PIsCut`, `DoctypesCut`, `RefsCut`) and reads on; v0.6.2 ended the part with `ErrTokenTooLarge`. A part with a tag that long (an attribute value of 20 MiB) was read only up to it, and everything from that tag on was lost; a Word body, sheet, slide or Visio page said so with `limit.exceeded` "the document body is cut off: xmlscan: a tag is larger than the token limit" (or the sheet, the slide, the page). The tag now keeps its element's name and the attributes that fit, the element, what it holds and the rest of the part are read, and the cut is counted in the document's one warning of what the scanners' bounds cut: "bounds of the XML scanner reached: 1 tag longer than the token limit cut" (`limit.exceeded`, severity error). The cases of `ErrTokenTooLarge` in the Word, Excel, PowerPoint and Visio readers are gone, as it is no longer returned. The counts of what the scanners' bounds cut are gathered with core's `Stats.AddCuts` and `Stats.MostCuts`, no longer copied one by one, so that every count is carried, the four new ones and `DoctypesCut` (which was not), and any a later core adds. `TestTagLongerThanTheTokenLimit` (a .docx, a .xlsx and a .pptx with an attribute value of 20 MiB, deflated as it is written; it fails on the main branch), `TestReplacedCarriesEveryCut`. Over the corpus and the soak set (7,686 files) and the shared corpus's Visio files (26 dev, 12 held-out), JSON with default options, against the main branch on go-fast-core v0.6.2: no file changes, the JSON byte for byte the same and the same outcome, over all 7,712 dev files and the 12 held-out; none has a construct that long.
- Pins go-fast-core v0.6.2, which the entries below use. Over the 7,712 dev files of the corpus check below, the main branch reads the same with v0.6.1 and with v0.6.2: the same JSON, byte for byte, and the same outcome.
- **XML that breaks a rule of XML is reported** (with go-fast-core v0.6.2's `xmlscan.Stats.Malformed`). Where a part's XML breaks a rule of XML 1.0 that the scanner reads past (an attribute value holding `<`, a `&` that starts no reference, a comment holding `--`, text after the root element, and the others core's README lists), what is written is read as before, and the document now says so with `input.repaired` at severity `warning`, once, the places of all the parts read summed (a part read twice counted once), in core's words: `2 places break the rules of XML, read as written: 1 attribute value holding "<", 1 comment holding "--"`. Before, nothing said so. What the end of a part cuts short, as where `MaxDecodedBytes` cuts it, is not counted, so the count does not depend on where a limit cut a part or on the number of workers. Word 2003 XML documents count what was translated as one part. Counted too: the table of content types and the relationships parts, which go-fast-core's package reads itself (its `Package.SetMalformedFunc`), each part once however many times the file is opened; and, of a file that is one XML file (Flat OPC, SpreadsheetML 2003, WordprocessingML 2003), what the index of its elements reads itself and nothing else reads: the prolog, the tags of the elements it goes into and what is between them, what follows the root element, and the XML declaration as written in a file converted to UTF-8 (`xmlindex.Index.Scan`, xmlscan with `Recover`, the parts left out). Where that index reads markup that is not well formed leniently (an end tag that does not match the element open, or that closes nothing), the same warning says how many places, before the count of the rules broken: `1 place where the markup around the parts is not well formed read leniently (for example, an end tag that does not match the element open); ...`. Where it cannot read on, the warning of the file's damage stays as it was, and the end of the file there is not counted again. `TestMalformedXMLIsSaid`, `TestMalformedXMLIsSaidWordML`, `TestMalformedXMLIsSaidPackage`, `TestMalformedXMLIsSaidIndex`, `TestScan`, `TestScanDamage`, `TestScanConverted`.
- Over the corpus and the soak set (7,686 files) and the shared corpus's Visio files (26 dev, 12 held-out), JSON with default options, against the main branch built on go-fast-core v0.6.2: 30 of the 7,712 dev files change, each only in `input.repaired`, now at severity `warning`, and none of the 12 held-out files. 12 gain the warning, and 18 that had it for a damaged archive or markup read leniently have the rules broken joined to it: 951 places in all, 1 to 690 in a file, most of them in files made by fuzzers or damaged on purpose (689 references to entities that are not declared, in one file).
- `bench/soak.json` is recorded again, with the entries of active content below: 57 documents with `input.repaired` (45), by the entry above; nothing else it counts changes.
- **What active content runs or does is given as text, and what cannot be is counted in `input.unread_content`**, following go-fast-core's rule (active content is info because what it runs is read as text):
  - An action that starts a program, opens a file or runs a macro (`ppaction://program`, `macro`, `hlinkfile`, `hlinkpres`) is read as text, as go-fast-pdf reads a Launch action's: a `code` block, `stored=macro`, with no language, a line each in go-fast-msbin's words ("Action run macro: Main", "Action start program: C:/tools/run.exe", "Action open file: …", for another presentation too, with " (slide 3)" where the action names a slide, "Action OLE verb: 0"), after the blocks of the shape, group, table, text or SmartArt diagram that carries it, at its place. It was counted only; `input.active_content` now says "(read as text into the stored part)" of actions.
  - An action that names nothing of what it runs as text (a macro with no name, a program or file with no relationship, an object verb left empty) gives no block; it is counted, as go-fast-msbin counts it, as an "action that starts a program, opens a file or runs a macro named by other than text" in `input.active_content` and as an "action whose target is not text" in `input.unread_content`.
  - The actions of the layouts and masters the slides use, the notes master (where a slide has notes) and the handout master were read once into the stored part, at the place of their elements in the master's or layout's part; those of layouts and masters were repeated on every slide that shows them. Now (the first entry above) they are given with their text again, at that place too, and only those of placeholders, which no slide shows, are in the stored part. Each counts once, whichever slides are asked for: each slide's relationships and the layout and master it uses are read when the file opens and kept for its slide, so a whole presentation reads nothing more than before (2% fewer instructions over the corpus's 1,280 presentations, one worker, in the library), and reading only the first slide of each 3% more. A layout no slide uses was not read (but see the next entry).
  - The actions of the text of a SmartArt diagram, in all three formats, are counted and read as the other actions are; they were not counted.
  - An object's verb (`ppaction://ole`), which asks the program of an embedded object to open or run it, is such an action; it was not counted.
  - The actions of a shape, picture or text in a drawing on a sheet, and of a Word drawing (`a:hlinkClick` or `a:hlinkHover` of `wp:docPr` or of a shape's or picture's properties), are counted in `input.active_content` and read the same way; they were not counted.
  - A Word form field's macros (`w:entryMacro`, `w:exitMacro`) are named on its field's note (`entry_macro`, `exit_macro`, as go-fast-rtf and go-fast-msbin name them), and the field is counted once in `input.active_content` as a field that runs a macro (go-fast-odf's words), however many it names; one whose field has no code, and no note, is counted in `input.unread_content` too ("field that runs a macro (what it runs)", go-fast-rtf's words).
  - A WordprocessingML 2003 document's VBA project (`w:docSuppData/w:binData` `editdata.mso`, an ActiveMime container) is read as a `.docm`'s: its modules' code into the stored part. It was not read or counted. One that cannot be read is counted in `input.active_content` and `input.unread_content` ("VBA project (macros) not read").
  - A VBA module whose source text is empty (removed, so that only its compiled code runs, or none at all) is counted in `input.unread_content` ("VBA module with no source text (its compiled code not read)"), in `.docm`, `.xlsm`, `.xlsb`, `.pptm`, `.vsdm` and WordprocessingML 2003 files alike; it was left out with nothing said. The project is still active content.
  - In a Word document, a block of what an action does is never joined to a code paragraph before it, or to another action's.
  `TestVBAModuleWithNoSource`, `TestPowerPointActionsReadAsText`, `TestPowerPointPaperMasterActions`, `TestPowerPointUnusedLayoutActions`, `TestSmartArtActions`, `TestWordFormFieldMacros`, `TestWordDrawingActions`, `TestExcelShapeActions`, `TestWordMLVBAProject`; three PowerPoint tests now hold the blocks, and every test of the actions' message its new wording. Over the 7,686 files of the corpus, 9 change, all by these entries: 22 blocks of actions read as text, on 6 presentations; 9 object verbs left empty on 1 presentation, counted as actions named by other than text and in `input.unread_content`; 4 form field notes on 2 Word files that gain their macros; the `input.active_content` message of all 9 (actions now read as text, object verbs on 3 presentations, fields that run a macro on the 2 Word files, once each); and with a new block one slide is no longer `part.no_text`. No file of the corpus has actions on a master or layout, and none changes with them. `TestPowerPointActionsOnLayoutsAndMasters` holds the blocks of a master's and a layout's actions in the stored part.
- **The soak test's claims are measured again** (bench/README.md), on 2026-12-09 at the main branch after v0.14.0: the run under the race detector took 4 minutes 41 seconds (it said three minutes), its heap reaching 1,050 MB; the 48 archives whose directory cannot be read, 42 of them read by their members' headers, are now recorded in `soak.json` (`archives_read_by_member_headers`).
- **Two corpus tests hold less memory, and `TestCorpus` no longer times the race detector** (tests only; apart from that timing under the race detector they check the same, with the same counts and messages). `TestFlatOPCReadsAsItsPackage` still compares four files at once, but holds one document of each at a time: the package's is written to JSON and its places kept aside before the Flat OPC form is written and read; the Flat OPC bytes are let go once the places are compared, before the document is checked; and "at byte N" is written into a JSON only where it gives a byte offset (the replacement copied every JSON, one of them over 250 MB). The tests' Flat OPC writer writes into one array of the final length, where a growing buffer held up to three times that (a 12 MB workbook of the corpus is over 300 MB as Flat OPC); its output is byte for byte the same over the 7,699 files under `testdata/fixtures` and `testdata/corpus`, 6,566 of which it writes as Flat OPC. `TestCorpus` checks each file's outcome as it is read, where it held every document until all were read; under the race detector it no longer fails a file that takes over 10 seconds, since the time then measures the detector, which makes reading 2 to 20 times as slow (a file that hangs is still caught by go test's `-timeout`). Over the corpus, `GOMAXPROCS=4`, the test process's peak resident memory: `TestFlatOPCReadsAsItsPackage` 2,403 to 2,786 MiB, now 2,121 to 2,199 MiB, and under the race detector 7,813 and 8,058 MiB, now 6,199 and 6,554 MiB; `TestCorpus` 586 to 657 MiB, now 531 to 541 MiB, and under the race detector 1,889 and 1,896 MiB, now 1,487 and 1,521 MiB (it failed there: the slowest file took 10.2 seconds). Neither is slower: 16.8 to 17.1 seconds, now 16.3 to 16.6 (234 seconds under the race detector, now 228); 1.8 to 1.9 seconds, now 1.3 to 1.4.
- The links at the end of this file name every release by its tag under github.com/go-fast-docs, and `[Unreleased]` compares the latest release with the main branch; the two Unreleased headings are one.
- **A Word `MACROBUTTON` field, and a `HYPERLINK` field whose address is `javascript:` or `vbscript:`, are active content.** The first runs a macro when clicked, the second a script when followed; neither was counted. Both are now counted in `input.active_content` (info) with go-fast-core's `fieldcode` (`Macro`, `ScriptLink`), in fields written in pieces or in one, as go-fast-msbin and go-fast-rtf count them: as a "field that runs a macro" (go-fast-odf's kind for a `text:execute-macro` field) and an "address that runs a script (javascript:, vbscript:)" (go-fast-html's kind for such a link): "1 field that runs a macro, 1 address that runs a script (javascript:, vbscript:); none of it is run". Their codes were already the fields' notes. A `w:hyperlink` element to such an address is counted too (below). `TestWordMacroButton`, `TestWordScriptLink`.
- **A link to an address that runs a script is active content in every format**: a Word `w:hyperlink`, a PowerPoint link of a shape or of text, an Excel cell's or drawing shape's hyperlink, each once for its relationship, and a Visio shape's link, each row of its `Hyperlink` section, whose address is `javascript:` or `vbscript:` (go-fast-core's `fieldcode.ScriptAddress`), is counted in `input.active_content` as the `HYPERLINK` field to one is, an "address that runs a script (javascript:, vbscript:)"; only the field was counted. Whatever the options. `TestWordScriptHyperlinkPrintAndActiveX`, `TestPowerPointScriptLinkAndActiveX`, `TestExcelScriptLinkAndActiveX`, `TestVisioScriptLink`.
- **An ActiveX control is active content**, an "ActiveX control" in `input.active_content`, once for each part of a `word/activeX`, `ppt/activeX` or `xl/activeX` folder, as go-fast-rtf counts `\objocx` and go-fast-msbin the object of one; nothing was said. The binary of its state its part names is handed to `Options.Child` as an embedded file, as rtf hands on the control's object; it was left out. A `CONTROL` field, which shows a control, is not counted again. A slide's or a sheet's control is handed on when the document is read a part at a time too (`File.Parts`, then `File.Children`, as the command reads it). `TestWordScriptHyperlinkPrintAndActiveX`, `TestPowerPointScriptLinkAndActiveX`, `TestExcelScriptLinkAndActiveX`, `TestActiveXStateHandedOnAPartAtATime`.
- **A Word `PRINT` field is active content**, a "field that sends code to the printer" in `input.active_content`: it sends its code (printer escape codes, or PostScript with `\p`, which the printer runs) to the printer when the document is printed; nothing was said. Read by go-fast-core's `fieldcode.Print`; its code was already the field's note. Andrew's decision (2026-12-09). `TestWordScriptHyperlinkPrintAndActiveX`.
- **A Word `DATABASE` or `RD` field refers outside the document**, counted in `input.external_reference` with the `INCLUDETEXT` and other such fields, by go-fast-core's `fieldcode`: a `DATABASE` field shows the result of a query of a database or another data source, an `RD` field names a file a table of contents or an index takes in. `TestWordDatabaseAndRDFields`.
- Over the corpus and the soak set (7,686 files) and the shared corpus's Visio files (26 dev, 12 held-out), JSON with default options, against the main branch built on go-fast-core v0.6.1: 44 of the 7,712 dev files change, only in `input.active_content` and in what is handed on, and none of the 12 held-out files. 35 count ActiveX controls (1 to 453; POI's `45540_form_*.xlsx` 40 each, as go-fast-msbin counts their .xls twins), and 32 of them hand on the binaries of their controls' states, 604 in all, which the command does not read (`child.unsupported`); in one, 2 of those could not be read to their end (`input.stream_damaged`). 5 count addresses that run a script, 5 fields that run a macro (`MACROBUTTON`), 2 a `PRINT` field.
- `bench/soak.json` is recorded again: 107 documents with `input.active_content` (69) and 1,258 embedded documents (654), by the entries above; 262 with `input.external_reference` (261), by go-fast-core v0.6.1, whose `fieldcode` counts `DATABASE` and `RD` fields as referring outside; 73 with `input.unread_content` (72) and 245 with `part.image_only` (244), by the reading of master and layout actions (#155).
- **The tracked-changes message counts in the singular for one**: `text.tracked_changes` says "1 insertion, 1 deletion; text is given with all changes accepted", where it said "1 insertions, 1 deletions"; other counts are unchanged. `TestTrackedChanges`.
- `bench/README.md`: the fuzz campaign is the nightly workflow's, with the executions of each of the 18 targets in its run of 2026-12-08; the targets that moved to go-fast-core are named there, and the figures of 2026-11-21 are gone. `bench/soak.json` is recorded again, and the soak section's counts with it: the same 6,703 files, read or refused as before; the warnings and embedded documents counted are those of the releases since it was last recorded on 2026-11-26 (654 embedded documents, from 839, since v0.8.0, which unwrapped embedded OLE objects).
- **The command writes Markdown and text a part at a time**, as it already wrote JSON: a sheet, a slide or a Word document's body as soon as it is read, so that it holds about one part and not the whole document; the bytes are those of the document read whole. With `-children=separate` a document is still read whole. The command's own JSON part writer is gone: JSON, Markdown and text are written by go-fast-core's `PartWriter` (`JSONWriter`, `Renderer`), the same bytes as before; go-fast-msbin's command does the same. Over the fixtures and the corpus files of its formats, its output is byte for byte that of the command before: JSON, Markdown and text with the default render options, Markdown and text with `-furniture -stored -part-markers -loc-markers`, JSON and Markdown with `-children=separate`. Needs the go-fast-core release that has `PartWriter`.
- A sheet's page headers and footers are read by go-fast-core's `headercode`, which go-fast-msbin uses for `.xls` sheets too, in place of this library's copy of the same code. One fix comes with it: a character beyond ASCII written right after `&`, or within a colour's code (`&K` and six characters), was cut, and the bytes left of it were read as U+FFFD; it is kept whole now. Every other header and footer reads as before: JSON and Markdown (with headers and footers) over the 4 workbook fixtures and the 1,971 workbooks of the corpus and soak set (.xlsx, .xlsm, .xltx, .xltm, .xlsb) are byte for byte the same.
- **XML nested deeper than 512 elements no longer loses the rest of the part.** The scanner ended a part at such an element, so everything after it was lost, with `limit.exceeded` "the document body is cut off" (or "the sheet is cut off"): a paragraph in 300 nested content controls took every paragraph after it with it. The elements past the bound are now read as part of the element around them and counted in the document's one warning of what the scanners' bounds cut ("bounds of the XML scanner reached: 93 elements nested too deep read as part of their ancestor"), and the part is read on (go-fast-core's `xmlscan.Options.FlattenDeep`, in every reader of Word, Excel, PowerPoint, Visio, chart, diagram and property parts, and of Word 2003 XML). What the deep elements hold is left out where it is in a tag the reader reads (the deep paragraph's text: its `w:p`, `w:r` and `w:t` are among the elements counted). Files nested no deeper read as before: JSON and Markdown (with headers and footers) over the 6,702 Office files of the corpus, the soak set and the fixtures are byte for byte the same but for the one nested that deep (Apache POI's `deep-table-cell.docx`), whose text read is the same, 507 of its 15,000 words, those before the bound (the entry above reads the rest), and whose warning is now the count, 57,965 elements, on the document, where it was "the document body is cut off" on the body. `TestDeepNesting` (a paragraph in 300 content controls, a run in 600 smart tags, a cell in a sheet; and nesting at the bound, read whole); `TestWordDamageAndLimits`'s deep case now checks that the paragraph after the deep tables is read, and `TestPowerPointDeeplyNestedGroups` that the warning gives the count encoding/xml finds; both find it on the document, where the scanners' cuts are said, no longer on the part.

## [0.14.0] - 2026-12-08

- **The module moved to `github.com/go-fast-docs/go-fast-ooxml`**, with the repository, which is now in the go-fast-docs organisation. Import it by its new path. Earlier versions stay available under the old path, `github.com/AOShei/go-fast-ooxml`, from the Go module proxy.
- Pins go-fast-core v0.5.0, the same move for core: its types now come from `github.com/go-fast-docs/go-fast-core`, which is why the minor version goes up. The documents the library returns are unchanged.
- The command's note for an embedded file it does not read, which points to the command gofast and appears in the document's warnings, names `github.com/go-fast-docs/go-fast`.

## [0.13.4] - 2026-12-07

What a file stands for no longer decides what is held while it is read: readers held memory in proportion to what the file stands for, not to the limit they were read under. Measured by `TestAmplification` (go-fast-core's `limittest`: the peak heap at a limit of 4 and 16 MiB, which may not pass 16 times the limit and 32 MiB; a case about the text limit sets `MaxDecodedBytes` to the same limit) and by `TestTextLimitAlone`, which reads the inputs of the text-limit fixes under `MaxTextBytes` alone. Output is unchanged for a document that reaches no limit.

- **A sheet reserves room for its cells by what the limits leave, not by the size its member declares.** Past 4,096 cells a sheet foresaw how many it would hold from the bytes read so far and the size the archive declares for its member, bounded only by `Extractor.MaxCells`: a member that declares 1.6 GB of one-digit cells had 20 million cells (640 MB) reserved at once. The guess is now bounded as well by what the decompression budget lets the rest of the member be, and by the cells the text budget has room for. A sheet of one-digit cells under `MaxDecodedBytes`: peak 621 and 635 MiB, now 29 and 58 MiB.
- **A cell counts its `CellCost` while the sheet is read**, as it does when its table is made. Reading stopped once the cells' text alone could not fit, so a cell of one digit was kept for each byte of the limit, 17 times as many as the tables could hold. The same sheet under the text limit: 620 and 633 MiB, now 27 and 90 MiB (under `MaxTextBytes` alone: 625 and 648 MiB, now 27 and 90 MiB); one shared string in every cell, at 16 MiB: 55, now 23 MiB.
- **With `Options.Cells`, a cell's formula and stored value count as they are kept**, against the text budget the table takes them from when it is made (taken once; what is counted while reading only decides where reading stops). A formula shared by many cells is a new string for each; reading counted only the cells' text, so one formula of 8 KB shared by 205,000 cells was kept 205,000 times (1.6 GB) before the tables cut it off: 1015 and 1880 MiB, now 5 and 21 MiB.
- **A Word text element is measured as it is read**, not once it is whole: `w:t` was read to its end before the paragraph's size was checked, so one element of 256 MiB was held, and copied into the paragraph, whatever the limit. What was read of it is now measured each time it has doubled, past 64 KB, as the paragraph would hold it (cleaned, without the white space its ends may lose); once the paragraph could not fit in what is left, the reading ends there with `limit.exceeded`, as it did once the element had been read. A document embedding documents eight deep, each with a document of one 256 MiB paragraph beside it, under `MaxTextBytes` alone: 1689 and 1690 MiB, now 11 and 39 MiB.
- **A Visio page turns each shape into blocks as soon as it is read, and lets it go.** Every shape of a page (up to the 262,144 a page keeps, over 500 bytes each) was read and held before any was charged to the text budget. A master's text, 1 KB, shown by each of 1.7 million shapes, under `MaxTextBytes` alone: 147 and 179 MiB, now 12 and 42 MiB (under the text limit with the decode limit: 24 and 95 MiB, now 13 and 42 MiB). The warnings come in the same order, and the page's damage and its places outside the file are counted, as before. The master of an instance is now read when the shape is reached, while the page is read: where the decompression limit cuts a page with masters, it may cut it at another place than before (it is said as before).
- **A Visio background page is read under the limit on text.** It was read with no budget, once, for every page behind which it stands, and all its blocks kept before any page was charged for them: 1.7 million shapes showing a master's kilobyte of text on a background page held 541 and 326 MiB under `MaxTextBytes` alone. It is now read under a budget of its own of the limit on text (so that where it is cut does not depend on which page reads it first), and charged to each page that shows it as before; a page whose background page was cut off says so: 12 and 43 MiB.
- **What a Visio drawing holds of shapes before it shows them is bounded by the limit on text**: the shapes of a group, read whole before the group is shown, the shapes of the masters read, and the style sheets. Each counts as a block of its text and a table of its rows would (`BlockCost`, `CellCost` and their bytes), and once those held pass `MaxTextBytes` (the whole limit, not what is left, so that the place does not depend on the order pages are read in) no more are read, and the page, or the document for style sheets, says so with `limit.exceeded` ("the shapes past it are not read"). Only the fixed bound of 262,144 shapes bounded them: one group of 1.7 million shapes, under `MaxTextBytes` alone, 155 and 183 MiB, now 27 and 99 MiB; a master of 1.7 million shapes with a kilobyte of text each, 404 and 384 MiB, now 12 and 23 MiB; 300,000 style sheets at 4 MiB, 159, now 18 MiB (`TestVisioSharedSheets`). At the default limit (256 MiB) the bound is reached only past a million shapes. Masters and style sheets past the 262,144th were dropped without a word; they are now said (`limit.exceeded`, "masters past 262144 were not read"). **The result does not depend on the number of workers**: a master is read when a page first asks for it, so with several workers which master passes the limit depends on which page asks first; once the masters held pass it, even with their last shape, the drawing is read again in order, as for any other limit, and until then every master is read whole, as in order. Style sheets are read before any page, and a background page on a budget of its own, so neither depends on the order. `TestVisioMastersAnyWorkers` reads such drawings 20 times with one worker and with eight (for masters, failed before: with eight workers a master was read whole that the reading in order cuts off).
- **A Word field code is read only as far as it is kept** (64 KiB): `w:instrText` was read whole and then cut, so one field code of 1.6 GB held 3 GB; now 3 MiB. The code kept is the same.
- No change in speed: `BenchmarkExtract` on `large.docx` and `large.xlsx`, one worker, six runs each, by turns: median 49.9 to 48.4 ms and 489.5 to 487.5 ms, bytes allocated the same. A drawing of 20,000 shapes with text and shape data (a tenth of them in groups) and a document of 20,000 fields, one CPU, twelve runs by turns: within 2%, either way, bytes allocated the same.
- Output unchanged: go-fast v0.6.7 with this version against v0.6.7, over the whole shared corpus (13,727 files, development and held-out), JSON, Markdown and JSON with spans: no file changed.
- Pins go-fast-core v0.4.9, for `limittest` (tests only).

## [0.13.3] - 2026-12-04

- **A part whose name holds a control character gives no path** (go-fast-core v0.4.6's `PathOK`): the body's `Part.Path`, a block's `Loc.Path` in another part (notes, comments, headers), an embedded file's `Source.Origin`, a chart column's embedded workbook. Such a name (U+0080, or U+0000 through a `%00` in a relationship's target) gave a path that go-fast-core's `Validate` refuses. The part is read all the same; its blocks have no byte place, as a part made in memory has none. `TestPartNamesWithControls` (fails on v0.13.2 at the part's path, the note's place and the child's).
- Pins go-fast-core v0.4.6.

## [0.13.2] - 2026-12-04

- Pins go-fast-core v0.4.5: non-ASCII text is cleaned in whole stretches (French text about a fifth faster to clean, CJK text twice as fast); output unchanged (Markdown and text the same as v0.13.1 over 250 corpus files).
- The README states how a workbook table's rows are placed: row *i* is the first row of its `loc.range` plus *i* (all 10,869 sheet tables of 300 corpus workbooks have a row for each row of their range), and so `Table.RowLocs` is left empty for workbooks, as in go-fast-msbin.

## [0.13.1] - 2026-12-04

- **A large Word document's body is collected with half the memory**: its blocks go into chunks of 1,024 copied once into a slice of the exact length, where a slice grown by append allocated about five times its size (it grows a quarter at a time). Since go-fast-core v0.4 gave every block its places (40 bytes more each), reading the generated 50 MB `large.docx` allocated 50 MB, over the 48 MB ceiling of `TestLargeFileBudgets` (a local test: the generated files are not in the repository); now 25 MB. In process, one CPU, five passes: `large.docx` 272 to 146 MiB allocated, instructions 0.1% fewer; the corpus's 195 `.docx` files the same (they fit one chunk, which is used as it is). Output unchanged: JSON and Markdown byte for byte the same over the corpus (788 files), the shared corpus's Office files and the generated files. `TestBlockList`.

## [0.13.0] - 2026-12-04

- **Each column of a chart's table says which cells it is taken from** (`Table.ColLocs`, go-fast-core v0.4.2; the source-traceability audit's fix 10): its series' reference as the file writes it (`c:f`, `cx:f`), with its sheet: `Sheet1!$B$2:$B$9` for a series' values, the categories' range for each category column. A chart of a workbook names the workbook's own cells; a chart of a document or presentation names the cells of the workbook embedded with it, whose member `Loc.Path` gives (`word/embeddings/Microsoft_Excel_Worksheet.xlsx`). None where the cells are in no workbook of the file (a chart linked to a workbook outside it, or with no workbook), and none for a reference that is not one range of one sheet (a defined name, a union, another workbook's cells). `TestChartColumnRanges`, `TestIsRange`.
- **The command has `-loc-markers`** (go-fast-core v0.4.2): in Markdown and text, a line before each block with its place.
- Pins go-fast-core v0.4.2. Over the corpus (788 files and the shared corpus's Office files, held-out run and counted only): output the same but for the column places; 181 chart columns gained one (charts of Word and Excel files; most presentation charts in the corpus are linked to workbooks outside their file).

## [0.12.0] - 2026-12-03

- **Every embedded file says where it stands** (`Source.Origin`, go-fast-core v0.4; the source-traceability audit's fix 9): the part that embeds it (the Word body, a slide, a sheet, a page) and the package member it is, as the file names it (`Loc.Path`, `word/embeddings/Book1.xlsx`). **In a Word body, an embedded object's picture names its document** (`Attrs["child"]`, its number among the children). Every embedded file of the corpus (20 in Word, 39 in PowerPoint, 13 in Excel) has its part and member; 11 Word object pictures name theirs. A slide's or sheet's picture does not yet: their parts may be written before the embedded files are handed on. Output otherwise the same over the corpus.
- **The command writes embedded files as documents of their own with `-children=separate`**, each after its document, its `source.origin` giving its path, parent, part and member; JSON is then a document a line rather than a part at a time. `TestChildrenSeparate`.

## [0.11.0] - 2026-12-03

Source traceability for Word (the audit's fix 2 and 7: `.docx` blocks had no place but Word's paragraph id, 6.9% of them). Pins go-fast-core v0.4.0.

- **Every Word block records its location in its member**: `Loc.Offset`/`Length`, the bytes of its element, in the body's `Part.Path` (`word/document.xml`, new) or the member `Loc.Path` names (new): a paragraph its `w:p`, a table its `w:tbl` and **each row its `w:tr` in `Table.RowLocs`** (new), a footnote, endnote or comment its element in its part, a header or footer paragraph its `w:p` in `word/header1.xml` and the like, a picture its `w:drawing`, `w:pict` or `w:object`, a field's code note (and a form field's choices or state) its field from begin to end mark or its `w:fldSimple`, text a tracked change removed its `w:del`. Over the corpus's 195 `.docx` files, 99.3% of blocks are placed (the rest: stored data); every place begins at the element it should, and ends at its end. A start tag's place is taken from the scanner before it reads the tag, Word writing no white space between elements: no cost of spans in the scanner.
- **Flat OPC**: places in the file itself (`Part.Path` and `Loc.Path` empty), from where the part stands in it (go-fast-core's `opc.Package.FileOffset`); a part the file holds in base64 is named, its places in the part. Every one of the 6,502 corpus files written as Flat OPC points at the same bytes as its package (`TestFlatOPCReadsAsItsPackage` now checks this, and no longer requires the same offsets). WordprocessingML 2003, translated into parts in memory, gives no byte place.
- **`Loc.Page`: the page Word last laid the block out on**, counted from Word's marks of where it broke pages (`w:lastRenderedPageBreak`) and explicit page breaks (`w:br w:type="page"`, `w:pageBreakBefore`; a mark right after one is the same break), for body paragraphs, tables (their first row's page) and rows. **Given only where they agree with the page count Word stored** (`docProps/app.xml` `Pages`): Word writes no mark where a page breaks between the rows of a table, and a document whose marks fall short would get wrong pages after the first such break, so it gets none. Over the corpus: 38 `.docx` files have marks, 23 agree with their count and get pages.
- Tests `TestWordPlaces` (exact bytes of paragraphs, a footnote, a table and its rows; pages; none when the count disagrees); `FuzzDocx` checks every place lies inside its member (2.25 M inputs); `FuzzFlatOPC` 150 s. Output otherwise the same over the whole corpus (Word, Excel, PowerPoint; with and without spans).
- Cost on the corpus `.docx` files: +1.0% instructions, +2.3% bytes (the rows' places).

## [0.10.2] - 2026-12-03

- **Pins go-fast-core v0.3.4; the command's `-key` is core's** (`AddKeyFlag`, `ReadKeyFile`), the reader that moved there from this command so that every command reads key files the same way. The flag, the keys it reads and what it refuses are unchanged; two messages now say "files encrypted for a certificate" where they said "Office files", and an encrypted key "is not read" where it said "which this command does not read". The library's output is unchanged.

## [0.10.1] - 2026-12-03

- **An embedded file is handed to the child extractor as bytes it may keep** (go-fast-core v0.3.1's `OwnedBytes`): the object was read for itself alone, so go-fast-pdf reads an embedded PDF in place, without a second copy. Output unchanged. `TestOwnedChild` checks it.

## [0.10.0] - 2026-12-03

- **A macro's language is `Block.Language` (go-fast-core v0.3.0, schema 0.4)**, `"language"` on the block in JSON, where it was `Attrs["language"]`: VBA modules (`vba`) and Excel 4 macro sheets (`excel4`) in the stored part.

## [0.9.0] - 2026-12-02

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **Pins go-fast-core v0.2.5; the command writes its JSON with core's
  `AppendJSON`** (`Document.AppendJSON` for the document's own fields
  and what follows its parts, `Part.AppendJSON` and `Block.AppendJSON`
  for each part and block, indented to the depth they stand at), in
  place of `encoding/json`, and the cells of a table with core's
  `AppendJSONString` (v0.2.5), straight into the output's buffer, so the
  whole document is in the form `AppendJSON` writes on every toolchain
  (built by Go 1.26, `encoding/json` would write a byte that is not
  UTF-8 in a cell as `\ufffd`, and U+FFFD everywhere else). The command
  no longer encodes with `encoding/json`, and the program is about 1 MB
  smaller. The command still
  writes a part at a time, a block at a time and a table a row at a
  time, never the whole document's encoding, and the output is the same
  bytes: the command at the previous main and this one, run over 9,234
  files (the Office files of the corpus, the .docx, .xlsx and .pptx
  twins of go-fast-msbin's corpus, the fixtures, and the 38 Visio files
  of the shared corpus) (one input indented; 40 inputs to a run, one
  line each; with `-spans` and `-workers 4`; Markdown), wrote the same
  standard output, standard error and exit status in all 19,170 runs of
  each. The command keeps one buffer from one document to the next,
  dropped after a document that grew it past 64 MiB; it holds about one
  block's encoding. Whole-command instructions (every instruction of the
  process, one worker, each batch in runs of 100 files, the fewest of 5
  rounds), against the previous main: Word (4,240 files) −8.2%, Excel
  (3,076) −3.7%, PowerPoint (1,758) −8.2%, Visio (63) −7.6%. Of that,
  core v0.2.4 with the command as it was gives −2.2%, −2.7%, −3.4% and
  −2.3%; the JSON writing alone −6.1%, −1.0%, −4.9% and −5.4%. Peak
  resident memory, the least of 5 runs: `poc-shared-strings.xlsx` (64 MB
  of text) from 18.4 to 20.5 MiB, `large.xlsx` 74.6 to 75.1 MiB,
  `large.docx` 43.1 to 43.6 MiB and `large.pptx` 22.5 to 24.5 MiB with
  one worker; with the process's transparent huge pages turned off,
  `poc-shared-strings.xlsx` takes 14.4 to 15.1 MiB before and 15.0 to
  15.6 MiB after, the rest being one more 2 MiB huge page in the
  program's static data, where the larger program now places variables
  the runtime uses. The cells written with `AppendJSONString` in place
  of `encoding/json` (measured last, against the main that already had
  the rest): writing the rows of every sheet of the Excel batch (35.6
  million cells) takes 31% fewer instructions, the whole command Excel
  −2.3%, Word −0.3%, PowerPoint +0.1%, Visio +1.2%; the same bytes in
  all 19,170 runs; `poc-shared-strings.xlsx` peaks at 18.2 MiB rather
  than 20.7 MiB.
- **Pins go-fast-core v0.2.3.** The command uses core's
  `Document.Remarks` (the line on standard error naming a document's
  warnings of severity error) and `PointToGofast` (the message of an
  embedded file it does not read names `gofast`) in place of its own
  copies; what it writes is the same.
- **The command lists an embedded file that is not an Office file with
  `child.unsupported`**, as the other go-fast commands do, not
  `child.failed`: a PDF, an image or an RTF file embedded in a document
  was taken for a damaged Office file, since the library calls input that
  is neither a zip archive nor XML malformed. The command now looks at
  the file's first bytes (a zip archive, a compound file or XML may be an
  Office file); a damaged Office file is still `child.failed`. The
  message of every embedded file the command does not read (also a zip
  that is not an Office file, a 97-2003 file, XML of another kind) ends
  by naming the command `gofast` of go-fast, which reads them.
- **The command says where embedded files of other formats are read.**
  They are still listed only; the command's documentation and the README
  now name the umbrella command `gofast` of go-fast, which reads documents
  with files of other formats in them. Library commands hand embedded
  files only to the extractors they already import, one way
  (go-fast-core's README, Dependencies). Documentation only.

## [0.8.0] - 2026-12-02

### Performance

Measured in the library with the processor's count of user-space
instructions (one worker, best of three runs) against the commit before
each change; the output is the same, byte for byte, over the corpus and
the benchmark batches (8,682 files).

- **Word: a style's inheritance is resolved when the style is first
  used** (F8). Every style of a styles part, the main one's and the
  glossary's, had its inheritance folded in as the part was read. Now a
  style is resolved the first time a paragraph or run asks for it, the
  default paragraph style included. Templates read their glossary's
  styles, twice the main ones. Measured with one worker:
  - Word templates (87 files): −2.0% instructions, −5.4% allocations.
  - Word batch: −0.5% allocations, instructions unchanged.
  - PowerPoint: unchanged.
  - The output is the same, byte for byte, over 12,180 files.
  - Reading the glossary's styles costs 19% of a template's
    instructions; leaving them out would change the blocks. A reader
    that only notes where each style is and reads it when it is first
    used was measured and not taken: +8.7% instructions on templates.
    The building blocks use 59% of the glossary's styles, with the
    styles those are based on (8,273 of 14,039 in 78 glossaries), and
    passing over a style with the scanner's `Skip` costs nearly what
    reading it does, so each used style is paid for twice.
- **OLE objects nobody reads are named from their first kilobytes**
  (F2). With no `Options.Child`, an embedded OLE object is named, typed
  and measured, but its file is not handed to anyone. Since go-fast-core's
  `oleobject` arrived, every such object was decompressed in full and
  unwrapped to do that. Now its part is decompressed only as far as
  that needs: the compound file's header and directory, the start of its
  `\x01Ole` stream, and, for a packaged file, the packager's header.
  That is the first 2% to 40% of the object. Where that is not enough
  to be sure (a read that fails, a compound file that does not open, a
  packager's header longer than 64 KiB), the object is read whole as
  before. With a child extractor nothing changes.
  - `2exe.docx` (two packaged programs): −80.8% instructions, −66%
    bytes allocated.
  - `58325_db.xlsx` (three objects): −75.0% instructions, −78% bytes.
  - Word batch −0.3%, Word templates −0.3%, Excel −0.2%, PowerPoint
    unchanged (one worker).
  - The output is the same, byte for byte, over 12,180 files.
    `TestNameObjectAsUnwrap` checks every OLE object of the corpus
    (382) against the whole unwrapping; 372 are named from their first
    part.
  - A part that is damaged or would exhaust the decompression budget
    past the bytes read is no longer found to be so when nobody reads
    the object, as before go-fast-core's `oleobject` (v0.7.6).
- **The package's own relationships are read once** (F1). The main
  part, the document properties and the custom properties each read
  `_rels/.rels` again: four times a file since the custom properties.
  They are now read the first time they are needed and kept. Measured
  with one worker (`Options.Workers` 1):

  | Batch | Instructions | Allocations |
  |---|---|---|
  | Word (1,411 files) | −0.8% | −2.9% |
  | Word templates (87) | −1.2% | −2.2% |
  | PowerPoint (70 files) | −0.7% | −2.3% |
  | Excel (499 files) | −0.1% | −3.3% |

  The output is the same, byte for byte, over 12,180 files.
- **Word: the glossary document is read only as far as its count
  needs.** Once a building block is known to hold text, the rest of its
  body is skipped element by element. On the 92 Word templates of the
  corpus, which carry the glossaries: −0.4% instructions. The glossary
  still costs up to 3.5 times the rest of a template (Oriel Resume),
  because skipping an element still reads its markup; go-fast-core's
  scanner will skip without reading it (v0.2.0), and the glossary then
  costs about what its building blocks' first lines do.
- **Word: the code of a field is split into words only for a
  hyperlink.** Every complex field's code was split when its result
  began, to look for a `HYPERLINK` target; its type (go-fast-core's
  `fieldcode`, which the field's count needs anyway, now read once) is
  looked at first. `01466.docx`, a document of many fields: −18.4%
  instructions, −38% bytes allocated; the Word batch (1,411 files):
  −0.5%.
- **Content in two forms with many objects is read in time in
  proportion to them** (`mc:AlternateContent`, whose second form names
  the first form's objects again, which are not counted twice). Each
  object of the second form was looked for among all of the first's:
  100,000 objects took 6 to 17 seconds; now a twentieth of a second. A
  form of up to 16 objects is searched as before. The batches: no change
  (within ±0.2%).
- **Charts: a series' sets of values are read in time in proportion to
  them, and bounded.** Each set (`c:val`, `c:yVal`) was put before
  those already read, so that 40,000 of them took 6 seconds, and none
  was left out. Now at most 8 sets (values and bubble sizes together)
  are read, as for the newer charts (`cx:`), and the rest are counted
  in `limit.exceeded` ("sets of values of a chart series past 8 were
  not read"); 40,000 take a few milliseconds. A series has one set of
  values, two for a bubble chart: no file of the corpus changes.
- **Excel: a sheet's cells are copied once or twice as they are read,
  not every time there are a quarter more.** Past 4,096 cells, how many
  the sheet holds is foreseen from how many were read in the bytes of
  its part read so far, bounded by what the rest of the part could hold
  and by `Extractor.MaxCells`; a guess too small is made again. The
  rectangle a sheet declares (`dimension`) is not used: it often takes
  in a million empty rows, and some writers leave it out. `large.xlsx`:
  −64% bytes allocated (431 to 153 MB), −2.1% instructions, peak memory
  178 to 142 MB; the Excel batch (499 files): −29% bytes (1,514 to
  1,073 MB), −2.6% instructions, the largest sheets −40% to −64%; a
  file of small sheets may allocate up to 0.6 MB more where the guess
  was too large (12 MB more over the batch against 445 MB less).

### Removed

- **The deprecated names of warning codes** (Andrew, 2026-12-01):
  `WarnPropertiesDamaged`, `WarnPropertyTruncated`,
  `WarnControlCharsRemoved`, `WarnUnreadContent`, `WarnPartDamaged`,
  `WarnFormulaNoValue`, `WarnRegionSplit` and `WarnDecrypted`, kept since
  v0.1.x as aliases of the codes go-fast-core shares. Use go-fast-core's
  names: `gofastcore.WarnInputStreamDamaged`,
  `WarnTextControlCharactersRemoved`, `WarnInputUnreadContent`,
  `WarnTableFormulaNoValue`, `WarnTableRegionSplit`, `WarnInputDecrypted`
  (or `Metadata.Encrypted`); `WarnPropertyTruncated` was no longer
  raised (its cuts are `limit.exceeded`). The library's own codes,
  `WarnTableFlattened` and `WarnIntegrityMismatch`, stay.

### Changed

- **go-fast-core v0.2.2 is required.** Its `xmlscan` now matches an end
  tag to its start tag byte for byte, and takes a prefix that is not
  declared (an element's, or an attribute's that is read) as an error,
  as Namespaces in XML requires; its `oleobject` gives a storage whose
  only stream that could hold the file is empty as the storage itself
  (`application/x-ole-storage`). Over the test corpus, the Visio set of
  the shared corpus and the fixtures (7,741 files, the held-out ones run
  and counted only), as JSON with spans, one file's output changes: a
  fuzzer's damaged .xlsx of LibreOffice's tests (`forcepoint107.xlsx`),
  whose sheet is cut off already, names the undeclared prefix in its
  `part.failed` message instead of a later end tag that does not match.
  A test of OMML that used an undeclared prefix for "an element of no
  vocabulary" now declares it.
- **Word lists are counted by go-fast-core's `numbering`**. This is the
  engine go-fast-msbin and go-fast-rtf also use, built from this
  library's `internal/wml/numbering.go`, so a document numbers its
  lists the same in .docx, .doc and .rtf. The library still reads
  `w:numbering` itself, into `numbering.Lists`, and still counts the
  label templates it cuts (`limit.exceeded`). Its own engine (counters,
  number formats, numbering-style links) is removed. Output is byte for
  byte the same over the 12,216 files compared (the corpus, the bench
  files, the shared Visio files and go-fast-msbin's `.docx`, `.xlsx`
  and `.pptx` twins).
- **go-fast-core v0.2.1 is required.** Its `oleobject` now takes the
  stream that holds an embedded object. As a result, 53 Word, Excel and
  PowerPoint documents in the old binary formats, embedded as OLE
  objects in 23 files of the corpus and the `.doc` twins, are now named
  (`oleObject2.doc`, `application/msword`, with their size) and reported
  with `child.unsupported` (warning), as this library does not read the
  binary formats. Before, an empty stream beside them was taken for the
  object: `child.failed` (error), "input is 0 bytes". No other output
  changes.
- **Word: no numbers in a cell merged into the one above it**: a
  numbered paragraph in a cell merged into the cell above it
  (`w:vMerge` continue) is neither numbered nor counted. This is how
  Word shows the column, and how go-fast-msbin gives it for `.doc`.
  Before, it counted, and its label was added to the merged cell's
  text, so a column merged in groups read `1.\n2.\n3.`, `4.`, ... where
  Word shows `1.`, `2.`. Its text, if it has any, is still the merged
  cell's.
  - **In the corpus:** 1 of 8,682 files changes, LibreOffice's
    `tdf147646_mergedCellNumbering.docx`: its column now reads 1. to 6.
    (before this PR it was empty; with the previous commit it read
    1. to 14.). The `.docx` twin of govdocs `000973` that go-fast-msbin
    compares with now gives the bullet-only cell `▪` (the previous
    commit), as msbin does.

- **Word: a numbered paragraph with no text keeps its label in a table
  cell**: in a table cell, a numbered paragraph with no text of its own
  now gives its label as a line of the cell's text. So a numbered column
  is "1.", "2.", ... as Word shows it, and as go-fast-rtf gives it
  (Andrew, 2026-12-01). Before, such a cell was empty. In the body,
  such a paragraph still gives no block and still counts in its list.
  - **In the corpus:** 45 of 8,682 files change, no held-out file among
    them. 638 empty cells gain their number, and 19 cells that had text
    gain a line for an empty numbered paragraph after it (`(1) W` becomes
    `(1) W` and `(2)`).

- **Equations: no text is lost, whatever surrounds it**: every `m:t`
  in an equation now reaches its linear form in the file's order. The
  only exceptions are deleted text (`w:del`, `w:moveFrom`, `w:delText`)
  and properties. Three things changed:
  - A Word element directly inside a structure (`w:r`, `w:ins`) is
    read. Before, it was skipped, so `x`, an inserted `y`, `2` gave
    `x^2`.
  - An element of another vocabulary, or one Word does not put in an
    equation, has its runs read. Before, it was skipped with its text.
    So was an element of a run other than its text.
  - An argument written before one that comes ahead of it in the linear
    form is kept with the argument before it. For example, an exponent
    written before its base gives `^(2 x)`.

  The `FuzzLinear` check now asks for all of it. The CI inputs that
  showed the gaps are kept as seeds. Equations as Word writes them are
  unchanged.
  - **In the corpus:** no file changes.

- **Equations: text outside a structure's own parts keeps its place**:
  in the linear form (UnicodeMath) of an equation, what a structure has
  that is not one of its own parts (a run directly inside a script, a
  part of another name, a second numerator) now stays in the file's
  order. It goes with the part before it, or before the structure when
  no part comes before it. Before, it was put after the whole structure,
  so an `m:sSup` with a stray run and no `m:e` gave `^2 b` for `b`, `2`.
  The `FuzzLinear` fuzz smoke in CI found it, and the input is now a
  seed. The fuzz check now compares only the text of the element it
  reads; a second seed is the input that showed the old check was
  wrong. Structures as Word writes them are unchanged.
  - **In the corpus:** no file changes.

- **Charts: data labels of their own and text boxes are read** (B8):
  a data label with text of its own (`c:dLbl` with `c:tx/c:rich`) and
  a text box drawn on the chart (`c:userShapes`) are paragraphs after
  the chart's tables, in all three formats, one each, its lines a line
  break apart. Before, they were counted in `input.unread_content`
  ("text box drawn on a chart", "chart data label with its own text"),
  whose two kinds are gone.
  - **In the corpus:** 34 of 8,682 files change: 108 labels and 32
    text boxes read in place of being counted.

- **PowerPoint: the tables, charts and SmartArt diagrams of layouts and
  masters are read** (O4), when they are the layout's or master's own
  (not in a placeholder), and given on every slide that uses it, as its
  text and pictures are; what their charts hold that is not read is
  counted once. Before, they were skipped with no word.
  - **In the corpus:** no file changes: the two presentations with a
    table of a layout's own have no slide that uses that layout.

- **Excel: pictures placed in cells are read** (O7): a cell whose value
  is a picture (Excel 365's rich values: the cell's `vm`,
  `xl/metadata.xml`, `xl/richData`) gives an `image` block at the cell,
  with the alternative text the rich value has, beside the value the
  cell keeps for older programs (`#VALUE!`). Before, only `#VALUE!` was
  given and the picture was lost with no warning.
  - **In the corpus:** 2 of 8,682 files change: 15 pictures (3 in
    PhpSpreadsheet's `drawing_in_cell.xlsx`, 12 in a bench workbook).

- **Excel: page headers and footers are read** (O5): `headerFooter`
  (odd, even and first page) gives `header` and `footer` blocks in the
  sheet's part, the headers before its cells and the footers after
  them, as a Word document's are; the renderers leave them out unless
  asked for. The code they are written in is read: the left, centre and
  right sections a tab apart, the fields Excel fills in as its dialog
  names them (`&[Page]`, `&[Pages]`, `&[Date]`, `&[Time]`, `&[File]`,
  `&[Tab]`, `&[Path]`, `&[Picture]`), "&&" an "&", and what sets how the
  text looks left out. An even page's where odd and even pages do not
  differ, and a first page's where the first does not, are declared
  `hidden`. Before, they were lost with no warning. (go-fast-msbin is
  to give a `.xls` file's HEADER and FOOTER records in the same form.)
  - **In the corpus:** 300 of 8,682 files change: 684 headers and 942
    footers (41 of them hidden); 47 sheets that had no text now have
    these.

- **Excel: the messages of data validations are read** (O6): the title
  and text of the input message (`promptTitle`, `prompt`) and of the
  error message (`errorTitle`, `error`) of any kind of validation are
  `attribute` notes at the cells it is for, the attribute's name in
  `attribute`, following the table those cells are in. Before, they were
  lost with no warning.
  - **In the corpus:** 55 of 8,682 files change: 2,273 notes (738
    prompts, 257 prompt titles, 671 errors, 607 error titles).

- **PowerPoint: sections are the document's outline** (O11): the
  sections a presentation names (`p14:sectionLst`) are
  `Document.Outline`, each section's name at level 1 with the number of
  its first slide (0 for a section with none), as the presentation's own
  table of contents. `File.Outline` gives it too, and the command writes
  it in the JSON it streams. Sections past 4,096 are counted in
  `limit.exceeded`. Before, they were not read.
  - **In the corpus:** 25 of 8,682 files change: 67 sections.

- **Word headers and footers with the same text are given once** (O9),
  as go-fast-msbin and go-fast-odf give them: a header or footer whose
  text is that of one already given and shown is left out (each section
  of a document may have parts of its own that say the same). The
  README now says where they stand: headers before the body, footers
  after it.
  - **In the corpus:** 125 of 8,682 files change: 144 header and 68
    footer blocks fewer, with the 65 pictures and 52 notes they held.

- **Word: the text of WordArt is read** (O2; `v:textpath string`, a
  watermark is one): a paragraph a line after the paragraph the shape is
  anchored in, a line of the header in a header, as go-fast-msbin and
  go-fast-rtf give it. Before, it was lost with no warning.
  - **In the corpus:** 40 of 8,682 files change: 34 header lines (the
    watermarks) and 70 paragraphs; 9 of them had a part with no text,
    which now has some.

- **Check boxes and list boxes give their state and entries** (O8), as
  go-fast-odf gives a form control's: a ticked check box is a block
  `checked` (`mixed` for an Excel check box in the third state), with
  its name in `field` and `control` `checkbox` (or `radio`): in Word, a
  legacy `FORMCHECKBOX` field (`w:checked`, `w:default`) and a check box
  content control (`w14:checkbox`), after their paragraph; in Excel, a
  form control (`ctrlProps`, `checked="Checked"`), at its cell. An Excel
  list or combo box gives the entries of its range (`fmlaRange`) on the
  same sheet as a `choices` note there. A box that is not ticked gives
  nothing more than its label. Controls past 4,096 on a sheet are
  counted in `limit.exceeded`.
  - **In the corpus:** 28 of 8,682 files change: 176 ticked boxes (50
    in Word, 126 check boxes and 2 option buttons in Excel), 4 Excel
    lists.

- **Word drop-down lists and form fields give their entries and names**
  (O1), as go-fast-rtf and go-fast-odf give theirs: a content control's
  `w:dropDownList` or `w:comboBox` and a legacy `FORMDROPDOWN` field's
  `w:ddList` give a `choices` note after the block they stand in, one
  entry to a line, with the name in `field` (the control's `w:alias`,
  else its `w:tag`; the field's `w:ffData/w:name`); the note of a
  legacy form field's code (`FORMTEXT`, `FORMCHECKBOX`,
  `FORMDROPDOWN`) carries its name in `field`. Entries past 1,024 in one
  list are counted in `limit.exceeded`. Before, they were lost with no
  warning, and go-fast-core's README said otherwise.
  - **In the corpus:** 133 of 8,682 files change: 121 choices notes (50
    named), 1,846 form fields' notes named; one file with 40 tags of
    over 4 KiB says they were cut.

- **Word: moved text counts in `text.tracked_changes`** (O12), the place
  it came from (`w:moveFrom`) as a deletion and the place it went
  (`w:moveTo`) as an insertion, as a `.doc` file records a move. Before,
  a document whose only tracked changes were moves said nothing, and a
  whole paragraph moved away counted as a deletion where text moved
  within one did not. The text is read where it went, as before.
  - **In the corpus:** 21 of 8,682 files change in this warning only:
    12 gain it, 9 count more changes.

- **Custom properties are stored data** (`custom_property`, go-fast-core
  v0.2.0), as every go-fast library gives them: a block for each in the
  stored part, `name: value`, the name as written in `name`, in the
  order of the file, in all four formats and in 2003's XML formats.
  Before, they were in `Metadata.Extra` as `custom.<name in lower
  case>`, which no longer holds them. The bounds on them (256
  properties, names of 4 KiB, values of 64 KiB) are said on the stored
  part. A property with an empty value is now given (its name alone).
  - **In the corpus:** 1,055 of 8,682 files change: 4,935 properties in
    1,045 files (10 held out); in 3 the stored part, empty before, now
    holds them (no `part.no_text` there any more).

- **Word: the building blocks of the glossary document are read** into
  the stored part (Andrew, 2026-12-01: they are content), as
  go-fast-core v0.2.0's stored kind `building_block`, each block with
  its building block's name (`name`) and gallery (`gallery`:
  `placeholder`, `coverPg`, `autoTxt`, `hdrs`, `ftrs` …), read as the
  body is, with the glossary's own styles and numbering. Before, those
  with text were counted in `input.unread_content` ("3 building blocks
  of the glossary document, 2 placeholders of content controls"); both
  kinds are gone. A document whose glossary has text has a stored part
  for them.
  - **In the corpus:** 209 of 8,682 files change (132 .docx, 76 .dotx,
    1 .dotm): 9,417 blocks, 9,048 of them the placeholders of content
    controls, 197 cover pages, 104 `docParts`, 53 headers and footers,
    11 AutoText.
  - **Cost:** the 92 Word templates of the corpus take 43% more
    instructions (870 to 1,246 million), the glossaries being read into
    blocks rather than passed over; the Word batch (1,411 files)
    +0.2%.

- **Word paragraph styles are read by go-fast-core's table**
  (`KindOfStyle`), which go-fast-msbin, go-fast-odf and go-fast-rtf read
  too, in place of this library's own, which it came from. The output is
  the same: Heading 10 and Horizontal Line, which core's table adds for
  LibreOffice, stay nothing in a .docx (Word's outline levels end at 9,
  and its horizontal line is a picture it marks as one). A name
  LibreOffice escapes (`Preformatted_20_Text`) now reads the same. No
  file of the corpus changes.

- **Embedded OLE objects are unwrapped** by go-fast-core's
  `oleobject`, as go-fast-msbin unwraps its: the file an
  `oleObject*.bin` part holds is handed to `Options.Child` (or listed)
  with its own name and media type, where the compound file was handed
  on as `application/vnd.openxmlformats-officedocument.oleObject`, which
  no extractor reads. A packaged file keeps the name it was given
  (`Tryhere.jpg`), a Word, Excel or PowerPoint 97-2003 document is named
  with its extension (`oleObject2.doc`, `application/msword`), and an
  equation (`Equation Native`) is counted in `input.unread_content`
  ("equation") and not handed on. Objects are read to be unwrapped even
  with no `Options.Child`, so one that is damaged is now said
  (`input.stream_damaged`).
  - **In the corpus:** 102 of 8,682 files change: 159 objects get the
    name and media type of what they hold (122 a packaged file, an
    Office Open XML file or a program's own data, 37 a 97-2003
    document); 15 files count their equation objects (192 in all, 136
    in one file) in place of handing them on; one fuzzed file says three
    objects are damaged.

- **SpreadsheetML 2003: merged ranges past 4,096 open at once are
  said** with `limit.exceeded` (O13). Past that bound a range reaching
  below its row is not followed, and a cell with no index under it is
  placed as if the range were not there; before, nothing said so. No
  file of the corpus reaches it.

- **What the XML scanner's bounds cut is said** with `limit.exceeded`
  on the document, as go-fast-core v0.2.0 asks (`Stats.CutMessage`):
  attributes past the 1,024th of one tag, attribute values, element
  names and namespace declarations cut, entities kept as written,
  elements nested too deep, each with its number, counted once for each
  part however often it is read, in WordprocessingML 2003 too. Before,
  only the characters read as U+FFFD were counted, and these cuts were
  silent. No file of the corpus reaches them.

- **Warnings in go-fast-core v0.2.0's words and by its rules.**
  - `input.active_content` is one warning for the document, worded by
    `ActiveContentMessage`, with every kind the file holds: "12 actions
    that start a program, open a file or run a macro, 1 VBA project
    (macros) (read as text into the stored part); none of it is run".
    Before, a VBA project had a warning of its own beside the slides'
    actions, a Word document's DDE fields or a workbook's macro sheets,
    which now say how many sheets ("2 macro sheets (Excel 4.0 macros)
    (read as text into the stored part)"). The kinds are worded as
    go-fast-msbin words them.
  - The text and decode budgets are worded by `TextLimitMessage` and
    `DecodeLimitMessage`: "the limit on text (Limits.MaxTextBytes) was
    reached; the sheet is cut off there", "the limit on decoded bytes
    (Limits.MaxDecodedBytes) was reached; no slide was read". Before,
    "the limit on the amount of text was reached", "the decompressed
    size limit was reached".
  - A shared code is given once on a document: two warnings of one code
    become one, their numbers added with each in brackets ("2 (1
    character reference names no character …, 1 byte sequence is not
    valid UTF-8 …)"), or their messages joined ("the document
    properties … could not be read to their end …; 3 parts could not be
    read to their end …"). Only `limit.exceeded` is given once for each
    bound reached.
  - **In the corpus:** 72 of 8,682 files change, in these warnings
    only: 68 in `input.active_content` (a VBA project's warning merged
    with the others, the new wording), 3 with two `input.stream_damaged`
    warnings made one, 1 in the wording of the text budget.

- **go-fast-core v0.2.0 is required; documents say schema 0.3.** On
  its own the new version changes nothing else in the output of the
  corpus and the benchmark batches (8,682 files, byte for byte but the
  schema version). Its scanner skips an element without decoding what
  is in it, and its reading order sorts without allocating: in
  user-space instructions, Word templates −1.7%, the Word batch −1.4%,
  the Excel batch −3.5%, the PowerPoint batch −0.8%, the three large
  generated files −2.5%.

- **Word: a table written as text** (a grid declared far larger than its
  cells, `ooxml.table_flattened`) builds each row with go-fast-core's
  `blocktext`, as every paragraph is built, in place of the `hidden`
  package v0.2.0 removes. A cell the file declares not shown is a span
  that now takes in the tab that sets it apart, as a hidden run of a
  paragraph takes in the space beside it: taking the span out leaves the
  cells shown, with no tab at an end. No file of the corpus has such a
  table.

- go-fast-core v0.1.34 is required. Its other changes reach this library
  only through an XML part, a Flat OPC document or an Office 2003 XML
  file whose declaration names an encoding, which core's scanner
  decodes: code pages 437 and 850 are now known, and 20 two-byte pairs
  of GB18030 decode to the characters the Encoding Standard gives them.
  On its own the new version changes no file of the corpus (no part
  there is in those encodings).

- **`input.unread_content` is worded by core** (`UnreadContentMessage`),
  as in every go-fast library: each kind is named for one piece or for
  more ("1 picture in speaker notes", "2 pictures in speaker notes"),
  the most numerous first, then by name. Before, a kind had one name
  whatever the number ("2 text box drawn on a chart", "1 binary formulas
  not read back") and the kinds were in the order of their text. The
  kinds of speaker notes are go-fast-msbin's word for word: picture,
  chart, SmartArt diagram, object, audio or video clip "in speaker
  notes", with their plurals. The other kinds: "audio or video clip(s)",
  "programmable tag list(s)", "building block(s) of the glossary
  document", "placeholder(s) of content controls" ("placeholder of a
  content control" for one), "binary formula(s) not read back", "dialog
  sheet(s)", "text box(es) drawn on a chart", "chart data label(s) with
  its/their own text". The numbers are unchanged.
- **`input.active_content` of PowerPoint says "1 action that starts a
  program, opens a file or runs a macro"** for one; before, "1 actions
  that start …".
  - **In the corpus:** 166 of 6,702 files change in the wording of these
    two warnings only, no number and nothing else: 164 in
    `input.unread_content` (126 Word, 35 PowerPoint, 5 Excel; of the
    274 files with it, the rest name single pieces of one kind, which
    read as before) and 2 in `input.active_content`.

- **PowerPoint: an action on a layout or a master counts**, once for it
  however many slides show it, in `input.active_content`: an action
  that starts a program, opens a file or runs a macro on a layout, a
  slide master, the notes master or the handout master, as go-fast-msbin
  counts a `.ppt` file's masters'. Before, only slides and notes pages
  were counted.
  - **In the corpus:** no file changes.

- **The reading order of shapes is go-fast-core's package `order`**,
  moved there from this library's `internal/order` so that go-fast-msbin
  sorts the shapes of a `.ppt` file the same way: slides, notes pages
  and Visio pages. The behaviour is the same; this library's copy is
  gone. In the corpus no file changes, byte for byte.

- **A table is one block however large: go-fast is not a chunker**
  (Andrew, 2026-12-01; go-fast-core README, Series conventions). An
  Excel region of more than about a million cells (2^20) was written as
  several tables, each a run of its rows, the later ones `Continued`;
  it is now one table, with its header rows, name and role once. What
  bounds it are the bounds that were there: `Extractor.MaxCells` (20
  million by default), `Limits.MaxTextBytes` and the rows and columns of
  a sheet, which cut it off with `limit.exceeded`, keeping the rows that
  fit as one block; nothing continues it. Reading a sheet in bands
  (`File.Rows`) is unchanged: a table cut at the end of a band the
  caller chose continues in the next band, marked `Continued`, the only
  pieces of a table there are. Sparse regions given as tables of one
  row (`table.region_split`) are unchanged.
  - **Cost:** the same table cells are held as before, in one block
    instead of several. On the three corpus workbooks this changes, the
    time and peak memory of a whole extraction (one worker, five runs)
    are the same within noise: 0.79 s and 347 MB, 0.52 s and about 200
    MB, 0.94 s and 1,060 MB, before and after.
  - **In the corpus:** 3 of 6,702 files change, each from 3 tables to 1
    and no block `Continued` (two GOV.UK workbooks and Tika's
    `testRecordSizeExceeded.xlsx`); no other file has a region that
    large, and no file now has a `Continued` block.

- go-fast-core v0.1.33 is required, for `Image.Href` and
  `ExternalReferenceMessage`. On its own the new version changes no
  file of the corpus.

- **PowerPoint: a link to another presentation is an action that opens a
  file.** A link or a shape whose action is `ppaction://hlinkpres` opens
  another presentation at one of its slides, in the program that opens
  it, which may run what it holds: it is counted in
  `input.active_content` with the actions that open a file, in the same
  message, as go-fast-msbin counts it in a `.ppt` file. On text its
  address is still given as a link's; a picture that carries it is not
  a link (no `Image.Href`). Before, it was a plain link.
  - **In the corpus:** 1 of 6,702 files changes, only in this count:
    python-pptx's `act-props.pptm` from 3 actions to 4.

- **PowerPoint: an action that starts a program, opens a file or runs a
  macro counts once for each link**, not for each run of text that
  carries it, as go-fast-msbin counts the links of a `.ppt` file and as
  core counts places: runs one after another in a text body, across
  paragraphs too, with the same action and relationship are one link,
  however many runs it is written in; a run without it, or with
  another, ends it. A shape's actions, on a click and on the mouse
  passing over it, are one (before, two).
  - **In the corpus:** 1 of 6,702 files changes, only in this count:
    POI's `PPTWithAttachments.pptm` from 13 to 2, its two links to files
    being written in 7 and 6 runs.

- **PowerPoint: a slide-number field of the notes master shows each
  slide's number.** The notes master's header, footer and own text are
  given after each slide's notes; a slide-number field in them now shows
  that slide's number, as the slide's own notes page shows it and as
  go-fast-msbin fills it in a `.ppt` file. Before, it showed the text
  the file saved with it (`‹#›`) on every slide. The notes master is
  still read once; the number is put in for each slide, and spans after
  it move with it. The handout master's field keeps the saved text.
  - **In the corpus:** no file changes: no notes master of the corpus
    has a slide-number field outside its number placeholder, which is
    not read (PowerPoint fills it in when it prints).

- **PowerPoint: pictures, objects, charts, SmartArt diagrams and clips on
  the notes master are counted** in `input.unread_content`, with the
  kinds of a notes page's ("picture in speaker notes", "object in
  speaker notes", …), once for the notes master however many notes
  pages it is behind. The notes master is read with the first notes
  page, so a presentation without notes does not count it. Before,
  they were counted nowhere.
  - **In the corpus:** 4 of 6,702 files change, only in this warning:
    3 gain "picture in speaker notes" (two LibreOffice tests with 2
    logos on the notes master, a python-pptx file with 1), and one goes
    from "1 object in speaker notes" to that and 1 picture.

- **A relationship outside the file with no target is not counted** in
  `input.external_reference`, in any format: one whose `Target` is
  empty or missing refers to nothing. Before, it counted as a place
  like any other.
  - **In the corpus:** 2 of 6,702 files change, only in this count, from
    1 to none: POI's `64450.xlsx` and a fuzzed copy of it, whose pivot
    cache definition has an `externalLinkPath` relationship with no
    `Id` and no `Target`; their caches' source is a sheet of the
    workbook. (They had gained the count with the pivot caches, above,
    which is not released.)

- **A picture that is a link says where it links to** (`Image.Href`,
  new in go-fast-core v0.1.33), whether or not `Options.Spans` is set:
  it is a field of the image, not a span, as go-fast-rtf gives it. The
  rule is decided in one place (`internal/media.Links`), for the series
  to settle. `Markdown()` writes the link around the picture. Before,
  the link was lost.
  - **Word:** a picture with a link of its own (`a:hlinkClick` of
    `wp:docPr` or of the picture's or shape's `cNvPr`, a VML shape's
    `href`), else the `w:hyperlink` (`#name` for a bookmark) or the
    `HYPERLINK` field whose result it is in.
  - **PowerPoint, Excel:** a picture with a click link (`a:hlinkClick`
    of its `cNvPr`), on a layout or master too, given on every slide
    that shows it. An action that starts a program, opens a file or
    runs a macro is not a link and stays in `input.active_content`.
    Excel writes a place in the workbook as `#Sheet2!A1`, which is
    given as written.
  - **Visio:** a picture shape with a link: the shape's (its default
    link, else its first, the place in the target after `#`).
  - **Cost:** the address counts against `Limits.MaxTextBytes` as a
    link's does, each time it is written (on every slide a master's
    picture is repeated on).
  - **In the corpus:** 73 pictures in 23 of 6,702 files gain a link (44
    in 13 Word files, 17 in 4 PowerPoint files, 12 in 6 Excel files,
    among them a LibreOffice test of a picture's link in each format);
    nothing else changes.

- **`input.external_reference` is worded by core**
  (`ExternalReferenceMessage`), as in every go-fast library: "3
  references to files or addresses outside the document; nothing was
  fetched" ("1 reference to a file or address …" for one). Before, each
  format had its own words: Word "3, not counting hyperlinks; …",
  PowerPoint "3 links to pictures, media or files outside the
  presentation; …", Excel "3 links to other workbooks or files; …",
  Visio "3 links to pictures, data or files outside the drawing; …".
  Those named what a reference may be, not what the file's are, so the
  message names no kinds. The number is unchanged.
  - **In the corpus:** the 263 of 6,702 files that have the warning
    (143 Word, 90 Excel, 30 PowerPoint) change in its wording only; no
    number changes and no other file changes.

- **Excel: a pivot cache whose source is outside the file counts in
  `input.external_reference`**, once per cache, as a reference of the
  workbook as a whole by core's rule. Before, nothing was counted.
  - **Counted:** a source in another workbook, named by a relationship
    of the cache's definition (`worksheetSource`, or the `rangeSet`s of
    a consolidation, once however many); a source drawn from a
    connection (`connectionId`) to a database, an OLAP cube, a web page
    or a file, judged by the workbook's connections (`connections.xml`),
    one it does not list counting; and, as in every part read, a
    relationship outside the file that a definition has and nothing in
    it names.
  - **Not counted:** a connection to the workbook's own data model, to a
    range of it, or to a query it holds (Power Query, `$Workbook$`). The
    connections of a binary workbook are records that are not read: its
    caches drawn from one count only where it lists no connections. Nor
    does a relationship with no target (see below).
  - **In the corpus:** 25 of 6,744 files change, only in this count: 19
    gain it from connections (OLAP and relational test files of the Open
    XML SDK, 1 to 6 caches each), 6 from another workbook (among them
    both copies of `column-style-autofilter.xlsx`, 5 caches each; two
    ClosedXML files with a cache from a connection too, 2 each; one,
    with a link to a workbook already counted, goes from 1 to 2).

- **PowerPoint: an action that opens a file is active content.** A
  link or a shape whose action is `ppaction://hlinkfile` opens the file
  in the program that opens its kind, which may run what it holds: it
  is counted in `input.active_content` with the actions that start a
  program or run a macro, as core lists "an action that starts a
  program or opens a file" there. Severity info, as before; the message
  names it: "3 actions that start a program, open a file or run a
  macro; none was run". On text the file's address is still given as a
  link's. Before, it was read as a plain hyperlink and raised nothing.
  Each link that carries one counts once (see below).
  - **In the corpus:** 5 of 6,744 files change, only in this warning:
    3 gain the action that opens a file (one goes from none to 2, its
    two linked texts, written in 13 runs, counting once each; one from
    none to 1; one from 2 to 3), and 2 change only in the wording of
    the message.

- **PowerPoint: speaker notes are the text of every shape of the notes
  page**, as go-fast-msbin reads the notes of a `.ppt` file, by one
  definition: speaker notes are text with its formatting. Before, only
  the body placeholder was read, and the text of other placeholders
  and of text boxes was dropped without a word.
  - **Read:** the text of every shape, placeholders and text boxes, in
    groups too, as `note` blocks of type `speaker`, in the order the
    shapes of a slide are read in (a placeholder with no place of its
    own takes the notes master's); its formatting, and its links, whose
    addresses are read from the notes page's relationships only when a
    run has a link and spans are asked for; tables, as `table` blocks
    with the name of their frame, as on a slide. A slide-number field
    shows the slide's number. The page's own header and footer follow
    the notes, as the notes master's do; before, they were among the
    notes, in the order of the file.
  - **Not read:** the frame of the picture of the slide, and the date
    and page-number placeholders, which PowerPoint fills in when it
    prints (as before). Pictures, charts, SmartArt diagrams, objects
    and sound or video clips on a notes page are now counted in
    `input.unread_content` ("picture in speaker notes", "chart in
    speaker notes", "SmartArt diagram in speaker notes", "object in
    speaker notes", "audio or video clip in speaker notes"); before,
    nothing said they were there. Nothing on a notes page is counted
    in `input.external_reference`, as before.
  - **Cost:** the generated presentation of 1,500 slides with notes
    reads with 211,745 to 211,758 allocations over runs (211,740 to
    211,751 before), in the same time (38 to 42 ms on one worker, as
    before).
  - **In the corpus:** 6 of 6,744 files change, all PowerPoint. 24
    notes pages of 5 files gain notes: 23 a text box holding the
    slide's number (presentations converted from `.ppt`), one a table
    and a WordArt text, with an object counted as not read. In one
    file the notes page's own header and footer move after its note.

- go-fast-core v0.1.32 is required. A Word field's type is read by its
  package `fieldcode`, which go-fast-msbin and go-fast-rtf use too, in
  place of this library's own splitter: the same field gives the same
  warnings in `.docx`, `.doc` and `.rtf`.
  - **What differs:** the type ends at a backslash or a quote as well
    as at white space, so `INCLUDETEXT"a.docx"` and
    `INCLUDEPICTURE\d "logo.png"` are counted, where before their first
    word ran on and matched nothing; a word only partly quoted
    (`IN"CLUDE"`) is no longer read as one. A first word longer than 64
    bytes is not a type (before 16; no type counted is longer than 14,
    so nothing changes there).
  - **In the corpus:** no file changes.

- **`input.external_reference` counts places, not relationships**, by
  the rule every go-fast library now follows: the number is how many
  places in the file refer outside it, each picture, object, field or
  action that does, and each reference of the file itself (an attached
  template, a mail merge's data source, a link to another workbook)
  once. The same address used in two places counts twice, as
  go-fast-msbin counts a `.doc` whose linked picture is shown twice.
  - **How:** each element of a part that names a relationship outside
    the package, hyperlinks apart, is one place: a picture (`a:blip`,
    `v:imagedata`), an OLE object, a sound or video clip on a slide
    (its two references, `a:videoFile` and `p14:media`, one), a Visio
    shape's foreign data. The two forms of alternate content are one
    place. A relationship that nothing read names counts once. A Word
    field whose result is a linked picture or object stays one place
    with it.
  - **In the corpus:** 1 of 6,742 files changes, from 1 to 2: a slide
    that shows one linked picture twice. Nothing else in the output
    changes.

- **`input.external_reference` counts in every part that is read**, as
  go-fast-msbin counts a linked picture wherever it is. Before, Word
  counted only the body and the settings, PowerPoint the presentation
  and the slides, Excel the workbook, Visio the pages that are parts.
  - **Now also:** Word's headers, footers, footnotes, endnotes and
    comments; PowerPoint's layouts, masters, notes master and handout
    master once each, however many slides show them; each Excel sheet read and its drawings (pictures linked to a
    file, an object linked to one); Visio's background pages and the
    masters of a drawing, once each; and in all four the charts and
    SmartArt diagrams read, among them a chart linked to a workbook
    outside the file (`c:externalData`).
  - **Not counted: speaker notes**, which are text with its formatting
    (current PowerPoint lets a user put nothing else in them), in
    `.pptx` as in `.ppt`. A notes page's relationships are not read;
    the generated presentation of 1,500 slides, each with notes, reads
    in the same time and allocations as before this change.
  - **In the corpus:** 43 of 6,742 files change, only in this count
    (18 Word, 15 PowerPoint, 10 Excel; no Visio file of the corpus has
    such a reference); 41 gain the warning. 31 have charts linked to a
    workbook outside, 8 pictures linked from Excel drawings, 2 a Word
    header whose linked picture was not counted, 2 Excel sheets with
    references of their own.

- **`input.external_reference` counts each element that names a
  reference outside the file**, where it is read, in the places that
  were still counted once per relationship: an object on a sheet
  (`oleObject`, its two forms of alternate content one place), the
  sheet's background picture, a picture that fills a PowerPoint shape,
  group, table cell or background, a Word subdocument (`w:subDoc`), a
  VML fill (`v:fill`, in a shape or the page's background), the
  workbook of a chart (`c:externalData`) and a picture that fills a
  part of a chart or a node of a SmartArt diagram. The same address
  used twice counts twice. A relationship nothing read names still
  counts once. An action that opens a file (`ppaction://hlinkfile`)
  is not counted here (it is active content: see below). What
  is not read is not counted, and the README says so: Excel's legacy
  VML drawings, Word's glossary, the frames of `webSettings`, the
  charts of PowerPoint layouts.
  - **In the corpus:** no file changes; none uses one such address in
    two places.

- **Word: the picture of a shape comes before its text.** A shape that
  shows a picture and holds text (a VML shape with `v:imagedata` and a
  `v:textbox`, a DrawingML shape filled with a picture with a text box)
  gives the picture first, then the text, as go-fast-odf gives a
  frame's; before, the text came first. The picture stands where its
  shape begins, so in a group of shapes it keeps its place among them,
  where before it came after the text of the whole group. Excel's
  shapes and Visio's already gave the picture first; PowerPoint gives
  no picture for a shape's fill.
  - **In the corpus:** 4 of 6,744 files change order, all Word: 2
    text boxes filled with a picture, 2 drawings whose picture is
    beside text boxes in a group or canvas. Nothing else changes.

### Added

- **Word: signature lines.** The suggested signer's name, title and
  e-mail and the instructions to the signer of a signature line
  (`o:signatureline`) are `note` blocks of type `attribute`, one per
  value, `Attrs["attribute"]` naming the attribute
  (`o:suggestedsigner`, `o:suggestedsigner2`, `o:suggestedsigneremail`,
  `o:signinginstructions`), after the line's picture, with no display
  reason, also with `ImagesNone`: as go-fast-odf gives LibreOffice's
  `loext:signatureline`. The other attributes are flags, identifiers,
  the provider's address and its additional XML, and are not given.
  Excel keeps its signature lines in legacy VML drawings, which are not
  read; PowerPoint has none.
  - **In the corpus:** 2 of 6,744 files gain notes (3 and 4), and
    nothing else changes.

- **PowerPoint: a table has the name of its frame** in
  `Attrs["name"]` (`p:nvGraphicFramePr/p:cNvPr/@name`, "Table 3"), as
  a chart on a slide has, and as go-fast-odf names a table in a frame.
  Held to the length of a name, it is not charged to the text budget,
  as the name of a sheet's table is not. Word and Excel have no table
  in a drawing (`a:tbl`). In the corpus 522 tables of 151 presentations
  gain a name.

- **Word: fields that refer outside the document or run something are
  counted**, as go-fast-rtf and go-fast-msbin count them in `.rtf` and
  `.doc` files, so that one document raises the same warnings in the
  three formats.
  - **`input.external_reference`:** the fields that bring in a file,
    `INCLUDEPICTURE`, `INCLUDETEXT`, `INCLUDE`, `LINK` and `IMPORT`.
    Before, only relationships to files outside were counted. A linked
    picture that is the result of an `INCLUDEPICTURE` field, and a
    `LINK` field whose object is itself a linked object, are counted
    once. The message is as before.
  - **`input.active_content`:** a `DDE` or `DDEAUTO` field, severity
    info, in go-fast-msbin's words: "1 DDE field, which asks another
    program for data; none was run". A VBA project keeps its own
    warning of that code.
  - **Where:** by the first word of a field's code, whatever its case,
    in fields written in pieces (`w:fldChar`, `w:instrText`) or in one
    (`w:fldSimple`), in the body, headers, footers, footnotes, endnotes
    and comments, a field in another's code too. Nothing is fetched or
    run.
  - **In the corpus:** 3 of 6,744 files change, only in
    `input.external_reference`: two gain it (2 and 4 fields), and one
    goes from 2 to 3. That one has two linked pictures and two
    `INCLUDEPICTURE` fields: one field has a linked picture as its
    result and is counted once with it; the other has no result and is
    counted on its own. No file of the corpus has a `DDE` field.

- **Content that is not read is counted in `input.unread_content`**, in
  four more kinds. Nothing else in the output changes.
  - **Charts, in all three formats:** text boxes drawn on a chart
    (`c:userShapes`), "text box drawn on a chart", and data labels with
    text of their own (`c:dLbl` with `c:tx/c:rich`), "chart data label
    with its own text"; each only if its text is more than spaces.
  - **Word:** the building blocks of the glossary document that hold
    text. The placeholders of content controls (gallery `placeholder`:
    the text a control shows while it is empty, which the body has while
    the control shows it) are "placeholder of a content control"; the
    others (AutoText, cover pages, headers and footers) are "building
    block of the glossary document". A Word document now has this
    warning, as the other formats had.
  - **PowerPoint:** the lists of programmable tags that add-ins and
    macros store (`p:tagLst`, a part each), "programmable tag list",
    every one the file holds, once, whichever slides are read.
  - **To count them, two parts are now opened:** the glossary document
    and the shapes drawn on a chart. One of either that is damaged is
    named in `input.stream_damaged`; three fuzzed or damaged Word files
    of the corpus now say so of their glossary.
  - **In the corpus:** 247 of 6,742 files gain the warning. By kind:
    glossary building blocks in 187 files (8,710 blocks: 8,577
    placeholders of content controls in 184 files, 133 others in 18),
    tag lists in 30 (132), data labels in 24 (107), text boxes on charts
    in 10 (29).

## [0.7.6] - 2026-11-30

### Fixed

- **PowerPoint and Visio: a comment attached to a shape follows that
  shape** (go-fast-core's rule 9).
  - **PowerPoint:** a threaded comment anchored to a shape or group
    (`ac:deMkLst`) follows its blocks. One anchored to a range of a
    shape's text (`ac:txMkLst`) follows the block holding the range's
    first character.
  - **Text positions are counted as PowerPoint counts them:** in UTF-16
    units, with each line break and paragraph end one character.
    - An equation counts built up: its characters, plus a start, a
      separator between arguments and an end for each structure.
    - This is checked against a PowerPoint 365 deck (docx4j's
      `loadAndSave.pptx`). The length and hash PowerPoint stored for a
      commented shape's text, which holds an equation, come out exactly.
  - **Visio:** a comment on a shape (`ShapeID`) follows the shape's
    blocks; for a group, also those of the shapes it holds.
  - **Unchanged:** an older PowerPoint comment, placed at a point of the
    slide, a comment on the page or anchored to nothing, and one whose
    shape gives no block still come after the content.
  - **Order only:** one corpus file changes, `modern-comments.pptx`,
    whose thread on the title now follows it.

- **Excel: a comment or a drop-down list on a cell of a table follows
  that table directly.**
  - **Before:** a note was placed at its own cell, so a block whose first
    cell came earlier came between the table and the note. That was
    usually a table beside it starting on a row above the note.
  - **Now** the table's notes follow it in the order of their cells, as
    go-fast-core's rules 8 and 9 ask. In a table split by rows, a note
    follows the piece holding its row.
  - A note outside every table stays at its cell, and `loc.range` is
    unchanged.
  - **Order only:** no block's content changes. On the corpus, 18 of
    7,700 files change, 25 of 1,980 Common Crawl files and 3 of 42
    Office 2003 XML files.

## [0.7.5] - 2026-11-30

### Changed

- go-fast-core v0.1.31 is required.
  - An Office 2003 custom property is named by its element, and the
    scanner now gives a start tag the whole name. A name of up to 4,096
    bytes is kept whole, as the README says; before, one over 1,024
    bytes was cut there with no warning. A longer one is cut at 4,096
    bytes, with the `limit.exceeded` warning.
  - Spans are moved, joined and trimmed by core's functions, and a
    reason that holds for a whole block is set by core's
    `Block.SetDisplayWhole`, which takes it off the block's spans and
    table regions, wherever ooxml declares one: pictures, thematic
    breaks, charts, diagrams, slide tables, headers and footers, text
    boxes in cells, validation notes, Visio text. No span outside Word
    carries such a reason today. These two changes leave every file of
    the test corpora as 0.7.4 read it, with spans or without.
  - Spans follow core's rule for white space. A style or a link covers
    no white space at its ends, as `unicode.IsSpace` reads it, the
    no-break space and the other Unicode spaces included. A span with
    display reasons (hidden, no ink) covers the white space the file
    writes inside it, and the white space that would be left at the
    end of its block once it is gone, so that taking the hidden text
    out leaves the text the file shows. No text changes. With spans,
    201 of the 7,700 files of `testdata/corpus` and 616 of the 1,980 of
    the Common Crawl batch change, all where a style or link span ended
    in white space: Word's spans (in documents of their own, and
    embedded in one presentation), and in the slides of 4 presentations
    a no-break space. No display span changes in either.
- The text of DrawingML paragraphs (slides, notes, comments, slide
  tables, text boxes in sheets) is built by core's `blocktext`, as in
  the other go-fast libraries, by its rules:
  - Spaces just before a line break (`a:br`) are dropped.
  - A span covers no white space at its ends, and a span over white
    space only is dropped.
  - Two spans that say the same (style, link, display reasons) with
    only white space between them, line breaks included, are one.

  In `testdata/corpus`, 25 of 7,700 files change in their text, all by
  the first rule, and 57 with spans; in the Common Crawl batch, 20 of
  1,980 files change in their text, again all by the first rule, and
  46 with spans.
- The text of Word paragraphs (the body, tables, headers and footers,
  notes, comments, text boxes, tracked deletions) is built by core's
  `blocktext`, as in the other go-fast libraries, by its rules:
  - Spaces just before a line break (`w:br`) are dropped, unless the
    break is hidden and they are not: then they are kept, and the line
    feed is hidden with the break, as 0.7.4 read it.
  - A style or link span covers no white space at its ends, and a span
    over white space only is dropped; a hidden or no-ink span covers
    the white space the file writes inside it, and the white space
    that would be left at the end of its paragraph once it is gone.
  - Two spans that say the same with only white space between them,
    line breaks included, are one.

  In `testdata/corpus`, 37 of 7,700 files change in their text and 84
  with spans; in the Common Crawl batch, 140 of 1,980 and 307; of the
  42 Office 2003 XML files, 1 with spans only. Every text change is the
  first rule, in 796 paragraphs. One is a footer whose lines are joined
  into one: "Convocatoria  Proyectos" becomes "Convocatoria Proyectos".
- The text of Visio shapes is built by core's `blocktext`, as in the
  other go-fast libraries, by its rules: a span covers no white space at
  its ends, a span over white space only is dropped, two spans that say
  the same with only white space between them are one, and a display
  reason that covers all of a paragraph is the paragraph's, not a span's.
  No Visio file of the test corpora changes in its text. With spans, a
  style span no longer ends in white space in 2 Visio files of
  `testdata/corpus`, 1 of the 26 dev files and 1 of the 12 held-out
  files.
- A footnote or endnote whose reference mark stands in hidden text is no
  longer declared hidden. The run hides the reference, not the note: the
  note's text is in a part of its own, with formatting of its own. This
  is how go-fast-msbin reads it. A text box or picture in a hidden run is
  still hidden with it, since the run holds it. No file of the test
  corpora changes.
- A Word table written as lines (a header or footer laid out as a table,
  a table in a footnote, endnote or comment, a table in a table's cell)
  is written by core's `blocktext.Lines.AddTable`, as in the other
  go-fast libraries: rows on lines, cells separated by tabs.
  - A tab or carriage return inside a cell is now a space, so that each
    tab separates two cells: "Página:\t1" in a header cell is now
    "Página: 1". A table in a cell of a table that is itself written as
    lines therefore loses its tabs to spaces.
  - A table among a note's paragraphs is no longer trimmed on its own:
    an empty first cell keeps its tab, so the columns stay in place, and
    a row of empty cells stays as a line of tabs.
  - A hidden cell is still marked as before, on its text.

  In `testdata/corpus`, 12 of 7,700 files change: 2 footers and 8
  tables in cells by the first rule, 2 footnotes by the second. In the
  Common Crawl batch, 17 of 1,980: 15 headers and 2 tables in cells, by
  the first rule. No other set changes, with spans or without.

### Fixed

- A footnote or endnote that a Word header or footer refers to is a
  footnote block with its marker after the header or footer, as in the
  body. Before, it was another header or footer block holding the note's
  text, without its marker. The body's notes are numbered first, in its
  order, as before. No file of the test corpora has one.
- A Word table row the file hides with its own switch (`w:hidden` in the
  row's `w:trPr`, ECMA-376 17.4.20) is declared hidden, whatever its
  cells hold: a `table.display` region over the row, and the reason
  `hidden` on the table. Each hidden row is a region of its own, as each
  hidden cell is, and a table whose every row is hidden is hidden whole.
  A row of a table written as text (a grid far larger than its cells) is
  a hidden paragraph. Before, the switch was not read and the row came
  out shown. Only the row's own `w:trPr` counts: a table style's is
  ignored, as Word ignores it, and so is `w:trPrChange`, the row's
  former properties. A row hidden only by its cells' text is as before:
  its cells are hidden, and the row still stands. In a footnote,
  endnote, comment, header or footer, the hidden row covers its line
  break, so taking it out leaves no empty line. In `testdata/corpus` 1
  of 7,700 files changes, and in the Common Crawl batch 1 of 1,980; no
  other set changes, with spans or without.
- The README said that in every table, cells with the same reasons side
  by side or one under another make one region. That holds for Excel's
  cells, hidden rows and hidden columns, and for Visio's invisible rows;
  in Word and PowerPoint each cell with a reason is a region of its own,
  and so is each hidden Word row. The README now says which is which.
  Nothing in the output changes.
- Text a tracked change removed is a note that keeps what its runs say:
  their formatting and links, with spans, and what the file hides of it.
  A removal hidden whole is a note hidden whole, and one hidden in part
  has a span over that part. Before, the note was plain text, hidden or
  not. With spans, removed text gains formatting or link spans in 17
  files of `testdata/corpus` and 1 of the Common Crawl batch; no removed
  text of the corpora is hidden.
- A footnote, endnote or comment was its blocks joined as lines, other
  notes included. Text a tracked change removed in it and a field's code
  were lines of its text, as if they were what the note says, and a
  picture in it was dropped. They are now blocks of their own after it,
  as in a header. In `testdata/corpus` this changes 27 files (32 field
  codes, 5 removals and 16 pictures now blocks of their own) and in the
  Common Crawl batch 3 (3 field codes). In 2 files whose comments hold
  only pictures, the body part is now `part.image_only`, no longer
  `part.no_text`.
- In a Word drawing, an element the file hides hides what it holds, and
  only that: a VML group or shape whose style says `visibility:hidden`,
  and a shape, group or picture of a drawing group whose `cNvPr` says
  `hidden`. Before, a hidden VML group and a hidden shape in a drawing
  group were not seen, and a hidden VML shape hid every shape of its
  drawing. No file of the test corpora changes.
- A note, comment, header or footer of several paragraphs, and a
  PowerPoint title of several, is one block with a line per paragraph.
  A paragraph hidden whole, or drawn with no ink, was marked without the
  line break that sets it apart, so taking the hidden text out left an
  empty line: a comment "One." / hidden "Two." / "Three." gave
  "One.\n\nThree.". The line break now goes with it, as core's
  `blocktext.Lines` joins lines, and so does a list label written in
  front of such a paragraph. No file of the test corpora changes.
- Ruby (`w:ruby`, a pronunciation guide set above text, as in
  Japanese): the guide is written after its base text, in full-width
  parentheses, but its spans were left where the guide had been read,
  over the base text. A bold or hidden guide made the base text bold or
  hidden. The guide's spans now go with it. A ruby in a tracked
  deletion is read as the deletion's other runs are: its text, in
  `w:delText`, went missing from the deletion's note, and a span of it
  could be left over the text after the deletion.

## [0.7.4] - 2026-11-28

### Changed

- go-fast-core v0.1.18 is required.
  - Its XML scanner hands on names as valid UTF-8 too, those of
    elements, attributes and processing instructions, with each byte
    that is not part of a character read as U+FFFD. These bytes are
    counted in the `text.unmapped_glyphs` warning of bytes that are not
    valid UTF-8, an element's name once, at its start tag, wherever the
    markup is read, also markup whose text does not reach the output.
    Where such a name reaches the output, as an Office 2003 custom
    property's, it reads as before, each such byte U+FFFD. No file of
    the test corpora has such a byte in a name: their output is
    unchanged.

## [0.7.3] - 2026-11-28

### Added

- A byte of XML in UTF-8 that is not part of a character, read as
  U+FFFD, is counted: the document carries a `text.unmapped_glyphs`
  warning, "N byte sequences are not valid UTF-8 and are read as
  U+FFFD", beside the one for character references. The bytes counted
  are those of the text and attribute values read. Before, nothing said
  so. No file of the test corpora has such a byte where it is counted.

### Changed

- go-fast-core v0.1.17 is required.
  - What protects an encrypted file is read by its `envelope` package. A
    file under rights management that shows it only by a licence stream
    named `EUL-...` beside its transform, as the .NET packaging classes
    write it, is now refused as one under rights management; before, it
    was refused as encrypted in a way not stated, or tried as one
    protected with a password.
  - Its XML scanner hands on text and attribute values as valid UTF-8,
    with each byte that is not part of a character read as U+FFFD, and
    this library's own checks on them are gone. In formula text, a run of
    such bytes is now one U+FFFD for each byte, where it was one for the
    run; in a list label longer than 64 bytes, such bytes are U+FFFD,
    where they were dropped. No file of the test corpora has such bytes
    where this shows: their output is unchanged.

## [0.7.2] - 2026-11-27

### Changed

- go-fast-core v0.1.15 is required. VBA projects are read with its
  `vba.ReadBytes`, which now says when the compound file was damaged
  even if the project then cannot be read; the output is unchanged.

## [0.7.1] - 2026-11-27

### Added

- A character reference to no character XML allows (`&#0;`, a surrogate,
  a number past U+10FFFF), read as U+FFFD, is counted: the document
  carries a `text.unmapped_glyphs` warning, "N character references name
  no character (&#0;, a surrogate or a number past U+10FFFF) and are read
  as U+FFFD". Before, nothing said so.

### Changed

- go-fast-core v0.1.14 is required. Its XML scanner takes fewer
  instructions in the reading this library uses.

## [0.7.0] - 2026-11-27

### Changed

- go-fast-core v0.1.13 is required. The readers this library shared with
  others now live in go-fast-core once (its README, "Shared readers"),
  and this library uses them: `clean`, `symbol`, `label` and `hidden`.
- Names and labels that reach the output (authors, names of sheets,
  shapes, tables and files, defined names, document variables, custom
  property names, a cell's stored value) are kept to 4 KiB (was 1,024
  bytes), the bound all the go-fast libraries share; the `limit.exceeded`
  messages say so. A cut never splits a character, so it no longer leaves
  U+FFFD at the end of a name.
- The XML scanner is go-fast-core's `xmlscan`, which decodes through
  go-fast-core's `charset`. XML may declare any encoding of the WHATWG
  Encoding Standard (was: UTF-8, UTF-16, ISO 8859-1 and 8859-15, the
  Windows code pages, Shift JIS, GBK, EUC-KR, Big5 and Mac Roman), and
  decodes as that standard does: ISO 8859-1 is Windows-1252, a byte a
  Windows code page leaves undefined is the C1 control of the same value,
  Mac Roman is Apple's table, and a broken double-byte pair keeps its
  second byte if that is ASCII. A document type declaration that declares
  nothing (no internal subset) is passed over; any other is refused as
  before.
- The package container is go-fast-core's `opc`; what is Office's own
  (which part is the document, Flat OPC, a Visio package without content
  types) stays here, on top of it. A part stored as interleaved pieces
  (`part/[0].piece` to `part/[n].last.piece`, ECMA-376 Part 2) is read as
  one part.
- Compound files (the container of an encrypted package, and of a VBA
  project) are read by go-fast-core's `cfb`, and VBA projects by its
  `vba`. A compound file damaged in a way that can be read past (a wrong
  byte-order mark, a directory chain that breaks, a damaged short-stream
  container) is read, with an `input.repaired` warning: on the document
  for an encrypted file, on the stored part for a VBA project. A compound
  file may have 262,144 entries (was 65,536). The source of a VBA project
  is decoded as the WHATWG Encoding Standard decodes its code page: a byte
  a Windows code page leaves undefined is the C1 control of the same value
  (was U+FFFD), Mac Roman is Apple's table, and more code pages are known.

## [0.6.0] - 2026-11-26

### Added

- Visio drawings: `.vsdx`, `.vsdm`, templates (`.vstx`, `.vstm`) and
  stencils (`.vssx`, `.vssm`), all reported as format `vsdx` with the
  media type of their kind. One part of kind `page` per foreground page,
  with the page's size; each shape's text as paragraphs or list items,
  with its box on the page, in reading order; text, field values and
  formats a shape takes from its master; pictures, links (with
  `Options.Spans`), comments and embedded objects; the text of background
  pages as headers and footers on the pages in front of them, and
  background pages behind no page as parts of their own; macros in the
  stored part. `hidden` for text a shape hides and for shapes on layers
  all switched off, `no_ink` for fully transparent text. A Visio package
  with no table of content types is read by its relationships, with
  `input.repaired`. The command reads the six extensions from a directory.
- Visio shape data: each shape's Shape Data items, its master's first, as
  a table after its text (`stored` `shape_data`, `name` the shape's
  name), label and value as saved; a row with no label is named by the
  row, an item with no value is kept empty, and an invisible item is a
  hidden row. Data recordsets, the copy a drawing keeps of the outside
  data it links to, as tables in the stored part (`stored`
  `linked_data`). A stencil's masters are parts after its pages, each
  with its prompt first; a master the stencil hides is a hidden part.
  `Extractor.MaxCells` bounds the cells of both kinds of table.

### Changed

- go-fast-core v0.1.10 is required, for the stored kinds `shape_data` and
  `linked_data`.
- A package that holds no document of a kind this library reads is
  refused with "no Word, Excel, PowerPoint or Visio document" (it said "no
  Word, Excel or PowerPoint document").

## [0.5.3] - 2026-11-25

### Changed

- go-fast-core v0.1.9 is required: its number-format engine writes a whole
  number through a plain format (`#,##0`, `0.00`) faster. No cell changes.

## [0.5.2] - 2026-11-25

### Changed

- The reader of a sheet remembers what the number formats made of the
  sheet's recent numbers (go-fast-core's `numfmt.Cache`, 256 of them), and
  copies it when a number comes back. go-fast-core v0.1.8 is required. No
  cell changes.

## [0.5.1] - 2026-11-24

### Changed

- The number-format engine and its table of what LibreOffice displays are
  go-fast-core's (package `numfmt`); go-fast-core v0.1.7 is required. The
  engine is the same: no cell changes.

## [0.5.0] - 2026-11-24

### Added

- **Flat OPC**: a Word, Excel or PowerPoint package saved as one XML file
  (root `pkg:package`; Word's "Word XML Document", PowerPoint's
  "PowerPoint XML Presentation") is read as the package it stands for and
  gives the same document, with `metadata.extra["packaging"]`
  `flat_opc`; `Source.Format` is `docx`, `xlsx` or `pptx`. Checked on
  every file of the corpus and the soak set written as Flat OPC (6,502
  files, the same document each).
- **SpreadsheetML 2003** (Excel 2002 and 2003's "XML Spreadsheet", root
  `Workbook`): `Source.Format` `spreadsheetml`, MIME
  `application/vnd.ms-spreadsheetml`. Read into the same sheets as `.xlsx`
  (number formats, including Excel's named ones; dates; cell types;
  merged cells; hidden rows, columns and sheets; comments; links;
  drop-down lists; defined names; R1C1 formulas given in A1 with
  `Options.Cells`; document properties), and `File.Sheets` and
  `File.Rows` work on it. Every corpus workbook written as SpreadsheetML
  2003 shows the cells its `.xlsx` shows (1,776 workbooks).
- **WordprocessingML 2003** (Word 2003's "XML Document", root
  `w:wordDocument`): `Source.Format` `wordml`, MIME
  `application/vnd.ms-wordml`. Translated into the parts of the `.docx` it
  corresponds to and read by the Word reader: headings, lists with their
  labels, tables, footnotes, endnotes, comments, tracked changes, headers
  and footers, links, fields, hidden text, pictures, document properties.
- **More encodings** are read in every format: ISO 8859-15, the Windows
  code pages 1250 to 1258 and 874, Shift JIS, GBK, EUC-KR and Big5. Before,
  a part declaring one was refused (`ErrEncoding`).
- `Extractor.Formats` lists `spreadsheetml` and `wordml`.
- The command reads the `.xml` files of a directory that are Office files
  saved as XML, told by their root element, and passes over the others.

### Changed

- **XML that is not one of the formats read is refused with
  `ErrUnsupported`**, naming its root, where any input that was not a zip
  archive was `ErrMalformed`. Input that is neither a zip archive nor XML
  is `ErrMalformed` as before.

## [0.4.0] - 2026-11-24

### Changed

- **Parts are inflated by go-fast-core's decompressor** (`inflate`,
  go-fast-pdf's, moved to core), which takes about half the time of
  `compress/flate` and gives the same bytes; `archive/zip` still checks
  each part's CRC-32. Requires go-fast-core v0.1.5. On the batch
  benchmark's 1,980 files, CPU time falls by 12 to 17% for each format,
  with one worker and with 24; with one worker the mixed batch takes
  3.46 s rather than 4.03. Each part being read holds its compressed
  bytes (up to 32 MiB; a larger part is still inflated by
  `compress/flate`), so peak memory rises with the parts read at once: by
  6% on the mixed batch with one worker and 12% with 24, and from 204 to
  250 MB for `large.xlsx` with all workers. Decompressing a large part
  ahead of its reading gains less than it did: a document whose largest
  body or sheet is 1 MiB or more is read 1.04 to 1.18 times as fast with
  more than one worker (it was 1.16 to 1.26), and `File.Rows` on a large
  sheet 1.36 times (it was 1.66).
- **A file that has lost its archive's directory is read by go-fast-core's
  `ziprecover`** (go-fast-core v0.1.6), this library's recovery moved to
  core and shared by every go-fast library that reads zip archives, so
  a cut file is read and reported (`input.repaired`, worded as before)
  the same way in each. Over the 6,615 corpus files, each read whole and
  cut at 13 places before its directory (92,610 reads), the output is the
  same in 91,610; the other 1,000 are the two fixes below and 15 reads of
  3 damaged files made by fuzzers, whose directory does not list the
  member at the start of the file and which are now read by their
  members' headers (one gives different damaged output, the others still
  an error, with the cut-off message).
- A part damaged inside its compressed data now keeps up to 32 KiB more
  of what was decompressed before the damage, as the new decompressor
  hands its output over in smaller reads. In 7 of 6,615 corpus files,
  all damaged, more text is kept, and where the damage is reported
  inside the text the message names it as the decompressor or the
  scanner now sees it: `inflate: the data ends early` in place of
  `unexpected EOF`, or the malformed XML the extra bytes reach.
- **go-fast-core v0.1.4** (was v0.1.2; v0.1.5 above). Its `Text` and
  `Markdown` allocate their result once: reading the 1,980 files of the
  batch benchmark allocates 2.65 GB rather than 3.15. The output is the
  same, as JSON, text and Markdown, over 6,615 corpus files.
- Reading a workbook takes about 4% less time. A number is no longer
  written as the parts of a fraction unless its format is one; a sheet
  that keeps no formulas, types or links skips the look-up of each
  cell's; and the cutter's scratch room is sized to the band, not to the
  widest sheet there can be. From go-fast-msbin, which shares the code.
  The output is the same.

### Fixed

- **Three readers kept a view of the scanner past the next token,** and
  read whatever the window held by then, once the window had moved on:
  - Word styles lost their identifier where `styles.xml` is larger than
    64 KiB, and their headings became paragraphs (2 corpus files);
  - a workbook's shared formulas were lost in large sheets (136
    formulas in 3 corpus files);
  - a newer chart (`chartex`) could take its category levels for
    values.

  The new decompressor's smaller reads made these show in small parts as
  well. The tests now also run with the scanner overwriting the bytes of
  every token it has passed (`-tags xmlscanpoison`, in CI), which fails
  any reader that keeps a view too long; over the corpus, with and
  without cell details, the output is then the same.
- **A file cut just after an archive stored uncompressed inside it** (a
  workbook or presentation embedded in a document) was read as that
  archive: its directory, at the end of what is left, was taken for the
  file's own. It is now read as itself, by its members' headers. This was
  979 of the 92,610 corpus reads above, nearly all a Word or PowerPoint
  file that came out as the workbook in it.
- **A member stored uncompressed whose sizes follow its data** no longer
  stops the reading of a cut file there (Go's zip writer makes such
  members; LibreOffice's `dd-stored.docx` is built of them): 6 cuts of
  that file that were an error are now read.

## [0.3.0] - 2026-11-23

### Added

- **A batch benchmark** (`bench/batch`): 1,980 Word, Excel and PowerPoint
  files from Common Crawl read in one process, against kreuzberg,
  calamine, docx-rs, pptx-to-md, markitdown, openpyxl, python-docx,
  docx2txt and python-pptx, with one worker and 24, and with the garbage
  collector at `GOGC` 100, 200 and 400. The README gives the results and
  what `GOGC` trades.

### Fixed

- **Numbers in General format round their fifteenth digit as LibreOffice
  does:** from the shortest decimal that is read back as the value, not
  from the binary value. 664.5600532184905 shows as 664.560053218491, not
  664.56005321849. 5,515 values in 31 of 6,615 corpus files change, each
  in its last digit. A duration that rounds to nothing has no sign
  (`0:00:00`, not `-0:00:00`), as in LibreOffice. A negative value that
  rounds to zero keeps its negative section, `(0.00)`: LibreOffice does
  the same with the value a cell stores.
- **Text joined from many pieces no longer costs time with the square of
  their number.** Consecutive code paragraphs of a Word document, and the
  cells a merged cell covers in Word and PowerPoint tables, were joined by
  copying the text so far for each piece: 60,000 code paragraphs, a file
  of 166 KB, took six seconds and allocated tens of gigabytes. Each is now
  appended once.
- **The runs of a workbook's strings are in their own fonts.** A cell in a
  symbol font whose string has runs in other fonts (a check mark in
  Wingdings, then words in Arial) had all its text read as codes of the
  symbol font, and a run in a symbol font in a cell that is not was left
  as codes. Each run is now in the font it names, and one that names none
  in the cell's: shared and inline strings of `.xlsx`, and the rich
  strings of `.xlsb`.
- Two warning messages said less than is read. `input.active_content` on
  Excel 4.0 macro sheets said the macros are not read; their formulas are
  read as text into the stored part, and none is run. The
  `limit.exceeded` message on the calculated entries of a pivot cache
  named fields and items; only calculated fields are read and counted.
  Codes and severities are unchanged.
- A scanner reset for another part no longer shows the last name and
  text of the part it read before. Until its first token, and as the
  text of the first start tags, it gave the previous part's; no reader
  looks there, and the output over 6,615 corpus files is unchanged.
  Found by the go-fast-core agent in go-fast-odf's copy of the scanner.

### Changed

- **The command writes JSON a block at a time, and a table a row at a
  time,** not each part encoded whole first. The bytes are the same. A
  workbook of 64 MB of text peaks at 18 MB rather than 1.7 GB, and
  `large.docx` at 43 MB rather than 110.
- **With more than one worker, parts are handed on as soon as they and
  those before them are read,** not a batch of four parts a worker at a time:
  `File.Parts` holds what is read ahead, not a whole batch. When a limit
  is met, what is not yet handed on is read again in order, as before.
- Number formats find the fifteen digits of most numbers (whole, or with
  up to four decimals) without the general conversion; the output is the
  same, checked on fifty million numbers.
- A sheet's text is kept in pieces that start at 4 KiB and double up to
  256 KiB, rather than 256 KiB from the first.
- **A part's XML scanner window holds the part, not 64 KiB whatever its
  size.** Most parts of a document are a few kilobytes; each had a new
  64 KiB window, which was most of what reading a Word document
  allocated. On 1,411 Word documents from Common Crawl, allocation falls
  from 2.33 to 1.15 GB and CPU time by 13% (one worker); with 24
  workers, the 1,980 Word, Excel and PowerPoint files take 0.59 s rather
  than 0.66. The output is the same.
- A part's scanner window is handed back when the part is read, and
  taken by the next part read, of the same document or another. On the
  Word batch, allocation falls from 1.15 to 0.96 GB more and CPU time by
  2–3%. The pool is that of go-fast-odf.
- **The XML scanner is faster on real parts:** 17% on Word, 14% on
  PowerPoint and 7% on Excel. Attributes are kept as offsets in the tag
  rather than slices, with the colon of each name found as the name is
  read; the end of a name is found by a table; and the namespace of the
  last prefix resolved is kept until the bindings in scope change. Over
  the whole read, 3–5% less time. The output is the same.

## [0.2.0] - 2026-11-23

Requires `go-fast-core` v0.1.2.

### Changed

- **Events every go-fast library can meet are raised with core's shared
  codes**, at the severity core gives them (the same as before). The code
  strings in the output change:

  | Was | Now | Severity |
  |---|---|---|
  | `ooxml.control_characters_removed` | `text.control_characters_removed` | info |
  | `ooxml.unread_content` | `input.unread_content` | warning |
  | `ooxml.part_damaged` | `input.stream_damaged` | warning |
  | `ooxml.properties_damaged` | `input.stream_damaged` | warning |
  | `ooxml.formula_no_value` | `table.formula_no_value` | info |
  | `ooxml.region_split` | `table.region_split` | info |
  | `ooxml.decrypted` | `input.decrypted` | info |

  The messages say what they said; damaged document properties now name
  them: "the document properties (docProps/core.xml) could not be read
  to their end; the properties read before the damage are kept".
  `ooxml.table_flattened` and `ooxml.integrity_mismatch` stay this
  library's own.

### Added

- **`Metadata.Encrypted` is set on a file that was decrypted**: by the
  agile or the standard scheme, with the password given, the password
  Excel uses when none is set, or a private key from `Options.Keys`. It is
  set whenever `input.decrypted` is raised, and on no other file.

### Deprecated

- `WarnControlCharsRemoved`, `WarnUnreadContent`, `WarnPartDamaged`,
  `WarnPropertiesDamaged`, `WarnFormulaNoValue`, `WarnRegionSplit` and
  `WarnDecrypted`. Each is now the shared code's value
  (`gofastcore.WarnTextControlCharactersRemoved`,
  `WarnInputUnreadContent`, `WarnInputStreamDamaged`,
  `WarnTableFormulaNoValue`, `WarnTableRegionSplit`,
  `WarnInputDecrypted`), so `w.Code == gofastooxml.WarnPartDamaged` still
  matches; use the core names. The deprecated names will be removed in a
  later release.

## [0.1.1] - 2026-11-22

Requires `go-fast-core` v0.1.1.

### Fixed

- **What a fixed bound leaves out is said.** Some fifty fixed bounds
  (a slide table's 16,384 columns, a 64 KiB field code, 16,384 document
  variables or defined names, a 64-byte list label, a chart's 1,024
  series, SmartArt's 65,536 nodes, a sheet's comments, links, drop-down
  lists and drawing parts, pivot caches, VBA modules) cut content with no
  warning. Each now says what it left out with `limit.exceeded`, severity
  error, once per part with a count; what belongs to no part is said on
  the document. `SECURITY.md` lists them.
- **Fields nested more than 64 deep** no longer unbalance the fields
  around them: their ends had closed the outer fields early, so later
  text could be read as a field's code, or a link given to the wrong
  text.
- A field code over 64 KiB is cut at 64 KiB wherever it comes from; one
  that was a single long piece was kept whole, and the nested code that
  took an outer one past the bound was dropped.
- A VBA project larger than 256 MiB is `limit.exceeded`, not
  `ooxml.part_damaged`. An encrypted file whose container has more than
  65,536 entries is refused with `ErrLimitExceeded`, not `ErrMalformed`.
- Data after the end of the archive past the first 1 MiB is said with
  `limit.exceeded` as well as in `input.trailing_data`.
- **Names and labels cut at their bound are said** where they reach the
  output: authors, names of sheets, shapes, tables, pictures, embedded
  files, VBA modules and defined names, a cell's stored value. A
  paragraph identifier longer than 32 bytes, which was dropped, is
  said too. Each cut gives how many bytes it left out. The bound on a
  name rises from 512 bytes to 1,024, so that a name of 255 characters,
  the most Excel allows, is whole in any script.

### Changed

- **Cut document properties are `limit.exceeded`**, severity error, in
  place of `ooxml.property_truncated` (severity warning): a value cut at
  64 KiB, custom properties past 256, and a custom property's name, now
  cut at 1,024 bytes (it was 256). `WarnPropertyTruncated` is kept,
  deprecated, and no longer raised.

- **`ooxml.part_damaged` is one warning**, with how many parts and the
  first eight, in place of one per part: "2 parts could not be read to
  their end (a, b)". Drawings in a Word document that name a chart or
  diagram the document does not have are likewise one warning, where
  there was one per drawing.
- A chart cut at about two million points is `limit.exceeded` at
  severity error, once per part, where it was severity warning once per
  chart.
- The document's warnings are added through `Document.Warn`, which keeps
  at most 1,000 (core v0.1.1).

## [0.1.0] - 2026-11-21

The first release. Requires `go-fast-core` v0.1.0.

**For code built against `main` before this release:** the series no longer
judges whether text is visible. It reports what a file declares, in
`Block.Display` (`hidden`, `no_ink`; JSON `display`, schema 0.2), in place
of `Block.Hidden` and its reasons. Removed: the reasons `tiny`,
`low_contrast`, `off_page`, `occluded`, `clipped`, `transparent` (now
`no_ink`) and `invisible_chars`; the warnings `text.hidden`,
`ooxml.hidden_unchecked` and `ooxml.unshown_text_long`;
`File.HiddenChecked`, `Options.DeepHidden` and the command's
`-deep-hidden`; the command's `-exclude-hidden` is `-exclude-display`.
Invisible characters are kept in the text with no reason. Word field codes
are all kept, marked `stored`, where only some were kept and rendered; a
header or footer part no section names, and a SmartArt node the drawing
leaves out, have no reason. A formula whose result is empty text has a
result: `ooxml.formula_no_value` no longer counts it.

### Formats

- **Word** (`.docx`, `.docm`, `.dotx`, `.dotm`): headings, paragraphs, list
  items with their computed labels, tables with merged cells, footnotes and
  endnotes numbered as the document's settings and sections say, comments,
  tracked changes, headers and footers, text boxes, pictures, embedded
  files; spans for bold, italic, underline, strike-through, superscript,
  subscript and links.
- **Excel** (`.xlsx`, `.xlsm`, `.xltx`, `.xltm`): every sheet as a part,
  its cells as tables with what each cell displays (number formats, dates
  in ISO 8601, stored results of formulas), declared tables with their
  names, pivot tables, merged cells, comments, drop-down lists, text in shapes with its
  links, pictures, embedded files. Sheets are read in parallel.
- **Excel binary workbooks** (`.xlsb`): read into what the same workbook
  as `.xlsx` gives, with the same formats, tables, display reasons and
  limits, and a band of rows at a time. Formulas, which this format
  stores compiled, are turned back into the text Excel shows: those of
  cells, defined names, drop-down lists, macro sheets and the calculated
  fields of pivot caches. That includes references to a table's columns
  by name and to other workbooks, and calls of add-in functions and of
  the functions and commands of macro sheets. One that cannot be read
  back (through a DDE or OLE link, or to a table or name the workbook
  does not have) is left out and counted in `ooxml.unread_content`.
  Pivot tables have their names and roles, and caches whose source is
  gone are stored with their records, as in `.xlsx`.
- **PowerPoint** (`.pptx`, `.pptm`, `.ppsx`, `.ppsm`, `.potx`, `.potm`):
  every slide as a part, with titles, body text with bullets and numbers,
  tables, pictures, speaker's notes, comments, the text and pictures of
  layouts and masters, the header and footer of notes pages and handouts,
  and the place of every block on the slide. Slides are read in parallel.
- **Symbol fonts** (Symbol, Wingdings, Wingdings 2 and 3, Webdings) in all
  three, written as the characters Unicode gives their symbols.
- **Password-protected files** of all three, in both encryption schemes
  Office has used (2007, and 2010 and later), with `Options.Password`.
- **Files encrypted for a certificate**, with the private key in
  `Options.Keys` (RSA, any `crypto.Decrypter`), or `-key` in the command.
  Built from the specification and an encryptor written for the tests: no
  such file made by Office was available.
- **Pictures** in all three are blocks, with their place, size and
  alternative text, by default; their bytes with `ImagesData`.

### API

- `Extract`, `ExtractFile` and `Extractor`, which implements
  `gofastcore.Extractor`: the whole file as a `gofastcore.Document`.
- With `Options.Cells`, the formulas of cells (shared formulas moved to
  each cell) and the types and stored values of what they hold; with
  `Options.Spans`, cell hyperlinks; both in `Table.Cells`.
- A last part of kind `stored`, in all three formats, for what a file
  stores and shows nowhere: the code of VBA projects, custom XML data,
  Word's document variables, Excel's defined names, the code of Excel 4
  macro sheets, the formulas of pivot caches' calculated fields, and data
  appended after the end of the zip archive (`after_end`, with
  `input.trailing_data`).
- Every code of a Word field, as a `note` block of type `field` after its
  paragraph, marked `stored` `field_code`: in place, and left out of
  rendered text unless `RenderOptions.Stored` is set.
- Word's Horizontal Line as a `thematic_break` block, in the body. A
  paragraph that only has a border is not one, and section, page and
  column breaks give no block.
- Equations in Word and PowerPoint written in UnicodeMath, with their
  structure; a Word display equation as a `formula` block.
- Excel's drop-down lists as `note` blocks of type `choices` at their
  cells: the values, one per line, or the reference they are taken from.
- Charts in all three formats, both kinds, as a caption with the title
  and tables of their data with role `chart`, the chart's type, name and
  axis titles; series a filter leaves out, with the reason `hidden`; Excel chart
  sheets; the workbook a chart embeds as an embedded file.
- Pivot tables, as one table with role `pivot` and the pivot table's name;
  the records of pivot caches whose source is not in the workbook, in the
  stored part.
- SmartArt in all three formats: the text of each node as list items in
  the model's order and nesting, placed by the drawing Office made of it.
- `Open`, `OpenBytes`, `OpenReaderAt` and `File`: a part at a time
  (`Parts`, `Part`), a sheet in bands of rows (`Rows`, about 1.6 times
  as fast with more than one worker, which decompresses the sheet ahead of
  the reading), embedded files
  (`Children`), without holding the document. `Children` after `Parts`
  has what the parts left of the text the document may hold, as in
  `Document`.
- With more than one worker, a Word body or a sheet of 1 MiB or more is
  decompressed ahead of its reading, as `Rows` does: 1.16 to 1.26 times as
  fast for such a file, with the same document.
- The command `gofastooxml`: JSON, written a part at a time as the parts
  are read, Markdown or text, with the render
  flags every go-fast command shares (`-furniture`, `-stored[=kinds]`,
  `-part-markers`, `-exclude-display`, `-children`).

### Safety

- Limits on input size, decompressed bytes, the text a document may hold
  (link targets included, as often as they are written, and a cost for
  every block and every table cell), archive members,
  cells and password-hashing rounds; no crash, hang or unbounded
  allocation on any input. See `SECURITY.md`.
- A file cut short, which has lost the directory of its archive, is read
  by its members' own headers as far as they go, and says so
  (`input.repaired`).
- Everything a file holds is extracted. Where the file declares text not
  shown or drawn with no ink, the block says so (`Display`: `hidden`,
  `no_ink`): hidden formatting; hidden sheets, rows, columns, slides and
  shapes; headers and footers the document's settings switch off; a
  number format that shows nothing; text with no fill or a fill of no
  opacity. Nothing is judged from appearance (colour, size, position, what
  covers what), and a block with no reason says nothing about whether a
  reader can see it. See the README.
- A picture that fills a shape in Word is a picture block.
- A file protected by rights management is refused with a message that
  says what it is.
- Macros, external references and encrypted content are reported, never
  run, followed or guessed at.

### Not in this release

- The legacy binary formats (`.doc`, `.xls`, `.ppt`).
- Files protected by rights management.

[Unreleased]: https://github.com/go-fast-docs/go-fast-ooxml/compare/v0.15.0...HEAD
[0.15.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.15.0
[0.14.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.14.0
[0.13.4]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.13.4
[0.13.3]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.13.3
[0.13.2]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.13.2
[0.13.1]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.13.1
[0.13.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.13.0
[0.12.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.12.0
[0.11.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.11.0
[0.10.2]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.10.2
[0.10.1]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.10.1
[0.10.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.10.0
[0.9.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.9.0
[0.8.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.8.0
[0.7.6]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.6
[0.7.5]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.5
[0.7.4]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.4
[0.7.3]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.3
[0.7.2]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.2
[0.7.1]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.1
[0.7.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.7.0
[0.6.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.6.0
[0.5.3]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.5.3
[0.5.2]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.5.2
[0.5.1]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.5.1
[0.5.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.5.0
[0.4.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.4.0
[0.3.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.3.0
[0.2.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.2.0
[0.1.1]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.1.1
[0.1.0]: https://github.com/go-fast-docs/go-fast-ooxml/releases/tag/v0.1.0
