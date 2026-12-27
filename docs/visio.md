# Visio drawings

All six kinds of Visio package (Visio 2013 and later) are read: drawings
(`.vsdx`), drawings with macros (`.vsdm`), templates (`.vstx`, `.vstm`)
and stencils (`.vssx`, `.vssm`). `Source.Format` is `vsdx` for all of
them; `Source.MIME` says which kind the file is
(`application/vnd.ms-visio.drawing`,
`application/vnd.ms-visio.drawing.macroEnabled.12`,
`application/vnd.ms-visio.template`,
`application/vnd.ms-visio.template.macroEnabled.12`,
`application/vnd.ms-visio.stencil`,
`application/vnd.ms-visio.stencil.macroEnabled.12`). A Visio package
without a table of content types, which some programs write, is read by
the relationships that lead to its parts, with `input.repaired` (severity
info) saying so; any other zip archive without one is refused as before.

**One part of kind `page` per foreground page**, in the order of the
drawing, named by the page's name. `Width` and `Height` are the size of
the page in points, and every block that comes from a shape has
`loc.bbox`: the shape's box on the page, measured from its top left
corner, after the groups it is in have moved, turned and mirrored it. A
drawing with no pages has one part that says so.

| In the drawing | In the model |
|---|---|
| A shape's text | `paragraph` for each paragraph; `list_item` (level 1) where the paragraph's format has a bullet, with the bullet's characters (`BulletStr`) as `Marker`, `•` when it gives none |
| A field | The value Visio stored for it on that shape (the `Field` row's `Value`) |
| A picture | `image`, unless `Options.Images` asks for none |
| A shape's link | With `Options.Spans`, a span over the shape's text with its address (its default link, else its first; the place in the target after `#`) |
| A background page | Its text on every page it is behind, after the page's own: `header` if it starts in the upper half of the background page, `footer` if in the lower; pictures stay `image`. The background page behind that one follows, in turn |
| A background page behind no page | A part of its own, after the foreground pages, in the order of the drawing: a person can open it in Visio |
| A shape's data (the Shape Data window) | A `table` after the shape's text, at its place, `stored` `shape_data`, `name` the shape's name: a row for each item, its label then its value (see below) |
| Comments | `note` blocks of type `comment`, with author and date. One on a shape (`ShapeID`) follows that shape's blocks; for a group, also those of the shapes it holds. One on the page, or on a shape that gives no block, comes after the page's own text |
| An embedded object | A child, through `Options.Child` |
| A data recordset (`visio/data`) | A `table` in the stored part, `stored` `linked_data`, `name` the recordset's name (see below) |
| The VBA project of a `.vsdm` or `.vstm` | The stored part, as for Word, Excel and PowerPoint |

**Masters.** A shape dropped from a stencil is an instance of a master,
and says only what differs from it: its place, often its field values,
rarely its text. Whatever an instance does not set (a cell, a row of a
section, its text) is the master's, and is read from there, as Visio
shows it. A shape that has text of its own, even empty, does not show the
master's. The text's formats (bullets, bold and the like, transparency)
are also taken, after the shape and its master, from the style its text
takes after. The masters of a drawing or template are not parts: their
text is on every shape that uses them.

**Shape data.** The items of a shape's Shape Data window are its
`Property` rows: the master's first, in its order, with the shape's own
values over them and without the rows the shape deletes, then the
shape's own. Each is a row of two cells: the label, or the row's name
(`Port_A`) where the label is empty, and the value exactly as Visio saved
it (the `Value` cell's `V`: a date as `2026-11-26T00:00:00`, a number as
it is stored, not as its format shows it). An item with no value is kept
with an empty value; Visio saves one with the formula `No Formula`, and
its saved value is not read. A row the file declares invisible
(`Invisible` 1) is hidden, by a `DisplayCells` region over the row
(invisible rows one under another make one region). The
table is never drawn, so Markdown, HTML and text leave it out unless
`RenderOptions.Stored` or `StoredKinds` asks for it (`-stored`,
`-stored=shape_data`); JSON always has it.

**Data recordsets.** A drawing linked to outside data (a workbook, a
database, a list) keeps a copy of the data it last fetched, as Visio's
External Data window shows it. Each recordset is a table of the stored
part, its header row the names of the columns, then a row for each
record, a value it lacks empty. The data is never fetched again.

**Stencils.** In a stencil (`.vssx`, `.vssm`) each master, which the
Shapes pane shows, is a part of kind `page`, after the stencil's pages,
in the order of the stencil, named by its name and with the size of its
page: first the description the Shapes pane shows for it (its prompt),
then its shapes' text and data, read as on a page. A master the stencil
hides has the part's `display` `hidden`.

**Reading order.** As for slides: from the top of the page down, and from
left to right among shapes that start beside each other; a line or
connector stands at its start; a group is read as one thing, at the place
of the group, with its shapes in the same order inside it; shapes wholly
off the page come after those on it, then the background pages' text and
the comments.

**Limits.** A master's text and data are on every instance of it, and a
background page's on every page in front of it, so a small file can ask
for much more than it holds: at most about a million blocks and rows of
shape data are taken in this way over a drawing, and a page past that
says so with `limit.exceeded`. `Extractor.MaxCells` bounds the cells of
shape data and recordsets as it does for workbooks. Shapes past 262,144
on a page or master, rows of a section past 16,384, background pages
more than 16 behind a page, or that lead back to a page already shown,
recordsets past 1,024 and columns of a recordset past 16,384 are left
out, each with `limit.exceeded`. Shapes in groups nested more than 64
deep are read, placed by the group 64 deep, also with `limit.exceeded`
(under "What a fixed bound leaves out is said").

**Not read:** ink. Connections between shapes give no text.
