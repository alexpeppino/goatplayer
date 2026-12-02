package main

import (
	"fmt"
	"goatplayer/internal/K"
	a "goatplayer/internal/K/args"
	af "goatplayer/internal/audiofiles"
	cl "goatplayer/internal/commandline"
	lr "goatplayer/internal/linereader"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"slices"
	"strings"
)

type eListMode uint16

const (
	ZeroMode eListMode = iota
	SliceOfStrings
	Audiofiles
)

type GSelectionlist struct {
	Goat
	listMode       eListMode
	sliceOfStrings []string
	fieldName      string
}

func NewSelectionlist(name string) *GSelectionlist {
	this := &GSelectionlist{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.setCommands()
	return this
}

func (this *GSelectionlist) terminate() {}

func (this *GSelectionlist) execCommandLine() {
	this.printWindow()
}

func (this *GSelectionlist) ArgName() {
	trace.Printf("ArgName: %s", lr.Cfg_ArgName)
	switch lr.Cfg_ArgName {
	case a.ARTIST:
		this.filterByArgNameAndPattern_print("")
	case a.ALBUM:
		trace.Printf("album")
	}
}

func (this *GSelectionlist) prepare(reset bool) {}

// filterByAny returns an empty string if none is selected. Returns the field name too.
func (this *GSelectionlist) filterByAny(pattern string) {
	trace.Printf("selection list: filter by any")
	var presentArtists []string
	var mpPresentArtists = make(map[string]uint16)
	var presentAlbums []string
	var mpPresentAlbums = make(map[string]uint16)
	var presentComposers []string
	var mpPresentComposers = make(map[string]uint16)
	// var presentTitles []string
	var mpPresentTitles = make(map[string][]uint16)
	var dbIndexesTitle af.TDbIndexes

	// filter all field values
	for _, dbIndex := range cl.Line.DbIndexes.Sl {
		audiof := &af.Sl[dbIndex]
		mpPresentArtists[audiof.Artist]++
		mpPresentAlbums[audiof.Album]++
		mpPresentComposers[audiof.Composer]++
		if strings.Contains(strings.ToLower(audiof.Title), strings.ToLower(pattern)) {
			mpPresentTitles[audiof.Title] = append(mpPresentTitles[audiof.Title], uint16(dbIndex))
		}
	}

	// sort the values for each field
	for artist := range mpPresentArtists {
		if pattern == "" || strings.Contains(strings.ToLower(artist), strings.ToLower(pattern)) {
			presentArtists = append(presentArtists, artist)
		}
	}
	slices.Sort(presentArtists)
	//
	for album := range mpPresentAlbums {
		if pattern == "" || strings.Contains(strings.ToLower(album), strings.ToLower(pattern)) {
			presentAlbums = append(presentAlbums, album)
		}
	}
	slices.Sort(presentAlbums)
	//
	for composer := range mpPresentComposers {
		if pattern == "" || strings.Contains(strings.ToLower(composer), strings.ToLower(pattern)) {
			presentComposers = append(presentComposers, composer)
		}
	}
	slices.Sort(presentComposers)
	//
	// for title := range mpPresentTitles {
	// 	if pattern == "" || strings.Contains(strings.ToLower(title), strings.ToLower(pattern)) {
	// 		presentTitles = append(presentTitles, title)
	// 	}
	// }
	// slices.Sort(presentTitles)

	//! not used
	for _, dbIndex := range cl.Line.DbIndexes.Sl {
		audiof := &af.Sl[dbIndex]
		if strings.Contains(audiof.Title, pattern) {
			dbIndexesTitle.AppendIndex(uint16(dbIndex))
		}
	}

	// reset the window
	var iLine uint16
	selectionGoat.keys.Sl = nil
	selectionGoat.keys.SelectedI = 0
	selectionGoat.window.Lines.Sl = nil
	selectionGoat.window.Lines.SelectedI = 0
	selectionGoat.keys.ActiveI = K.UNSET

	// add first empty line
	selectionGoat.keys.Append(&table.TKey{LineI: iLine})
	selectionGoat.window.Lines.Append(&table.TLine{
		Normal:   this.window.GetBorderedText("(none)", stylist.Normal),
		Selected: this.window.GetBorderedText("(none)", stylist.NormalSel),
		KeyI:     iLine})
	iLine++

	// add lines for each field
	var fieldValue string
	//
	for _, fieldValue = range presentArtists {
		selectionGoat.keys.Append(&table.TKey{Value: fieldValue, LineI: iLine})
		selectionGoat.window.Lines.Append(&table.TLine{
			Text:           fieldValue,
			Normal:         this.window.GetBorderedText("artist:   "+fieldValue, stylist.Normal),
			Selected:       this.window.GetBorderedText("artist:   "+fieldValue, stylist.NormalSel),
			SelectedActive: a.ARTIST,
			KeyI:           iLine})
		iLine++
	}
	//
	for _, fieldValue = range presentAlbums {
		selectionGoat.keys.Append(&table.TKey{Value: fieldValue, LineI: iLine})
		selectionGoat.window.Lines.Append(&table.TLine{
			Text:           fieldValue,
			Normal:         this.window.GetBorderedText("album:    "+fieldValue, stylist.Normal),
			Selected:       this.window.GetBorderedText("album:    "+fieldValue, stylist.NormalSel),
			SelectedActive: a.ALBUM,
			KeyI:           iLine})
		iLine++
	}
	//
	for _, fieldValue = range presentComposers {
		selectionGoat.keys.Append(&table.TKey{Value: fieldValue, LineI: iLine})
		selectionGoat.window.Lines.Append(&table.TLine{
			Text:           fieldValue,
			Normal:         this.window.GetBorderedText("composer: "+fieldValue, stylist.Normal),
			Selected:       this.window.GetBorderedText("composer: "+fieldValue, stylist.NormalSel),
			SelectedActive: a.COMPOSER,
			KeyI:           iLine})
		iLine++
	}
	//
	for titleValue, sl := range mpPresentTitles {
		var s1 string
		if len(sl) == 1 {
			s1 = fmt.Sprintf("%s  (%s)", titleValue, af.Sl[sl[0]].Artist)
		} else {
			s1 = fmt.Sprintf("%s  {%d}", titleValue, len(sl))
		}
		selectionGoat.keys.Append(&table.TKey{Value: titleValue, LineI: iLine})
		selectionGoat.window.Lines.Append(&table.TLine{
			Text:           titleValue,
			Normal:         this.window.GetBorderedText("title:    "+s1, stylist.Normal),
			Selected:       this.window.GetBorderedText("title:    "+s1, stylist.NormalSel),
			SelectedActive: a.TITLE,
			KeyI:           iLine})
		iLine++
	}

	selectionGoat.printWindow()
}

// filterByArgNameAndPattern_print, pattern can be empty (no filter).
// This is intended to use a refined list of db indexes. For every arg the index is refined.
func (this *GSelectionlist) filterByArgNameAndPattern_print(pattern string) {
	if lr.Cfg_ArgName == a.ANY {
		this.filterByAny(pattern)
		return
	}
	trace.Printf("selection list: filter by arg name")
	var presentArtists []string
	var mpPresentArtists = make(map[string]uint16)
	getFieldValue, ok := af.MpGetByField[lr.Cfg_ArgName]
	if !ok {
		return
	}

	for _, dbIndex := range cl.Line.DbIndexes.Sl {
		audiof := &af.Sl[dbIndex]
		mpPresentArtists[getFieldValue(audiof)]++
	}
	for artist := range mpPresentArtists {
		if pattern == "" || strings.Contains(strings.ToLower(artist), strings.ToLower(pattern)) {
			presentArtists = append(presentArtists, artist)
		}
	}
	slices.Sort(presentArtists)

	var iLine uint16
	selectionGoat.keys.Sl = nil
	selectionGoat.keys.SelectedI = 0
	selectionGoat.window.Lines.Sl = nil
	selectionGoat.window.Lines.SelectedI = 0
	selectionGoat.keys.ActiveI = K.UNSET

	// add first empty line
	selectionGoat.keys.Append(&table.TKey{LineI: iLine})
	selectionGoat.window.Lines.Append(&table.TLine{
		Normal:   this.window.GetBorderedText("(none)", stylist.Normal),
		Selected: this.window.GetBorderedText("(none)", stylist.NormalSel),
		KeyI:     iLine})
	iLine++

	for _, artist := range presentArtists {
		selectionGoat.keys.Append(&table.TKey{Value: artist, LineI: iLine})
		selectionGoat.window.Lines.Append(&table.TLine{
			Text:     artist,
			Normal:   this.window.GetBorderedText(" "+artist, stylist.Normal),
			Selected: this.window.GetBorderedText(" "+artist, stylist.NormalSel),
			KeyI:     iLine})
		iLine++
	}
	selectionGoat.name = "select " + lr.Cfg_ArgName
	selectionGoat.printWindow()
}

// Enter returns the string for the selected key.
func (this *GSelectionlist) Enter() (string, string) {
	trace.Printf("selection list, enter")
	if this.keys.Len() > 0 {
		return this.keys.GetSelected().Value, this.window.Lines.GetSelected().SelectedActive
	} else {
		return "", ""
	}
}

func (this *GSelectionlist) NewPattern(pattern string) {
	trace.Printf("selection list: new pattern is '%s'", pattern)
	switch this.listMode {
	case Audiofiles:
		trace.Printf("- list mode is audiofiles, arg name '%s', filter db indexes", lr.Cfg_ArgName)
		this.filterByArgNameAndPattern_print(pattern)
	case SliceOfStrings:
		var filteredSlice []string
		trace.Printf("- list mode is string-slice, filter slice with pattern")
		for _, s := range this.sliceOfStrings {
			if strings.HasPrefix(s, pattern) {
				filteredSlice = append(filteredSlice, s)
			}
		}
		this.PrepareWithStrings(filteredSlice)
	}
}

// NewListWithAudiofiles starts a selection with audiofiles.
func (this *GSelectionlist) NewListWithAudiofiles() {
	trace.Printf("selection list, new list with audiofiles")
	this.listMode = Audiofiles
	this.window.FirstLineI = 0
	activeGoat = &this.Goat
}

// NewListWithStrings starts a selection with a slice of strings.
func (this *GSelectionlist) NewListWithStrings(sl []string, title string) {
	trace.Printf("selection list, new list with strings")
	this.sliceOfStrings = sl
	this.listMode = SliceOfStrings
	this.window.FirstLineI = 0
	this.name = title
	this.PrepareWithStrings(sl)
	activeGoat = &this.Goat
}

func (this *GSelectionlist) IsListWithStrings() bool {
	return this.listMode == SliceOfStrings
}

func (this *GSelectionlist) IsListWithAudiofiles() bool {
	return this.listMode == Audiofiles
}

func (this *GSelectionlist) ResetListmode() {
	trace.Printf("selection list, reset list mode")
	this.listMode = ZeroMode
}

func (this *GSelectionlist) setCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ARROW_UP, Desc: "select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.PAGE_DOWN, Desc: "page down", Func: this.NextPage},
	)
}

// FilterByField filters its dbIndexes slice according to a command line argument.
// func (this *GSelectionlist) FilterByField(argName, argValue string) {
// 	var tmpDbIndexes af.GDbIndexes
// 	trace.Print("filter by field, arg name is '%s', value is '%s'", argName, argValue)
// 	getFieldValue := af.MpGetByField[argName]
// 	trace.Print("len of db indexes is %d", len(this.dbIndexes.Sl))
// 	tmpDbIndexes.CopyFrom(&this.dbIndexes)
// 	trace.Print("len of tmp db indexes is %d", len(tmpDbIndexes.Sl))
// 	this.dbIndexes.Sl = nil
// 	for _, dbIndex := range tmpDbIndexes.Sl {
// 		audiof := &af.Sl[dbIndex]
// 		// if strings.Contains(strings.ToLower(getFieldValue(audiof)), strings.ToLower(argValue)) {
// 		if cliargs.ArgContains(getFieldValue(audiof), argName) {
// 			this.dbIndexes.AppendIndex(dbIndex)
// 		}
// 	}
// 	trace.Print("len of db indexes is %d", len(this.dbIndexes.Sl))
// }
