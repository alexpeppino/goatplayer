package main

import (
	"goatplayer/internal/K"
	"goatplayer/internal/linereader"
	"goatplayer/internal/linereader/history"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GKeybindings struct {
	Goat
	client  *Goat
	extCmms *[]typedef.TCommand
}

func NewKeybindingsGoat(name string) *GKeybindings {
	this := &GKeybindings{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.setCommands()
	this.header = view.MakeHeader("Key bindings")
	return this
}

func (this *GKeybindings) terminate() {
	trace.Println(this.t, "terminate")
	history.Purge()
	history.Cfg.SaveConfig()
}

func (this *GKeybindings) execCommandLine() {}

func (this *GKeybindings) prepare(reset bool) {
	this.preparex(this.client, this.extCmms, reset)
}

// prepare.
// TKey.Cmm is used to store the cmm address.
// when called for the global playCommands, cmms is used.
func (this *GKeybindings) preparex(client *Goat, cmms *[]typedef.TCommand, reset bool) {
	trace.Println(this.t, "prepare")
	if cmms == &playCommands {
		this.header = view.MakeHeader("Player commands")
		updateSettingsLine()
		printSettingsLine()
	} else {
		this.header = view.MakeHeader(client.capitalizedName + " - key bindings")
	}
	this.client = client
	if cmms == nil {
		this.extCmms = &client.cmms
	} else {
		this.extCmms = cmms
	}

	var iLine uint16
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		// this.SelectKeyAndLine(0)
		this.keys.ActiveI = K.UNSET
	}

	for iCmm := range len(*this.extCmms) {
		cmm := &(*this.extCmms)[iCmm]
		if cmm.Key == K.F1 {
			continue
		}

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

		this.keys.Append(&table.TKey{Value: cmm.Key, LineI: iLine, Any: cmm})

		this.window.Lines.Append(&table.TLine{
			Text:     cmm.Desc,
			Normal:   textNormal,
			Selected: textSelected,
			// SelectedActive: item.Text,
			KeyI: iLine})
		iLine++
	}
}

func (this *GKeybindings) close() {
	this.client.setActiveAndPrint()
}

func (this *GKeybindings) execSelected() {
	this.keys.GetSelected().Any.(*typedef.TCommand).Func()
	if this.extCmms == &playCommands {
		updateSettingsLine()
		printSettingsLine()
	}
}

func (this *GKeybindings) setCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ARROW_UP, Desc: "select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ENTER, Desc: "Execute command", Func: this.execSelected},
		typedef.TCommand{Key: K.ESC, Desc: "close", Func: this.close},
	)
}
