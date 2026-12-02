package main

import (
	"fmt"
	"goatplayer/internal/K"
	a "goatplayer/internal/K/args"
	"goatplayer/internal/audiofiles"
	cl "goatplayer/internal/commandline"
	lr "goatplayer/internal/linereader"
	"goatplayer/internal/linereader/history"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/dura"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/term"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os/exec"
	"strings"

	"github.com/wtolson/go-taglib"
)

type GProperties struct {
	Goat
	fieldContexCmms  []typedef.TCommand
	dirContexCmms    []typedef.TCommand
	playSelContexCmm *typedef.TCommand
	dbIndex          uint16
}

func NewPropertiesGoat(name string) *GProperties {
	this := &GProperties{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader("Properties")
	return this
}

func (this *GProperties) terminate() {}

// openContext calls the openContext goat for the selected line.
func (this *GProperties) openContext() {
	trace.Println(this.t, "open contextual menu")
	var cmms *[]typedef.TCommand

	cmms = &this.window.ContextCmms
	switch this.keys.SelectedI {
	case 0, 1, 2, 3, 4, 5:
		cmms = &this.fieldContexCmms
		this.playSelContexCmm.Desc = fmt.Sprintf("Play this (%s)", this.window.Lines.GetSelected().SelectedActive)
	case 10, 11:
		cmms = &this.dirContexCmms
	default:
	}

	if len(*cmms) > 0 {
		contextGoat.newTask(&this.Goat, cmms, view.MakeHeader(this.keys.GetSelected().Value))
		contextGoat.setActiveAndPrint()
	}
}

func (this *GProperties) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GProperties) prepare(reset bool) {
	this.preparex(this.dbIndex, reset)
}

func (this *GProperties) preparex(dbIndex uint16, reset bool) {
	var iLine uint16
	this.dbIndex = dbIndex
	audiof := &audiofiles.Sl[dbIndex]
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.header = view.MakeHeader(fmt.Sprintf("%s of %d/%d", this.capitalizedName, playerGoat.keys.SelectedI+1, playerGoat.keys.Len()))

	var printLine = func(t1, t2 string) {
		var segments []stylist.TSegment
		segments = append(segments,
			stylist.TSegment{Text: " " + t1, Style: stylist.NormalLight, Width: 16},
			stylist.TSegment{Text: t2, Style: stylist.Normal, Width: sd.TermSize.ColsN - 18})
		textNormal := stylist.EchoSliceColumns(&segments, true)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + t1, Style: stylist.NormalLightSel, Width: 16},
			stylist.TSegment{Text: t2, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 18})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		s := fmt.Sprintf(" %-20s%s", t1, t2)
		this.keys.Append(&table.TKey{Value: t2, LineI: iLine, DbIndex: dbIndex})
		this.window.Lines.Append(&table.TLine{
			Text:           s,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: t1,
			KeyI:           iLine})
		iLine++
	}

	printLine("Title", audiof.Title)
	printLine("Artist", audiof.Artist)
	printLine("Album", audiof.Album)
	printLine("Genre", audiof.Genre)
	printLine("Year", audiof.Year)
	printLine("Composer", audiof.Composer)
	printLine("AlbumArtist", audiof.AlbumArtist)
	printLine("BitRate", audiof.BitRate)
	printLine("ChannelsN", audiof.ChannelsN)
	printLine("SampleRate", audiof.SampleRate)
	printLine("Dir", audiof.Dir)
	printLine("File", audiof.File)
	printLine("ModTime", audiof.ModTime)
	printLine("DbIndex", utils.Uint2str(audiof.DbIndex))
	printLine("Duration", dura.FormatSeconds(audiof.Duration/100, 0))
	printLine("Count", utils.Uint2str(audiof.Count))
}

func (this *GProperties) execCommandLine() {
	trace.Println(this.t, "exec command '%s'", cl.Line.Command)
	switch cl.Line.Command {
	case a.TAGSET:
		this.tagSet()
	default:
		this.printWindow()
	}
}

func (this *GProperties) execSelected() {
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

// tagSet edits one or more tag-fields for the selected audiofile or playlist.
// If the "selected" argument is set, the selected audiofile is used.
// If the "all" argument is set, all files in the playlist are modified.
// This is useful when the user needs to modify the name of an entire album.
func (this *GProperties) tagSet() {
	var dbIndexes []uint16
	var artist, album, year, title string
	trace.Println(this.t, "tagset")

	if cl.IsSet(a.DBINDEX) {
		dbIndexes = append(dbIndexes, utils.Str2uint(cl.Args[a.DBINDEX]))
	} else if cl.IsSet(a.SELECTED) {
		dbIndexes = append(dbIndexes, playerGoat.keys.GetSelected().DbIndex)
	} else if cl.IsSet(a.ALL) {
		for _, key := range playerGoat.keys.Sl {
			dbIndexes = append(dbIndexes, key.DbIndex)
		}
	} else {
		trace.Println("db index not set")
		return
	}

	term.StartNormalScreen()
	fmt.Println("-- Edit Properties --")
	utils.Ln(1)
	fmt.Printf("Db indexes of the audiofiles to be modified are %v\n", dbIndexes)

	utils.Ln(1)
	for i := range len(cl.Line.Args) {
		arg := &cl.Line.Args[i]
		switch arg.Name {
		case a.TITLE:
			title = arg.GetFirstValue()
			fmt.Printf("Title, new value is '%s'\n", title)
		case a.ALBUM:
			album = arg.GetFirstValue()
			fmt.Printf("Album, new value is '%s'\n", album)
		case a.ARTIST:
			artist = arg.GetFirstValue()
			fmt.Printf("Artist, new value is '%s'\n", artist)
		case a.YEAR:
			year = arg.GetFirstValue()
			fmt.Printf("Year, new value is '%s'\n", year)
		}
	}
	utils.Ln(1)

	for _, dbIndex := range dbIndexes {
		audiof := &audiofiles.Sl[dbIndex]
		fmt.Printf("Audiofile is '%s' by '%s'\n", audiof.Title, audiof.Artist)
		fd, err := taglib.Read(audiof.Filename)
		if err != nil {
			trace.Err(err)
		}
		lr.ReadLine(&lr.Behaviors.Text, "Modify this audiofile? [y/n] ", "")
		utils.Ln(1)

		if cl.Line.Text == "y" {
			if title != "" {
				fmt.Printf("set title to '%s'\n", title)
				fd.SetTitle(title)
			}
			if album != "" {
				fmt.Printf("set album to '%s'\n", album)
				fd.SetAlbum(album)
			}
			if artist != "" {
				fmt.Printf("set artist to '%s'\n", artist)
				fd.SetArtist(artist)
			}
			if year != "" {
				fmt.Printf("set year to '%s'\n", year)
				fd.SetYear(utils.Str2Int(year))
			}
			fd.Save()
			fd.Close()
			fmt.Println("saved")
			audiofiles.ReloadAudiofFromFS(int(dbIndex))
		} else {
			fmt.Println("not saved")
		}
	}
	term.EndNormalScreen()
	////
	audiofiles.SaveDataToFile()
	this.preparex(playerGoat.keys.GetSelected().DbIndex, true)
	this.printWindow()
}

func (this *GProperties) SelectPrevPlayer() {
	playerGoat.SelectPrev()
	this.preparex(playerGoat.keys.GetSelected().DbIndex, true)
	this.printWindow()
}

func (this *GProperties) SelectNextPlayer() {
	playerGoat.SelectNext()
	this.preparex(playerGoat.keys.GetSelected().DbIndex, true)
	this.printWindow()
}

func (this *GProperties) searchOnTheInternet() {
	trace.Println(this.t, "search on the internet")
	var s, url string
	s = this.keys.GetSelected().Value
	replaceSpaces := func() {
		s = strings.ReplaceAll(s, " ", "+")
	}
	openUrl := func(url string) {
		trace.Printf("browser search: %s", url)
		go func() {
			by, err := exec.Command("xdg-open", url).Output() /*c*/
			trace.Printf("%v %v", by, err)
		}()
	}
	replaceSpaces()
	url = fmt.Sprintf("https://www.google.com/search?q=%s", s)
	openUrl(url)
}

func (this *GProperties) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ENTER, Desc: "Play selected", Func: this.execSelected},
		typedef.TCommand{Key: K.ALT_ARROW_UP, Desc: "Select previous in player", Func: this.SelectPrevPlayer},
		typedef.TCommand{Key: K.ALT_ARROW_DOWN, Desc: "Select next in player", Func: this.SelectNextPlayer},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
	)

	// The first item is linked by this.playSelContexCmm
	this.fieldContexCmms = append(this.fieldContexCmms,
		typedef.TCommand{Key: K.ENTER, Desc: "", Func: this.execSelected},
		typedef.TCommand{Key: "b", Desc: "Search on the Internet", Func: this.searchOnTheInternet})
	this.playSelContexCmm = &this.fieldContexCmms[0]

	this.dirContexCmms = append(this.dirContexCmms,
		typedef.TCommand{Key: K.ENTER, Desc: "Open in file manager", Func: this.execSelected})
}
