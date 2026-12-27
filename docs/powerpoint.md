# PowerPoint presentations

**One part per slide**, in the order of the presentation, hidden slides
included. `Width` and `Height` are the size of the slide in points, and
every block that comes from a shape has `loc.bbox`: the shape's box on the
slide, after the groups it is in have moved, scaled, turned and mirrored
it. A placeholder that does not say where it is has the place of the
placeholder it takes after, on the layout or the master. A block of a
shape with no box at all (it says none, and it takes after no
placeholder that does) records the bytes of its shape's element in the
slide's part instead (`loc.path`, `loc.offset`, `loc.length`). So do the
blocks of a slide's notes page, in the notes page's part: a shape's box
there is on the printed page, not on the slide, and is not given. A
comment records the bytes of its element (`p:cm`, `p188:cm`; a reply,
`p188:reply`) in the part of comments.

| On the slide | In the model |
|---|---|
| Title | `heading` level 1, and the part's `Name`. A title of several paragraphs is one heading |
| Subtitle | `heading` level 2 |
| Body text and text boxes | `list_item` where the paragraph has a bullet or a number, with its level, and the bullet or the number as shown in `Marker` (`•`, `3.`, `b)`, `IV.`); `paragraph` where it has none |
| Table | `table`, with merged cells, the first row as header where the table says it is one, and `Attrs["name"]` the name of its frame (`p:cNvPr`, "Table 3"), as go-fast-odf names a table in a frame |
| Picture | `image`, with its description as text, unless `Options.Images` asks for none: then its description is a `note` of type `attribute` (`descr`) at the picture's place |
| Date, footer and slide-number placeholders | `footer`. A slide-number field shows the slide's number |
| Text the layout or the master has of its own | `header` if it is in the upper half of the slide, `footer` if in the lower; on every slide that uses it, once where layout and master repeat each other in the same place; with the reason `hidden` on a slide that switches it off ([What the file declares](display.md#what-the-file-declares)). A slide-number field shows the slide's number |
| Speaker's notes | The text of every shape of the slide's notes page, placeholders and text boxes alike: `note` blocks of type `speaker`, one for each paragraph, with its formatting and links (`Options.Spans`), in the order the shapes of a slide are read in (a placeholder that has no place of its own takes the notes master's). A table is a `table` block with the name of its frame, as on a slide. A slide-number field shows the slide's number. The frame of the picture of the slide, and the date and the page number, which PowerPoint fills in when it prints, are not read: of the date placeholder, the date field (`a:fld`); text an author typed there instead, or beside the field, is read as notes. go-fast-msbin reads the notes of a `.ppt` file the same way |
| Header and footer of the notes pages | `header` and `footer` blocks after a slide's notes: the notes page's own, or the notes master's, with the master's own text. A header or footer the master switches off (`p:hf`) has the reason `hidden`. A slide-number field in the notes master's header, footer or own text shows the number of the slide whose notes page it is behind, as go-fast-msbin fills it in; the handout master's shows what the file saved |
| Header and footer of the handouts | `header` and `footer` blocks from the handout master, once, after the first slide. A slide-number field in them shows the first slide's number, as go-fast-msbin fills a `.ppt` file's |
| Comments, in both the older and the threaded form | `note` blocks of type `comment`, with author and date; replies follow the comment. A threaded comment anchored to a shape or group follows that shape's or group's blocks. One anchored to a range of a shape's text follows the block holding the range's first character. Other comments come after the speaker's notes: those in the older form, placed at a point of the slide, those anchored to nothing, and those whose shape gives no block |

Whether a paragraph has a bullet, how large its text is and what colour it
has are often not said on the slide: they come from the placeholder on the
layout, from the one on the master, from the master's style for that kind
of text, or from the presentation's defaults. All of those are read. The
"Click to edit" text of the placeholders on layouts and masters is not on
any slide and is not extracted.

**Layouts and masters.** What a layout or master has of its own (not in
a placeholder) is on every slide that uses it: its text, its pictures,
and its tables, charts and SmartArt diagrams, read as a slide's are, and
what the actions of those shapes do ([What a file stores](display.md#what-a-file-stores-and-shows-nowhere)), after the slide's own
shapes. Each such block records its location twice: its box on the slide
(`Loc.BBox`), and the bytes of its shape's element in the layout's or
master's part (`Loc.Path`, `Loc.Offset`, `Loc.Length`; what an action
does, the bytes of its action elements). A slide that switches off what
its layout and master put on it (`showMasterSp="0"`), or whose layout
switches off its master's, is given it all the same, with the reason
`hidden`, as the file declares; text the layout repeats from its master,
in the same place, is then given twice where one is shown and the other
not. A slide-number field in that text shows the number of the slide,
as on the slide itself and in the notes master's text; the file saves
"‹#›" there.

**Sections.** A presentation's sections (`p14:sectionLst`) are its own
table of contents: `Document.Outline`, each section's name (level 1)
with the number of its first slide, 0 for a section with none.

**Reading order.** Shapes are stored in the order they were drawn, not the
order they are read in. The blocks of a slide are given title first, then
from the top down, and from left to right among shapes that start beside
each other. A group is read as one thing, at the place of the group. Shapes
that lie wholly outside the slide come after those on it, then the layout's
and master's text and pictures, the notes and the comments not anchored to a shape. The order is a reading of
the layout; what each block is and where it ends are declared, so blocks
stay `origin: native`.

**Limits.** `Extractor.MaxCells` bounds the cells of tables as it does for
workbooks. The text of a master is on every slide that uses it, so a long
master and many slides can ask for much more than the file holds: at most
about a million blocks are repeated in this way over a presentation, and a
slide past that says so with `limit.exceeded`. What a limit leaves out is
the same for any number of workers.

**Not read:** sound and video clips, counted in `input.unread_content`;
what a notes page holds besides text and tables, counted there by kind
("picture in speaker notes", "chart in speaker notes", "SmartArt diagram
in speaker notes", "object in speaker notes", "audio or video clip in
speaker notes"), an object given in two forms once, and what the notes
master holds besides its text, counted with the same kinds once for the
notes master (it is read with the first notes page; a presentation
without notes does not count it);
the lists of programmable tags that add-ins and macros store on the
presentation, its slides, layouts, masters and shapes (`p:tagLst`, a
part each), all those the file holds counted there once, whichever
slides are read ("2 programmable tag lists"); animations. An action that
starts a program, opens a file (`ppaction://hlinkfile`; a link to another
presentation, `ppaction://hlinkpres`, is one too) or runs a macro
is reported as `input.active_content` (severity info, "3 actions that
start a program, open a file or run a macro; none of it is run", "1 action
that starts …" for one) and never
run; so is an object's verb (`ppaction://ole`), which asks the program
of an embedded object to open or run it. What each does is read as
text, as go-fast-pdf reads a Launch action's: a `code` block,
`stored=macro`, with no language, a line each, in go-fast-msbin's
words: "Action run macro: <name>", "Action start program: <target>",
"Action open file: <target>" (a file, or another presentation, with
" (slide <n>)" where the action names one of its slides), "Action OLE
verb: <n>", the target that of the action's relationship; a shape's
actions in one block, after the shape's blocks at its place (a group's
after its shapes, a table cell's after the table, a text's after its
paragraphs, a SmartArt diagram's text's after the diagram), whether or
not the shape gives text. The message says so ("read as text into the
stored part"). An action that names nothing of what it runs as text (a
macro with no name, a program or file with no relationship, an object
verb left empty) gives no block: it is counted as an "action that
starts a program, opens a file or runs a macro named by other than
text", and in `input.unread_content` ("action whose target is not
text"), as go-fast-msbin counts a `.ppt` file's. The same is true of a
shape or text of a drawing on a sheet (the note at the shape's cell),
of a Word drawing (after its blocks, an action Word writes on both
`wp:docPr` and the picture once), and of the text of a SmartArt
diagram in either. On text, the address of a file it opens is given as
a link's. Each
link counts once, as go-fast-msbin counts a `.ppt` file's: runs one
after another in a text body, across paragraphs too, with the same
action and relationship are one link however many runs it is written
in, and a shape's actions (on a click, on the mouse passing over it)
are one. The actions of the shapes of the layouts and masters the
slides use are on every slide that shows those shapes, those of the
notes master after its text on every notes page, and those of the
handout master with its text, after the first slide, as their text is
(go-fast-core's rule for a master's content), each block at the place
of its elements in the master's or layout's part (a text's from its
first run's element to its last's) and at the shape's on the slide;
each is counted once, however many slides show it, whichever slides
are asked for. The actions of a layout's or master's placeholder are on
no slide (a slide's own placeholder takes after its text and look, not
its actions): they are in the stored part. For that, each slide's relationships and the layout and
master it uses are read when the file is opened, and kept for its
slide, not read again: reading the whole presentation reads nothing
more than before.

**Layouts and masters no slide uses** are read only when
`Options.UnusedMasters` asks for them (`-unused-masters`), as
go-fast-msbin and go-fast-odf read a `.ppt`'s masters and an `.odp`'s
master pages: off by default, so that a presentation is read as fast as
without them. Without it they are not read, and nothing of them is
given or counted, the actions of their shapes neither. With it, a
layout or master the presentation lists (`p:sldMasterIdLst`, and each
master's layouts) that no slide uses, as a template's are, is read when
the file is opened, and its own text, pictures and tables are in the stored part, by
go-fast-core's stored kind `master`: as a slide that used it would be
given them (`header` or `footer` by the half of the slide, each block
with its box and the bytes of its shape's element in the part), a
master's before its layouts', each block with `stored=master` and its
name in `Attrs["name"]` (the layout's or master's `p:cSld name`, or for
a master that names none its theme's, which PowerPoint shows as the
master's name). What the actions of its shapes do is with them, as
`macro`, and what its placeholders' do with the other placeholders'.
Each counts once, in `input.active_content` and the other warnings, as
a used one's does. Its placeholders are filled only by a slide and are
not given, nor their prompt text; a slide-number field in its own text
shows what the file writes in it ("‹#›"). Reading them costs time: 27%
more instructions over the corpus's 116 dev presentations, most of it
decompressing and scanning parts a slide never reads; without the
option nothing of them is read, and reading costs what it did.
