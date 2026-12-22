- **Excel: the font of a run is read wherever it stands in the run's
  properties.** It was read only as the first of them, and Excel writes
  bold, size and colour before it. In a workbook with a symbol font, a
  cell in Symbol with its words in Arial was given in Greek letters
  ("Πλεασε εντερ" for "Please enter"), and a check mark in Wingdings within a
  cell of ordinary text as "ü".
  - `TestTextInSymbolFonts` has a run as Excel writes it; it failed before
    the change.
