# Pictures

- **Pictures are blocks.** Every picture is an `image` block with its
  place, its size and its alternative text, unless `Options.Images` is
  `ImagesNone`; `ImagesData` adds the bytes.
- **The data of a picture is the picture as the document shows it**, as
  go-fast-core's documentation has it (Images), in Word and PowerPoint: turned and
  mirrored as the picture's `a:xfrm` says, and in PowerPoint the groups it
  is in, to the nearest of the eight positions that right angles and
  mirrors give. `Image.ID` then has the position after the part's name
  (`ppt/media/image5.jpeg-r90`), and the size is that of the picture as it
  is shown, with `ImagesMeta` too. Given as stored: every picture that is
  shown as it is stored, with the file's own bytes, but for a JPEG of four
  inks (below); a turned one that is not a PNG or JPEG, or cannot be
  decoded, with the warning
  `image.as_stored`; and, without a word, what is not looked at: a picture
  in Excel or Visio or a legacy (VML) one that is turned, and a turn of the
  group a Word picture is in. The data's transparency and, but for a JPEG
  of four inks, its colours are as they are stored.
- **What an embedded object looks like is a picture**, at the object. Where
  the object names it (a `p:pic`, or Word's `w:object`), it is read there;
  else from the VML drawing beside the slide or the sheet
  (`vmlDrawing`), which alone has it in a presentation written before
  2010 and in every workbook. In a workbook that drawing also has the
  looks of ActiveX controls and signature lines, each given at the cell
  it begins at; a picture in a group (`v:group`) is at the cell the group
  states, wherever in the group that stands, or at its own, and where
  neither states a cell it has no place, and follows all that has one.
  In PowerPoint the picture of an ActiveX control (`p:control`) is given
  too: the picture in it, else that of its shape in the drawing, found by
  the control's `spid`, at the place the drawing states. The pictures of a
  sheet's header and footer (`legacyDrawingHF`) are not read.
- **A picture that is cropped is given whole, as the file holds it**, in
  Word, PowerPoint and Excel: the data is what is stored, also the part
  that the document does not show, so that a program sees all that is in
  its documents. `Image.Crop` says what is cut off at each side and the
  size of the whole picture, so that a program can cut the part shown
  itself, and `Image.ID` and the size are those of the whole picture, with
  `ImagesMeta` too. The crop is to a rectangle: the shape a picture is cut
  to (`a:prstGeom`, `a:custGeom`) is not applied.
- **A JPEG of four inks (CMYK) is given as an RGB JPEG**, also where the
  document neither crops nor turns it, as go-fast-core's documentation has it
  (Images): few programs show the colours of inks, and some show them
  inverted. Its `Image.ID` does not say so. One that cannot be decoded is
  given as it is stored, with the warning `image.as_stored`.
- **Pictures that are turned or made RGB are made several at a
  time**, on the workers that read the parts (`Options.Workers`, all the
  CPUs by default), with up to 256 MiB for all that are made at once. A
  photograph of 12 megapixels takes about a quarter of a second of one
  worker. The document is the same with any number of workers.
- **A drawing of Windows (WMF, EMF) is read for two things**, by
  go-fast-core's `metafile` and as its documentation has them (Images), in all
  four formats. One that paints one bitmap and nothing else that is seen
  is given as that bitmap: a PNG, with `-bitmap` in its `Image.ID`
  (`word/media/image3.emf-bitmap`). Any other is given as it is stored,
  its `MIME` `image/emf` or `image/wmf`, whichever of the older names the
  file uses; it is never drawn. The text that it draws is a `note` of type
  `picture_text` after it, with the same place, and with `ImagesNone` too:
  the labels of a diagram, or the cells of a worksheet that a slide shows.
  A drawing shown many times, such as a logo of a layout, has its text
  once. The text of a drawing is held until it is known where it goes, and
  what is held counts against the text the document may hold
  (`Limits.MaxTextBytes`); a drawing whose text is past that bound is left
  out, and `limit.exceeded` says of how many
  drawings the text is left out. With `ImagesNone` these drawings alone are read of the pictures.
  What cannot be read of them (records of EMF+, damage, text whose
  characters the file does not give) is counted in `input.unread_content`;
  a compressed drawing (`.emz`, `.wmz`) is given as it is stored, and its
  text is not read and not counted.
- **The picture of an embedded file says which file it stands for**: its
  `Attrs["child"]` is the number of the file in `Document.Children`, in
  Word, PowerPoint and Excel. Where `Options.Child` can be expected to read the file
  (`Options.ReadsChild`), the text drawn in its picture is left out, as the
  file itself has it, but for the label of an icon, which the file does
  not have. The command says so (`Options.ChildReads`) of every
  Office file that opens, an encrypted one with its password or key, but not
  where `-children=false` leaves the embedded files out of Markdown and
  text. From `File.Part`, which reads one part alone, the child's number is
  the number among the files of that part.
- **With `ImagesNone` a picture's alternative text is kept**, as
  go-fast-core's documentation has it for every library: there is no image
  block, and the alternative text, text its author wrote, is a `note` of
  type `attribute` where the image block would stand, with the location
  the image block would have and the display reasons it would carry (a
  picture declared hidden, or one in hidden text, gives a note with
  `hidden`: an attribute note has no display reason of its own and
  carries those the file declares for the element its attribute is on,
  the same in every library of the series). Nothing else of the picture is
  carried over: not where it links to, its name or its size.
  `Attrs["attribute"]` is the
  format's own name for the text, the attribute or value it was read
  from: `descr`, the description in a drawing's properties (`wp:docPr`
  in Word, `p:cNvPr` in PowerPoint, `xdr:cNvPr` in Excel); `title`,
  which Word's `wp:docPr` keeps beside it, read where there is no
  description; `alt`, a legacy (VML) picture's shape's, else `o:title`,
  its `v:imagedata`'s; `Text`, the key of the rich value of a
  picture placed in an Excel cell. A picture with no alternative text,
  or with one that is empty or all white space, gives no note, and a picture a Word file holds twice, for new readers
  and for old (`mc:AlternateContent`), gives the note of the one read
  with pictures. A Visio picture gives none: the reader reads no
  alternative text of a Visio shape. The notes stand for their pictures:
  a picture's alternative text is the picture's, not text of the part,
  so a part of pictures alone is `part.image_only` whether they have
  alternative text or not, and whatever `Options.Images` is.
