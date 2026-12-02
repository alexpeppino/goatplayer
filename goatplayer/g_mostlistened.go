package main

import (
	"fmt"
	"goatplayer/internal/K"
	a "goatplayer/internal/K/args"
	"goatplayer/internal/audiofiles"
	af "goatplayer/internal/audiofiles"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/linereader/history"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os/exec"
	"sort"
)

type GMostlistened struct {
	Goat
	Lists struct {
		Artists   map[string]*TListenedItem
		Albums    map[string]*TListenedItem
		Composers map[string]*TListenedItem
		Filenames map[string]*TListenedItem
	}
}

type TListenedItem struct {
	name  string
	count uint16
	st    string
}

func newMostlistenedGoat(name string) *GMostlistened {
	this := &GMostlistened{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader("Most listened")
	return this
}

func (this *GMostlistened) incr(dbIndex uint16) {
	audiof := af.GetAudiof(dbIndex)
	audiof.Count++
}

func (this *GMostlistened) terminate() {
}

// openContext calls the openContext goat for the selected line.
func (this *GMostlistened) openContext() {
}

func (this *GMostlistened) close() {
	playerGoat.setActiveAndPrint()
}

// prepare
func (this *GMostlistened) prepare(reset bool) {
	var (
		title          string
		audiof         *af.TAudiofile
		countItemLines uint16
		counter        uint16
		sortedItems    []TListenedItem
		segments       []stylist.TSegment
	)
	this.resetData()
	if reset {
		this.resetIndexes()
	}
	this.header = view.MakeHeader(this.capitalizedName)

	addFolderLine := func(text string) {
		normalLine := view.GetBorderedText(" "+text, stylist.FolderBoldItalic)
		this.window.Lines.Append(&table.TLine{Text: text, Normal: normalLine, KeyI: K.UNSET, IsFolder: true})
		this.window.Lines.Counter++
	}

	addItemLine := func(centralSegment, centralSegmentSel string, count uint16) {
		countItemLines++

		// Append line
		var iKey uint16
		iKey = this.keys.Counter

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: utils.Uint2str(counter+1) + "  ", Style: stylist.NormalLightRight, Width: 5},
			stylist.TSegment{Text: centralSegment},
			stylist.TSegment{Text: utils.Uint2str(count) + " ", Style: stylist.Timing, Width: 6})
		textNormal := stylist.EchoSliceColumns(&segments, true)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: utils.Uint2str(counter+1) + "  ", Style: stylist.NormalLightSelRight, Width: 5},
			stylist.TSegment{Text: centralSegmentSel},
			stylist.TSegment{Text: utils.Uint2str(count) + " ", Style: stylist.TimingSel, Width: 6})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.window.Lines.Append(&table.TLine{
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: title,
			KeyI:           iKey})

		// Append key
		this.keys.Append(&table.TKey{Value: centralSegment, LineI: this.window.Lines.Counter})
		this.keys.Counter++
		this.window.Lines.Counter++
	}

	sortList := func(list *map[string]*TListenedItem) {
		sortedItems = nil
		for _, item := range *list {
			if item.count > 0 {
				sortedItems = append(sortedItems, *item)
			}
		}
		sort.Slice(sortedItems, func(i int, j int) bool {
			return sortedItems[i].count > sortedItems[j].count
		})
	}

	this.Lists.Artists = make(map[string]*TListenedItem)
	this.Lists.Albums = make(map[string]*TListenedItem)
	this.Lists.Filenames = make(map[string]*TListenedItem)
	this.Lists.Composers = make(map[string]*TListenedItem)

	var item *TListenedItem

	for i := range len(af.Sl) {
		audiof = &af.Sl[i]
		if audiof.Count > 0 {

			item = this.Lists.Artists[audiof.Artist]
			if item == nil {
				item = new(TListenedItem{name: audiof.Artist})
				this.Lists.Artists[audiof.Artist] = item
			}
			item.count += audiof.Count

			if audiof.Genre == "Classical" {
				item = this.Lists.Composers[audiof.Composer]
				if item == nil {
					item = new(TListenedItem{name: audiof.Composer})
					this.Lists.Composers[audiof.Composer] = item
				}
				item.count += audiof.Count
			}

			this.Lists.Filenames[audiof.Filename] = new(TListenedItem{name: audiof.Title, st: audiof.Artist, count: audiof.Count})

			item = this.Lists.Albums[audiof.Album]
			if item == nil {
				item = new(TListenedItem{name: audiof.Album, st: audiof.Artist})
				this.Lists.Albums[audiof.Album] = item
			}
			item.count += audiof.Count
		}
	}

	remainingCols := sd.TermSize.ColsN - 13

	addFolderLine("Artists")
	sortList(&this.Lists.Artists)
	counter = 0
	for _, sortedItem := range sortedItems {

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.Normal})
		st1 := stylist.EchoSliceUntilWidth(&segments, remainingCols)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.NormalSel})
		st2 := stylist.EchoSliceUntilWidth(&segments, remainingCols)

		addItemLine(st1, st2, sortedItem.count)
		counter++
		if counter == 10 {
			break
		}
	}

	addFolderLine("Titles")
	sortList(&this.Lists.Filenames)
	counter = 0
	for _, sortedItem := range sortedItems {

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.Normal},
			stylist.TSegment{Text: " · " + sortedItem.st, Style: stylist.FolderItalic})
		st1 := stylist.EchoSliceUntilWidth(&segments, remainingCols)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.NormalSel},
			stylist.TSegment{Text: " · " + sortedItem.st, Style: stylist.FolderItalicSel})
		st2 := stylist.EchoSliceUntilWidth(&segments, remainingCols)

		addItemLine(st1, st2, sortedItem.count)
		counter++
		if counter == 10 {
			break
		}
	}

	addFolderLine("Albums")
	sortList(&this.Lists.Albums)
	counter = 0
	for _, sortedItem := range sortedItems {

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.Normal},
			stylist.TSegment{Text: " · " + sortedItem.st, Style: stylist.FolderItalic})
		st1 := stylist.EchoSliceUntilWidth(&segments, remainingCols)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.NormalSel},
			stylist.TSegment{Text: " · " + sortedItem.st, Style: stylist.FolderItalicSel})
		st2 := stylist.EchoSliceUntilWidth(&segments, remainingCols)

		addItemLine(st1, st2, sortedItem.count)

		counter++
		if counter == 10 {
			break
		}
	}

	addFolderLine("Composers (Classical)")
	sortList(&this.Lists.Composers)
	counter = 0
	for _, sortedItem := range sortedItems {

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.Normal})
		st1 := stylist.EchoSliceUntilWidth(&segments, remainingCols)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: sortedItem.name, Style: stylist.NormalSel})
		st2 := stylist.EchoSliceUntilWidth(&segments, remainingCols)

		addItemLine(st1, st2, sortedItem.count)
		counter++
		if counter == 10 {
			break
		}
	}
}

func (this *GMostlistened) execCommandLine() {}

func (this *GMostlistened) resetAllCounters() {
	for i := range len(af.Sl) {
		audiof := &af.Sl[i]
		audiof.Count = 0
	}
}

func (this *GMostlistened) execSelected() {
	trace.Println(this.t, "exec selected %d", this.keys.SelectedI)
	open := K.CHAR_OPEN_PRECISE
	close := K.CHAR_CLOSE_PRECISE
	var line, fieldName string
	switch this.keys.SelectedI {
	case 0:
		playerGoat.playSelected()
		playerGoat.Goat.setActiveAndPrint()
		return
	case 1:
		fieldName = a.ARTIST
	case 2:
		fieldName = a.ALBUM
	case 3:
		fieldName = a.GENRE
	case 4:
		fieldName = a.YEAR
	case 5:
		fieldName = a.COMPOSER
	case 10:
		trace.Println("file path")
		go func() { exec.Command("nautilus", this.keys.GetSelected().Value).Run() }()
		return
	case 11:
		trace.Println("file path")
		go func() { exec.Command("nautilus", audiofiles.GetAudiof(this.keys.GetSelected().DbIndex).Filename).Run() }()
		return
	default:
		return
	}
	// play query
	line = fmt.Sprintf("play %s=%s%s%s", fieldName, open, this.keys.GetSelected().Value, close)
	cl.Line.Start()
	cl.Line.ParseAll(line)
	history.Append(history.TItem{Text: line})
	history.Cfg.SaveConfig()
	cl.Line.Filter()
	inputMode = CommandMode
	activeGoat = &playerGoat.Goat
	doReadCommand = false
}

func (this *GMostlistened) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ENTER, Desc: "Play selected", Func: this.execSelected},
		typedef.TCommand{Key: "d", Desc: "Reset all counters", Func: this.resetAllCounters},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
	)
}
