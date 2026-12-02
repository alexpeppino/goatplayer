package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/K/args"
	a "goatplayer/internal/K/args"
	"goatplayer/internal/audiofiles"
	af "goatplayer/internal/audiofiles"
	"goatplayer/internal/commandline"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/kidlists"
	"goatplayer/internal/linereader"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/settinger"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/dura"
	"goatplayer/internal/small/incr"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"math/rand"
)

type GBrowser struct {
	Goat
	isEmpty      bool
	totDuration  uint32
	precDuration uint32
	dbIndexes    af.TDbIndexes
	kidlines     []*kidlists.TKidParameters
	// kidlistname is empty when not in edit mode
	kidlistname            string
	strDuration            string
	cfg                    TBrowserConfig
	playingBoardHasStarted bool
	loopA                  string
	loopB                  string
}

type TBrowserConfig struct {
	delay             uint16
	speed             *incr.TIncr
	headerSecondPart  string
	startPos          uint16
	forceFoldedView   bool
	forceUnfoldedView bool
}

func NewPlayerGoat(name string) *GBrowser {
	this := &GBrowser{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	sd.PlayerKeys = &this.keys // share it
	this.cfg.delay = 400
	this.cfg.speed = incr.NewIncr(100, 20, 200, true)
	return this
}

func (this *GBrowser) terminate() {}

func (this *GBrowser) execCommandLine() {
	// fmt.Println(g.Name)
	// nRows, nCols := Communicator.TermSize()
	// fmt.Println(nRows, nCols)
	// fmt.Println(cl)
	cl.DumpAllArgs()
	this.cfg.headerSecondPart, _ = commandline.Line.ColorizeText(cl.Line.Text, sd.TermSize.ColsN, 1)
	// redrawPlaying = true

	this.keys.SelectedI = 0

	var (
		load bool
	)
	cl.PlayCommandLine = cl.Line.Text
	this.kidlistname = ""
	this.kidlines = nil

	if len(cl.Line.Args) == 0 {
		load = false
	} else {
		this.keys.ResetData()
		this.keys.ResetIndexes()
		this.dbIndexes.ClearSlice()
		this.totDuration = 0
		this.precDuration = 0
		load = true
	}

	// Args
	if ok, arg := cl.IsArg(a.DELAY); ok {
		this.cfg.delay = utils.Str2uint(arg.Value)
	} else {
		this.cfg.delay = 400
	}

	if ok, arg := cl.IsArg(a.SPEED); ok {
		this.cfg.speed.SetValueByStr(arg.Value)
	} else {
		// this.cfg.speed.SetNormalValue()
	}

	if ok, arg := cl.IsArg(a.SECONDS); ok {
		secsArg = arg.Value
	} else {
		secsArg = ""
	}

	if ok, arg := cl.IsArg(a.POS); ok && load {
		pos = utils.Str2uint(arg.Value) - 1
	} else {
		pos = 0
	}

	cl.Line.Filter() //! has been already done
	this.dbIndexes.CopyFrom(&cl.Line.DbIndexes)

	// Sort the indexes
	// if cl.ArgContains("year", "sort") {
	// 	// fmt.Println("Sorting list by year...")
	// 	Play.dbIndexes.SortSlice(af.MakeSortFunc_YeArAlTr(&Play.dbIndexes))
	// }

	if cl.IsSet(args.COMPOSER) {
		this.dbIndexes.SortSlice(af.MakeSortFunc_CoAlTrTi(&this.dbIndexes))
	}

	if cl.IsSet(args.SHUFFLE) {
		trace.Printf("shuffle the playlist")
		rand.Shuffle(len(this.dbIndexes.Sl), func(i, j int) {
			this.dbIndexes.Sl[i], this.dbIndexes.Sl[j] = this.dbIndexes.Sl[j], this.dbIndexes.Sl[i]
		})
	}

	if cl.IsSet(args.UNFOLDED) {
		this.cfg.forceUnfoldedView = true
	} else {
		this.cfg.forceUnfoldedView = false
	}

	if cl.IsSet(args.FOLDED) {
		this.cfg.forceFoldedView = true
	} else {
		this.cfg.forceFoldedView = false
	}

	// If list is empty
	if len(this.dbIndexes.Sl) == 0 {
		flashMessage("The list is empty")
		return
	}

	updateSettingsLine()
	printSettingsLine()
	this.prepare(true)
	this.printWindow()

	if this.isThePlayer() {
		this.playListAtSelected()
	}
}

/**

 0		2>>
 1		0
<2>		1
 3		3<<
 4		4


*/

func (this *GBrowser) addToFavorites() {
	activeIndex := this.keys.GetActive().DbIndex
	fav.AppendIndex(activeIndex)
	title := af.Sl[activeIndex].Title
	message := fmt.Sprintf("%s added to favorites (%d)", title, len(fav.Sl))
	flashTimingMessage(&message)
}

func (this *GBrowser) showProperties() {
	propertiesGoat.preparex(this.keys.GetSelected().DbIndex, true)
	propertiesGoat.setActiveAndPrint()
}

func (this *GBrowser) showPlayer() {
	if this != playerGoat {
		playerGoat.setActiveAndPrint()
	}
}

func (this *GBrowser) showView() {
	if this != browserGoat {
		browserGoat.setActiveAndPrint()
	}
}

func (this *GBrowser) showEqualizer32() {
	equalizerGoat.prepare(true)
	equalizerGoat.setActiveAndPrint()
}

func (this *GBrowser) showLists() {
	listGoat.prepare(true)
	listGoat.setActiveAndPrint()
}

func (this *GBrowser) showHistory() {
	historyGoat.prepare(true)
	historyGoat.setActiveAndPrint()
}

func (this *GBrowser) showSettings() {
	settingsGoat.prepare(true)
	settingsGoat.setActiveAndPrint()
}

func (this *GBrowser) showMpcommands() {
	mpcommandsGoat.prepare(true)
	mpcommandsGoat.setActiveAndPrint()
}

func (this *GBrowser) showMostlistened() {
	mostlistenedGoat.prepare(true)
	mostlistenedGoat.setActiveAndPrint()
}

func (this *GBrowser) pause() {
	mediaplayer.CyclePause()
	message := "Pause / unpause"
	flashTimingMessage(&message)
}

func (this *GBrowser) mute() {
	mediaplayer.CycleMute()
	message := "Mute / unmute"
	flashTimingMessage(&message)
}

func (this *GBrowser) selectActive() {
	this.keys.SelectedI = this.keys.ActiveI
	playerGoat.window.FirstLineI = this.keys.GetSelected().LineI
	this.printIfActive()
}

func (this *GBrowser) SelectNext() {
	var i uint16
	if this.keys.SelectedI < this.keys.Len()-1 {
		i = this.keys.SelectedI + 1
	} else {
		i = 0
		this.window.FirstLineI = 0
	}
	this.SelectKeyAndLine(i)

	// adjust first line
	l1 := this.keys.GetSelected().LineI - this.window.FirstLineI
	l2 := (sd.Rows.Player - 2) - (sd.Rows.Window + 1)
	trace.Printf("%d,  %d  (%d %d)", l1, l2, this.keys.GetSelected().LineI, this.window.FirstLineI)
	if l1 > l2 {
		trace.Printf("out")
		this.window.FirstLineI = this.keys.GetSelected().LineI - l2
	}
	this.printIfActive()
}

func (this *GBrowser) SelectPrev() {
	var i uint16
	if this.keys.SelectedI > 0 {
		i = this.keys.SelectedI - 1
	} else {
		i = this.keys.Len() - 1
		windowHeight := (sd.Rows.Player - 2) - (sd.Rows.Window + 1)
		linesN := this.window.Lines.Len()
		if linesN < windowHeight {
			this.window.FirstLineI = this.keys.Sl[i].LineI - linesN + 1
		} else {
			this.window.FirstLineI = this.keys.Sl[i].LineI - windowHeight
		}
	}
	this.SelectKeyAndLine(i)

	// adjust first line
	l1 := int(this.keys.GetSelected().LineI) - int(this.window.FirstLineI)
	trace.Printf("%d  (%d %d)", l1, this.keys.GetSelected().LineI, this.window.FirstLineI)
	if l1 < 0 {
		trace.Printf("out")
		this.window.FirstLineI = this.keys.GetSelected().LineI
	}
	this.printIfActive()
}

func (this *GBrowser) SelectKeyAndLine(iKey uint16) {
	this.keys.Select(iKey)
	var iSelectedLine uint16
	if this.window.IsFolded {
		if key := this.keys.Get(iKey); key != nil {
			iSelectedLine = key.LineI
		}
	} else {
		iSelectedLine = iKey
	}
	this.window.Lines.Select(iSelectedLine)
	trace.Printf("player goat, selected indexes: key is %d, line is %d", iKey, iSelectedLine)
}

func (this *Goat) resetData() {
	this.keys.ResetData()
	this.window.Lines.ResetData()
	this.keys.Counter = 0
	this.window.Lines.Counter = 0
}

func (this *Goat) resetIndexes() {
	this.keys.ResetIndexes()
	this.window.Lines.ResetIndexes()
}

func (this *GBrowser) prepareFolded() {
	var (
		title          string
		audiof         *af.TAudiofile
		countItemLines uint16
	)

	addFolderLine := func(text string) {
		normalLine := view.GetBorderedText(text, stylist.FolderBoldItalic)
		this.window.Lines.Append(&table.TLine{Text: text, Normal: normalLine, KeyI: K.UNSET, IsFolder: true})
		this.window.Lines.Counter++
	}

	addItemLine := func(audiof *af.TAudiofile) {
		countItemLines++
		if audiof.Title == K.UNKNOWN_TITLE {
			title = "[file] " + audiof.File
		} else {
			title = audiof.Title
		}
		du := audiof.Duration
		this.totDuration += du

		// Append line
		var iKey uint16
		iKey = this.keys.Counter
		var pos string
		if audiof.TrackI == 0 {
			pos = ""
		} else {
			pos = utils.Uint2str(audiof.TrackI)
		}

		// text := fmt.Sprintf("  %2s · %-60s %s %3d", pos, title, dura.FormatSeconds(audiof.Duration/100, 3), countItemLines)

		duStr := dura.FormatSeconds(audiof.Duration/100, 3)
		var segments []stylist.TSegment
		segments = append(segments,
			stylist.TSegment{Text: pos + "  ", Style: stylist.NormalLightRight, Width: 5},
			stylist.TSegment{Text: title, Style: stylist.Normal, Width: sd.TermSize.ColsN - 20},
			stylist.TSegment{Text: duStr, Style: stylist.Timing, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(countItemLines) + " ", Style: stylist.NormalLightRight, Width: 5})
		textNormal := stylist.EchoSliceColumns(&segments, true)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: pos + "  ", Style: stylist.NormalLightSelRight, Width: 5},
			stylist.TSegment{Text: title, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 20},
			stylist.TSegment{Text: duStr, Style: stylist.TimingSel, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(countItemLines) + " ", Style: stylist.NormalLightSelRight, Width: 5})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.window.Lines.Append(&table.TLine{
			Text:           audiof.Title,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: title,
			KeyI:           iKey})

		// Append key
		this.keys.Append(&table.TKey{Value: audiof.Filename, LineI: this.window.Lines.Counter, DbIndex: audiof.DbIndex, IsActive: false})

		this.keys.Counter++
		this.window.Lines.Counter++
	}

	var oldArtist, oldComposer, oldAlbum string
	var newAlbum bool

	for _, i := range this.dbIndexes.Sl {
		audiof = &af.Sl[i]
		if audiof.Album != oldAlbum {
			newAlbum = true
		}
		if cl.IsSet(a.COMPOSER) {
			if audiof.Composer != oldComposer || newAlbum {
				addFolderLine(fmt.Sprintf(" %s • %s • %s, %s", audiof.Composer, audiof.Album, audiof.Artist, audiof.Year))
			}
		} else {
			if audiof.Artist != oldArtist || newAlbum {
				addFolderLine(fmt.Sprintf(" %s • %s • %s", audiof.Artist, audiof.Album, audiof.Year))
			}
		}
		oldAlbum, oldComposer, oldArtist = audiof.Album, audiof.Composer, audiof.Artist
		newAlbum = false
		addItemLine(audiof) //this.filenames = append(this.filenames, t__FoldedFilename{audiof.Filename, i})
	}
}

func (this *GBrowser) prepareUnfolded() {
	var (
		title          string
		audiof         *af.TAudiofile
		countItemLines uint16
	)

	addItemLine := func(audiof *af.TAudiofile) {
		countItemLines++
		if audiof.Title == K.UNKNOWN_TITLE {
			title = "[file] " + audiof.File
		} else {
			title = audiof.Title
		}
		du := audiof.Duration
		this.totDuration += du

		// Append line
		var iKey uint16
		iKey = this.keys.Counter

		duStr := dura.FormatSeconds(audiof.Duration/100, 3)
		var segments []stylist.TSegment
		var st1 string

		segments = append(segments,
			stylist.TSegment{Text: " " + audiof.Title, Style: stylist.Normal},
			stylist.TSegment{Text: fmt.Sprintf(" · %s · %s", audiof.Artist, audiof.Album), Style: stylist.FolderItalic})
		st1 = stylist.EchoSliceUntilWidth(&segments, sd.TermSize.ColsN-15)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: st1},
			stylist.TSegment{Text: duStr, Style: stylist.Timing, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(countItemLines) + " ", Style: stylist.NormalLightRight, Width: 5})
		textNormal := stylist.EchoSliceColumns(&segments, true)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + audiof.Title, Style: stylist.NormalSel},
			stylist.TSegment{Text: fmt.Sprintf(" · %s · %s", audiof.Artist, audiof.Album), Style: stylist.FolderItalicSel})
		st1 = stylist.EchoSliceUntilWidth(&segments, sd.TermSize.ColsN-15)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: st1},
			stylist.TSegment{Text: duStr, Style: stylist.TimingSel, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(countItemLines) + " ", Style: stylist.NormalLightSelRight, Width: 5})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.window.Lines.Append(&table.TLine{
			Text:           audiof.Title,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: title,
			KeyI:           iKey})

		// Append key
		this.keys.Append(&table.TKey{Value: audiof.Filename, LineI: this.window.Lines.Counter, DbIndex: audiof.DbIndex, IsActive: false})

		this.keys.Counter++
		this.window.Lines.Counter++
	}

	for _, i := range this.dbIndexes.Sl {
		audiof = &af.Sl[i]
		addItemLine(audiof)
	}
}

func (this *GBrowser) prepare(reset bool) {
	this.header = view.MakeHeaderFirstSegment(this.capitalizedName) + this.cfg.headerSecondPart
	this.isEmpty = false
	this.totDuration = 0
	this.window.IsFolded = true

	this.resetData()
	if reset {
		this.resetIndexes()
		this.keys.SelectedI = 0
		this.keys.ActiveI = 0
	}

	if this.cfg.forceUnfoldedView {
		this.prepareUnfolded()
	} else if this.cfg.forceFoldedView {
		this.prepareFolded()
	} else {
		if settingsGoat.Listview.GetValueS() == settinger.FOLDED {
			this.prepareFolded()
		} else {
			this.prepareUnfolded()
		}
	}

	this.window.Lines.SelectedI = this.keys.GetSelected().LineI
	playerGoat.window.FirstLineI = 0

	// this.PlaylistHasChanged()
	ui_pl.playlistHasChanged = true

	// this.w.SetEmptyLine()
	playerGoat.strDuration = dura.FormatSeconds(this.totDuration/100, 1)
}

func (this *GBrowser) makeActiveLine(line *table.TLine) string {
	audiof := af.GetAudiof(this.keys.Get(line.KeyI).DbIndex)
	var pos, title string
	if audiof.Title == K.UNKNOWN_TITLE {
		title = audiof.Filename
	} else {
		title = audiof.Title
	}
	if audiof.TrackI == 0 {
		pos = ""
	} else {
		pos = utils.Uint2str(audiof.TrackI)
	}
	duStr := dura.FormatSeconds(audiof.Duration/100, 3)
	var segments []stylist.TSegment

	if settingsGoat.Listview.GetValueS() == settinger.FOLDED {
		segments = append(segments,
			stylist.TSegment{Text: pos + "  ", Style: stylist.NormalLightRight, Width: 5},
			stylist.TSegment{Text: title, Style: stylist.NormalBold, Width: sd.TermSize.ColsN - 20},
			stylist.TSegment{Text: duStr, Style: stylist.Timing, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(line.KeyI+1) + " ", Style: stylist.NormalLightRight, Width: 5})
	} else {
		segments = append(segments,
			stylist.TSegment{Text: " " + audiof.Title, Style: stylist.NormalBold},
			stylist.TSegment{Text: fmt.Sprintf(" · %s · %s", audiof.Artist, audiof.Album), Style: stylist.FolderItalic})
		st1 := stylist.EchoSliceUntilWidth(&segments, sd.TermSize.ColsN-15)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: st1},
			stylist.TSegment{Text: duStr, Style: stylist.Timing, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(line.KeyI+1) + " ", Style: stylist.NormalLightRight, Width: 5})
	}
	return stylist.EchoSliceColumns(&segments, true)
}

func (this *GBrowser) makeSelActiveLine(line *table.TLine) string {
	var pos, title string
	audiof := af.GetAudiof(this.keys.Get(line.KeyI).DbIndex)
	if audiof.Title == K.UNKNOWN_TITLE {
		title = audiof.Filename
	} else {
		title = audiof.Title
	}
	if audiof.TrackI == 0 {
		pos = ""
	} else {
		pos = utils.Uint2str(audiof.TrackI)
	}
	duStr := dura.FormatSeconds(audiof.Duration/100, 3)
	var segments []stylist.TSegment

	if settingsGoat.Listview.GetValueS() == settinger.FOLDED {
		segments = append(segments,
			stylist.TSegment{Text: pos + "  ", Style: stylist.NormalLightSelRight, Width: 5},
			stylist.TSegment{Text: title, Style: stylist.NormalBoldSel, Width: sd.TermSize.ColsN - 20},
			stylist.TSegment{Text: duStr, Style: stylist.TimingSel, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(line.KeyI+1) + " ", Style: stylist.NormalLightSelRight, Width: 5})
	} else {
		segments = append(segments,
			stylist.TSegment{Text: " " + audiof.Title, Style: stylist.NormalBoldSel},
			stylist.TSegment{Text: fmt.Sprintf(" · %s · %s", audiof.Artist, audiof.Album), Style: stylist.FolderItalicSel})
		st1 := stylist.EchoSliceUntilWidth(&segments, sd.TermSize.ColsN-15)

		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: st1},
			stylist.TSegment{Text: duStr, Style: stylist.TimingSel, Width: 8},
			stylist.TSegment{Text: utils.Uint2str(line.KeyI+1) + " ", Style: stylist.NormalLightSelRight, Width: 5})
	}
	return stylist.EchoSliceColumns(&segments, true)
}

func (this *GBrowser) playSelected() {
	trace.Println(this.t, "play selected:", this.keys.SelectedI)
	if this.isEmpty {
		return
	}
	this.keys.ActiveI = this.keys.SelectedI
	this.playListAtSelected()
}

func (this *GBrowser) printIfActive() {
	if activeGoat == &this.Goat {
		this.printWindow()
	}
}

func (this *GBrowser) saveNewKidlist() {
	linereader.ReadLine(&linereader.Behaviors.Text, " List name:", this.kidlistname)
	printSettingsLine()
	trace.Println("list name:", cl.Line.Text)
	kidlists.SaveListFromBrowser(cl.Line.Text, &this.keys)
	ok := kidlists.SaveDataToFile()
	if ok {
		flashMessage(fmt.Sprintf("list %s saved", cl.Line.Text))
	}
}

func (this *GBrowser) loadKidlist(listname string) {
	trace.Println(this.t, "load kid list")
	if list, ok := kidlists.MpLists[listname]; ok {
		this.dbIndexes.ClearSlice()
		this.kidlines = nil
		for i := range len(list.Lines) {
			line := &list.Lines[i]
			this.dbIndexes.AppendIndex(af.GetIndexByFilename(line.Filename))
			this.kidlines = append(this.kidlines, line)
		}
		this.cfg.headerSecondPart = view.MakeHeaderSegment(" list: "+list.Name, sd.TermSize.ColsN-6)
		this.kidlistname = listname
		this.prepare(true)
		if this.isThePlayer() {
			this.playListAtSelected()
		}
	}
}

func (this *GBrowser) sendSelected() {
	trace.Println(this.t, "send selected, ")
	dbIndex := this.keys.GetSelected().DbIndex
	playerGoat.appendDbIndex(dbIndex)
	flashMessage(audiofiles.GetAudiof(dbIndex).Title + " added to Play")
}

func (this *GBrowser) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: "1", Desc: "Show the browser's player", Func: this.showPlayer},
		typedef.TCommand{Key: "2", Desc: "Show the browser's view", Func: this.showView},
		typedef.TCommand{Key: "3", Desc: "Show the properties", Func: this.showProperties},
		typedef.TCommand{Key: "0", Desc: "Show the equalizer 32", Func: this.showEqualizer32},
		typedef.TCommand{Key: "5", Desc: "Show the lists", Func: this.showLists},
		typedef.TCommand{Key: "6", Desc: "Show the history", Func: this.showHistory},
		typedef.TCommand{Key: "7", Desc: "Show the settings", Func: this.showSettings},
		typedef.TCommand{Key: "8", Desc: "Show the mp commands", Func: this.showMpcommands},
		typedef.TCommand{Key: "9", Desc: "Show most listened", Func: this.showMostlistened},
		typedef.TCommand{Key: "a", Desc: "Move selected up", Func: this.moveSelectedUp},
		typedef.TCommand{Key: "s", Desc: "Move selected down", Func: this.moveSelectedDown},
		typedef.TCommand{Key: "d", Desc: "Delete selected", Func: this.deleteSelected},
		typedef.TCommand{Key: "f", Desc: "Send selected", Func: this.sendSelected},
		typedef.TCommand{Key: K.SPACE, Desc: "Play selected", Func: func() {
			if this == playerGoat {
				this.playSelected()
			} else {
				this.playThisView()
			}
			this.printIfActive()
		}},
		typedef.TCommand{Key: K.END, Desc: "Select the playing line", Func: this.selectActive},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: "f", Desc: "Add to favorites", Func: this.addToFavorites},
	)
	this.window.ContextCmms = append(this.window.ContextCmms,
		typedef.TCommand{Key: ".", Desc: "Play", Func: func() {
			if this == playerGoat {
				this.playSelected()
			} else {
				this.playThisView()
			}
			this.setActiveAndPrint()
		}},
		typedef.TCommand{Key: "l", Desc: "Save the list", Func: this.saveNewKidlist},
		typedef.TCommand{Key: "d", Desc: "Delete selected", Func: this.deleteSelected})
}
