// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package warn

import (
	"strconv"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/cfb"
	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/loss"
	"github.com/go-fast-docs/go-fast-core/opc"
	"github.com/go-fast-docs/go-fast-core/vba"
	"github.com/go-fast-docs/go-fast-core/xmlscan"
	"github.com/go-fast-docs/go-fast-ooxml/internal/omml"
)

// The fixed bounds of this library that can leave content out. Each is
// said once per part it left something out of, as limit.exceeded with
// severity error, with how much it left out; a bound that only bounds
// work loses nothing and is not here.
var (
	// Word.
	CapFieldCode    = loss.NewCap("field codes longer than "+itoa(MaxFieldCode)+" bytes were cut there", "field", "fields")
	CapFieldDepth   = loss.NewCap("fields nested more than "+itoa(MaxFieldDepth)+" deep were read as text of the field around them; their codes were not kept", "field", "fields")
	CapListLabel    = loss.NewCap("list labels longer than "+itoa(MaxListLabel)+" bytes were cut there", "label", "labels")
	CapNoteSections = loss.NewCap("sections past "+itoa(MaxNoteSections)+" number their notes as the document does, not as they say", "section", "sections")
	CapVariables    = loss.NewCap("document variables past "+itoa(MaxVariables)+" were not read", "variable", "variables")
	CapTableDepth   = loss.NewCap("tables nested more than "+itoa(MaxNesting)+" deep in tables and text boxes were not read as tables: each paragraph in them was read as a line of the cell around them, or in a text box as a paragraph of its own", "table", "tables")
	CapBoxDepth     = loss.NewCap("text boxes nested more than "+itoa(MaxNesting)+" deep in tables and text boxes were read as plain text, a paragraph for each of theirs, without their formatting, field codes, links, notes, pictures or what they declare hidden", "text box", "text boxes")
	CapRubyDepth    = loss.NewCap("rubies nested more than "+itoa(MaxNesting)+" deep in rubies were read as the text of their runs in the order written, each guide before its base", "ruby", "rubies")
	CapMathDepth    = loss.NewCap("elements of an equation inside "+itoa(MaxMathDepth)+" or more of its elements were each read, with all they hold, as the text of their runs, without their structure", "element", "elements")
	CapAltDepth     = loss.NewCap("alternate content nested more than "+itoa(MaxNesting)+" deep in alternate content was read by every choice it holds and by none of its fallbacks", "element", "elements")
	// PowerPoint.
	CapSlides            = loss.NewCap("slides past "+itoa(MaxSlides)+" were not read", "slide", "slides")
	CapSlideTableColumns = loss.NewCap("table cells past column "+itoa(MaxTableColumns)+" were not read", "cell", "cells")
	CapCommentDepth      = loss.NewCap("replies nested more than "+itoa(MaxCommentDepth)+" deep were read as part of the comment around them", "reply", "replies")
	CapCommentAuthorID   = loss.NewCap("comments whose author is named by more than 64 bytes were read with no author", "comment", "comments")
	CapCommentDate       = loss.NewCap("comment dates longer than 64 bytes were not read", "date", "dates")
	CapCommentAuthors    = loss.NewCap("comment authors past "+itoa(MaxCommentAuthors)+" were not read; their comments have no author", "author", "authors")
	CapPlaceholders      = loss.NewCap("placeholders of a layout or master past "+itoa(MaxPlaceholders)+" were not read; slide placeholders that would inherit from them do not", "placeholder", "placeholders")
	CapGroupDepth        = loss.NewCap("groups and alternate content nested deeper than "+itoa(MaxGroupDepth)+" elements were read without recursion: the shapes in them placed as the group around them places its own, without the transforms of the groups in them; the actions of those groups given before their shapes, at no place; of alternate content every choice read and none of its fallbacks", "element", "elements")
	// Visio.
	CapPages         = loss.NewCap("pages past "+itoa(MaxSlides)+" were not read", "page", "pages")
	CapShapes        = loss.NewCap("shapes of a page or master past "+itoa(MaxShapes)+" were not read", "shape", "shapes")
	CapShapeDepth    = loss.NewCap("shapes in groups nested more than "+itoa(MaxShapeDepth)+" deep were read without recursion: placed as the group "+itoa(MaxShapeDepth)+" deep around them places its own shapes, without the transforms of the groups in it", "shape", "shapes")
	CapShapeRows     = loss.NewCap("rows of a section of a shape past "+itoa(MaxShapeRows)+" were not read (formats of text, fields, shape data, links)", "row", "rows")
	CapShapeText     = loss.NewCap("text of a shape past "+itoa(MaxShapeText)+" runs, fields and paragraph marks was not read", "shape", "shapes")
	CapMasters       = loss.NewCap("masters past "+itoa(MaxShapes)+" were not read", "master", "masters")
	CapStyleSheets   = loss.NewCap("style sheets past "+itoa(MaxShapes)+" were not read", "style sheet", "style sheets")
	CapBackPages     = loss.NewCap("background pages behind a page past "+itoa(MaxBackPages)+" in turn, or that lead back to a page already shown, were not read", "page", "pages")
	CapRecordsets    = loss.NewCap("data recordsets past "+itoa(MaxRecordsets)+" were not read", "recordset", "recordsets")
	CapRecordColumns = loss.NewCap("columns of a data recordset past "+itoa(MaxRecordColumns)+" were not read", "column", "columns")
	// Excel.
	CapSheets              = loss.NewCap("sheets past "+itoa(MaxSheets)+" were not read", "sheet", "sheets")
	CapSheetRows           = loss.NewCap("rows past row "+itoa(MaxRows)+" of the sheet were not read", "row", "rows")
	CapSheetCols           = loss.NewCap("cells past column "+itoa(MaxCols)+" of the sheet were not read", "cell", "cells")
	CapComments            = loss.NewCap("comments of a sheet past "+itoa(MaxComments)+" were not read", "comment", "comments")
	CapCommentAuthorsSheet = loss.NewCap("comment authors past "+itoa(MaxSheetCommentAuthors)+" were not read; their comments have no author", "author", "authors")
	CapLinks               = loss.NewCap("hyperlinks of a sheet past "+itoa(MaxLinks)+" were not read", "hyperlink", "hyperlinks")
	CapChoiceLists         = loss.NewCap("drop-down lists of a sheet past "+itoa(MaxChoiceLists)+" were not read", "list", "lists")
	CapChoiceRanges        = loss.NewCap("ranges of a sheet's drop-down lists past "+itoa(MaxChoiceRanges)+" were not read", "range", "ranges")
	CapDrawingParts        = loss.NewCap("drawing parts of a sheet past "+itoa(MaxDrawingParts)+" were not read (their charts, pictures and text boxes)", "part", "parts")
	CapDrawings            = loss.NewCap("drawing parts of a chart sheet past "+itoa(MaxDrawings)+" charts, pictures and text boxes were not read", "part", "parts")
	CapMerges              = loss.NewCap("merged ranges of a sheet past "+itoa(MaxMerges)+" were not read; their cells are given unmerged", "range", "ranges")
	CapMergesBelow         = loss.NewCap("merged ranges of a SpreadsheetML 2003 sheet that reach below their rows past "+itoa(MaxMergesBelow)+" open at once were not followed; a cell with no index under one is placed as if it were not there", "range", "ranges")
	CapChoices             = loss.NewCap("drop-down list entries past "+itoa(MaxChoices)+" in one list were not read", "entry", "entries")
	CapControls            = loss.NewCap("form controls of a sheet past "+itoa(MaxControls)+" were not read", "control", "controls")
	CapSections            = loss.NewCap("sections of a presentation past "+itoa(MaxSections)+" were not read", "section", "sections")
	CapChartTexts          = loss.NewCap("data labels and text boxes of a chart past "+itoa(MaxChartTexts)+" were not read", "text", "texts")
	CapValidationMessages  = loss.NewCap("validations with messages past "+itoa(MaxChoiceLists)+" on a sheet were not read", "validation", "validations")
	CapTableParts          = loss.NewCap("declared tables of a sheet past "+itoa(MaxTables)+" were not read; their cells are given as cells of the sheet", "table", "tables")
	CapFormula             = loss.NewCap("formulas longer than "+itoa(MaxFormula)+" bytes were cut there", "formula", "formulas")
	CapNames               = loss.NewCap("defined names past "+itoa(MaxNames)+" were not read", "name", "names")
	CapPivotCaches         = loss.NewCap("pivot caches past "+itoa(MaxPivotCaches)+" were not read", "cache", "caches")
	CapPivotFields         = loss.NewCap("fields of a pivot cache past "+itoa(MaxPivotFields)+" were not read", "field", "fields")
	CapPivotItems          = loss.NewCap("values of a pivot cache field past "+itoa(MaxPivotItems)+" were not read", "value", "values")
	CapCalculated          = loss.NewCap("calculated fields of a pivot cache past "+itoa(MaxCalculated)+" were not read", "formula", "formulas")
	CapExternalLinks       = loss.NewCap("links to other workbooks past "+itoa(MaxExternalLinks)+" were not read; formulas that use them are not read back", "link", "links")
	CapSheetRefs           = loss.NewCap("references of the workbook's formulas to other sheets past "+itoa(MaxSheetRefs)+" were not read; formulas that use them are not read back", "reference", "references")
	CapSharedFormulas      = loss.NewCap("shared formulas of a sheet past "+itoa(MaxSharedFormulas)+" were not kept; cells that use them give no formula", "formula", "formulas")
	CapCellStyles          = loss.NewCap("cell formats and fonts of the workbook past "+itoa(MaxCellStyles)+" were not read; cells that use them show their values unformatted", "format", "formats")
	CapNumberFormats       = loss.NewCap("number formats of the workbook past "+itoa(MaxNumberFormats)+" were not read; cells that use them show their values unformatted", "format", "formats")
	CapPivotTables         = loss.NewCap("pivot tables of a sheet past "+itoa(MaxPivotTables)+" were not read as tables; their cells are given as cells of the sheet", "table", "tables")
	CapExternalNames       = loss.NewCap("names of a linked workbook past "+itoa(MaxExternalNames)+" were not read; formulas that use them are not read back", "name", "names")
	CapExternalSheets      = loss.NewCap("sheets of a linked workbook past "+itoa(MaxExternalNames)+" were not read; formulas that use them are not read back", "sheet", "sheets")
	CapBookTables          = loss.NewCap("declared tables of the workbook past "+itoa(MaxBookTables)+" were not read; formulas that use them are not read back", "table", "tables")
	CapTableColumns        = loss.NewCap("columns of a declared table past "+itoa(MaxCols)+" were not read; formulas that use them are not read back", "column", "columns")
	// Shared.
	CapChartSeries   = loss.NewCap("chart series past "+itoa(MaxChartSeries)+" were not read", "series", "series")
	CapChartPoints   = loss.NewCap("chart points at an index past "+itoa(MaxChartPoints)+" were not read", "point", "points")
	CapChartLevels   = loss.NewCap("levels of chart categories past "+itoa(MaxChartLevels)+" were not read", "level", "levels")
	CapChartTitle    = loss.NewCap("chart and series titles longer than "+itoa(MaxChartTitle)+" bytes were cut there", "title", "titles")
	CapChartValues   = loss.NewCap("sets of values of a chart series past "+itoa(MaxChartValues)+" were not read", "set", "sets")
	CapChartTotal    = loss.NewCap("charts holding more than "+itoa(MaxChartTotal)+" points were cut there", "chart", "charts")
	CapChartAxes     = loss.NewCap("chart axes or plot types past "+itoa(MaxChartAxes)+" were not read", "axis", "axes")
	CapDiagramNodes  = loss.NewCap("SmartArt nodes past "+itoa(MaxDiagramNodes)+" were not read", "node", "nodes")
	CapDiagramLinks  = loss.NewCap("SmartArt connections past "+itoa(MaxDiagramLinks)+" were not read; nodes that only they place are not read", "connection", "connections")
	CapDiagramDepth  = loss.NewCap("SmartArt nodes deeper than "+itoa(MaxDiagramDepth)+" levels were not read", "node", "nodes")
	CapCustomXML     = loss.NewCap("custom XML parts past "+itoa(MaxCustomXML)+" were not read", "part", "parts")
	CapProjects      = loss.NewCap("VBA projects past "+itoa(MaxProjects)+" were not read", "project", "projects")
	CapProjectSize   = loss.NewCap("VBA projects larger than "+itoa(MaxProjectSize)+" bytes, or with more than "+itoa(cfb.MaxEntries)+" entries in their compound file or a stream over "+itoa(vba.MaxStream)+" bytes, were not read", "project", "projects")
	CapTrailing      = loss.NewCap("data after the end of the archive past its first "+itoa(MaxTrailing)+" bytes was not read", "byte", "bytes")
	CapModules       = loss.NewCap("VBA modules past "+itoa(MaxModules)+" were not read", "module", "modules")
	CapPropertyName  = loss.NewCap("custom property names longer than "+itoa(MaxPropertyName)+" bytes were cut there", "name", "names")
	CapAddress       = loss.NewCap("link addresses longer than "+itoa(MaxAddress)+" bytes were cut there", "address", "addresses")
	CapName          = loss.NewCap("names and labels longer than "+itoa(MaxName)+" bytes (authors, names of sheets, shapes, tables, files and defined names, cell values) were cut there", "name", "names")
	CapParaID        = loss.NewCap("paragraph identifiers longer than 32 bytes were not kept", "identifier", "identifiers")
	CapPropertyValue = loss.NewCap("document property values longer than "+itoa(MaxPropertyValue)+" bytes were cut there", "value", "values")
	CapCustomProps   = loss.NewCap("custom document properties past "+itoa(MaxCustomProps)+" were not read", "property", "properties")
	CapObjects       = loss.NewCap("embedded objects past "+itoa(MaxObjects)+" were not listed", "object", "objects")
)

func itoa(n int) string { return strconv.Itoa(n) }

// The bounds, where the code that keeps to them and the messages above
// both need them.
const (
	MaxFieldCode           = 1 << 16
	MaxFieldDepth          = 64
	MaxNesting             = 64
	MaxMathDepth           = omml.MaxDepth
	MaxListLabel           = 64
	MaxNoteSections        = 1 << 16
	MaxVariables           = 1 << 14
	MaxSlides              = 1 << 16
	MaxTableColumns        = 1 << 14
	MaxCommentDepth        = 64
	MaxCommentAuthors      = 1 << 16
	MaxPlaceholders        = 256
	MaxGroupDepth          = xmlscan.DefaultMaxDepth
	MaxShapes              = 1 << 18
	MaxShapeDepth          = 64
	MaxShapeRows           = 1 << 14
	MaxShapeText           = 1 << 18
	MaxBackPages           = 16
	MaxRecordsets          = 1 << 10
	MaxRecordColumns       = 1 << 14
	MaxSheets              = 1 << 16
	MaxRows                = 1 << 20
	MaxCols                = 1 << 14
	MaxComments            = 1 << 18
	MaxSheetCommentAuthors = 1 << 12
	MaxLinks               = 1 << 18
	MaxChoiceLists         = 1 << 14
	MaxChoiceRanges        = 1 << 18
	MaxDrawingParts        = 16
	MaxDrawings            = 1 << 16
	MaxMerges              = 1 << 18
	MaxMergesBelow         = 1 << 12
	MaxChoices             = 1 << 10
	MaxControls            = 1 << 12
	MaxSections            = 1 << 12
	MaxChartTexts          = 1 << 12
	MaxRichValues          = 1 << 20
	MaxTables              = 1 << 12
	MaxFormula             = 32 << 10
	MaxNames               = 1 << 14
	MaxPivotCaches         = 1 << 10
	MaxPivotFields         = 1 << 14
	MaxPivotItems          = 1 << 20
	MaxCalculated          = 1 << 12
	MaxExternalLinks       = 1 << 16
	MaxExternalNames       = 1 << 16
	MaxBookTables          = 1 << 16
	MaxSheetRefs           = 1 << 16
	MaxSharedFormulas      = 1 << 20
	MaxCellStyles          = 1 << 17
	MaxNumberFormats       = 1 << 13
	MaxPivotTables         = 1 << 10
	MaxChartSeries         = 1 << 10
	MaxChartPoints         = 1 << 20
	MaxChartLevels         = 16
	MaxChartTitle          = 4096
	MaxChartAxes           = 16
	MaxChartValues         = 8
	MaxChartTotal          = 1 << 21
	MaxDiagramNodes        = 1 << 16
	MaxDiagramLinks        = 1 << 17
	MaxDiagramDepth        = 64
	MaxCustomXML           = 1 << 10
	MaxProjects            = 16
	MaxProjectSize         = 1 << 28
	MaxTrailing            = opc.MaxTrailing
	MaxModules             = 1 << 12
	MaxPropertyName        = clean.MaxLabel
	MaxPropertyValue       = 64 << 10
	MaxCustomProps         = 256
	// MaxObjects is how many embedded files a document lists, over all
	// its parts, as go-fast-msbin, go-fast-rtf, go-fast-odf and
	// go-fast-pdf list no more.
	MaxObjects = 1 << 12
	MaxAddress = clean.MaxAddress
	MaxName    = clean.MaxLabel
)

// Cuts is what a package counts of the names and addresses it cut.
type Cuts interface {
	CutTargets() int64
	CutNames() (n, bytes int64)
}

// Package is the warnings about what fixed bounds cut of what the package
// itself holds, for the document: the addresses its relationships give
// links, and the names of its parts put in the output.
func Package(p Cuts) []gofastcore.Warning {
	var l loss.Lost
	l.Add(CapAddress, p.CutTargets())
	n, bytes := p.CutNames()
	l.AddCut(CapName, n, bytes)
	return l.Warnings()
}

// The nouns of the warning that parts could not be read to their end.
const (
	DamagedOne  = "part could not be read to its end"
	DamagedMany = "parts could not be read to their end"
)
