package main

import (
	"goatplayer/internal/K"
	"goatplayer/internal/linereader"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
)

// GContextualMenu, this goat does not set the new active goat, it just calls the function associated to the selected line.
type GContextualMenu struct {
	Goat
	client  *Goat
	extCmms *[]typedef.TCommand
}

// NewContexualtMenu is called only at the beginning.
func NewContexualtMenu(name string) *GContextualMenu {
	this := &GContextualMenu{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.setCommands()
	return this
}

func (this *GContextualMenu) terminate() {}

func (this *GContextualMenu) execCommandLine() {}

// newTask
func (this *GContextualMenu) newTask(client *Goat, cmms *[]typedef.TCommand, header string) {
	trace.Println(this.t, "new task for client", client.name)
	this.client = client
	this.extCmms = cmms
	this.header = header
	this.prepare(true)
}

func (this *GContextualMenu) prepare(reset bool) {
	var iLine uint16

	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.window.Lines.Sl = nil
	this.keys.Sl = nil

	for i := range len(*this.extCmms) {
		cmm := &(*this.extCmms)[i]

		var segments []stylist.TSegment
		segments = append(segments,
			stylist.TSegment{Text: " " + cmm.Desc, Style: stylist.Normal, Width: sd.TermSize.ColsN - 14},
			stylist.TSegment{Text: linereader.GetKeyName(cmm.Key) + " ", Style: stylist.NormalLightRight, Width: 12})
		textNormal := stylist.EchoSliceColumns(&segments, true)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + cmm.Desc, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 14},
			stylist.TSegment{Text: linereader.GetKeyName(cmm.Key) + " ", Style: stylist.NormalLightSelRight, Width: 12})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.keys.Append(&table.TKey{LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:     cmm.Desc,
			Normal:   textNormal,
			Selected: textSelected,
			KeyI:     iLine})
		iLine++
	}
}

func (this *GContextualMenu) execCommand() {
	trace.Println(this.t, "exec command")
	// exec the command
	(*this.extCmms)[this.keys.SelectedI].Func()
}

func (this *GContextualMenu) close() {
	this.client.setActiveAndPrint()
}

func (this *GContextualMenu) setCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ENTER, Desc: "Execute command", Func: this.execCommand},
	)
}
