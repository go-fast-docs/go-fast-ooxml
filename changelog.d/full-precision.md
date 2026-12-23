- **A spreadsheet's numbers have every digit the file stores.** A cell
  was written as Excel shows it, rounded by its format: 841 for 840.582,
  with nothing in the output to say so unless `Options.Cells` was set. It
  is now `840.582`, and `29.536178%` in a cell that shows 29.54%: the
  percent sign, currency, thousands and scaling are as they were. The
  values of charts follow the same rule, in Word and PowerPoint too. Dates
  are unchanged. `Options.Rounded`, and `-rounded` in the command, give
  the numbers as before, as the cells show them.
