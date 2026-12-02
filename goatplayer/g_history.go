package main

import (
	"fmt"
	"goatplayer/internal/K"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/linereader/history"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GHistory struct {
	Goat
	hasBeenPrepared bool
}

func NewHistory(name string) *GHistory {
	this := &GHistory{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader("History")
	return this
}

func (this *GHistory) terminate() {
	trace.Println("history goat, terminate")
	history.Purge()
	history.Cfg.SaveConfig()
}

func (this *GHistory) execCommandLine() {
	trace.Printf("history goat, exec command")
	this.prepare(true)
	this.printWindow()
}

func (this *GHistory) prepare(reset bool) {
	trace.Printf("history goat, prepare")

	var iLine uint16
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.header = view.MakeHeader(this.capitalizedName)

	var printLine = func(item *history.TItem) {
		// s := fmt.Sprintf(" %2d) %-20s", iLine+1, item.Text)
		this.keys.Append(&table.TKey{Value: item.Text, LineI: iLine})

		st1, st2 := cl.Line.ColorizeText(item.Text, sd.TermSize.ColsN-2, 0)
		bordino := view.GetBordino()
		coloredNormal := fmt.Sprintf("%s%s%s", bordino, st1, bordino)
		coloredSelected := fmt.Sprintf("%s%s%s", bordino, st2, bordino)

		this.window.Lines.Append(&table.TLine{
			Text:           item.Text,
			Normal:         coloredNormal,
			Selected:       coloredSelected,
			SelectedActive: item.Text,
			KeyI:           iLine})
		iLine++
	}

	for i := range len(history.Items) {
		item := &history.Items[i]
		printLine(item)
	}
}

func (this *GHistory) execSelected() {
	trace.Printf("history goat, play selected")
	line := this.keys.GetSelected().Value
	cl.Line.Start()
	cl.Line.ParseAll(line)
	cl.Line.Filter()
	history.Append(history.TItem{Text: line})
	history.Cfg.SaveConfig()
	trace.Printf("command line is '%s'", cl.Line.Text)
	inputMode = CommandMode
	doReadCommand = false
}

func (this *GHistory) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GHistory) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ENTER, Desc: "Execute selected query", Func: this.execSelected},
	)
	this.window.ContextCmms = append(this.window.ContextCmms,
		typedef.TCommand{Key: K.ENTER, Desc: "Execute this query", Func: this.execSelected},
	)
}
