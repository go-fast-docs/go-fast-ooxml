- **Word: `xml:space="preserve"` on the root element of a part is
  followed.** Some programs that make a Word file of a PDF write it there
  once, and each space between two words as a `w:t` of its own with no
  mark. The spaces were dropped and the words read as one
  (`CityofPlainwell`); they are now kept, in the body, headers, footers,
  notes and comments. A `w:t` that says `xml:space="default"` drops its own.
  - New `TestWordSpaceKeptByRoot`; it failed before the change.
