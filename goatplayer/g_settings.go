package main

import (
	"goatplayer/internal/K"
	"goatplayer/internal/settinger"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GSettings struct {
	Goat
	settinger.TSettings
}

func newSettingsGoat(name string) *GSettings {
	this := &GSettings{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.TSettings.Init()
	this.addCommands()
	return this
}

func (this *GSettings) terminate() {
	trace.Println(this.t, "terminate")
	this.saveConfig(this.TSettings, true)
}

func (this *GSettings) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GSettings) minus() {
	trace.Println(this.t, "minus")
	item := this.keys.GetSelected().Any.(*settinger.TItem)
	item.Minus()
	this.prepare(true)
	this.printWindow()
}

func (this *GSettings) plus() {
	trace.Println(this.t, "plus")
	this.keys.GetSelected().Any.(*settinger.TItem).Plus()
	this.prepare(true)
	this.printWindow()
}

func (this *GSettings) prepare(reset bool) {
	var iLine uint16

	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}

	this.header = view.MakeHeader(this.capitalizedName)

	addLine := func(item *settinger.TItem) {
		var segments []stylist.TSegment
		name := item.GetName()
		value := item.GetValueS()
		segments = append(segments,
			stylist.TSegment{Text: " " + name, Style: stylist.Normal, Width: sd.TermSize.ColsN - 18},
			stylist.TSegment{Text: value + " ", Style: stylist.NormalBoldRight, Width: 16})
		textNormal := stylist.EchoSliceColumns(&segments, true)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + name, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 18},
			stylist.TSegment{Text: value + " ", Style: stylist.NormalBoldSelRight, Width: 16})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.keys.Append(&table.TKey{Value: name, LineI: iLine, Any: item}) //! Any is a pointer to item
		this.window.Lines.Append(&table.TLine{
			Text:           name,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: name,
			KeyI:           iLine})
		iLine++
	}
	addLine(&this.Listview)
	addLine(&this.Seconds)
	addLine(&this.TimingDelay)
	addLine(&this.Repeat)
	addLine(&this.EqualizerBands)
	addLine(&this.EqualizerEditor)
}

func (this *GSettings) execCommandLine() { this.printWindow() }

func (this *GSettings) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ARROW_LEFT, Desc: "Previous value", Func: this.minus},
		typedef.TCommand{Key: K.ARROW_RIGHT, Desc: "Next value", Func: this.plus},
	)

	// this.window.ContextCmms = append(this.window.ContextCmms,
	// 	typedef.TCommand{Key: "v", Desc: "View this list", Func: this.viewThisList},
	// 	typedef.TCommand{Key: "p", Desc: "Play this list", Func: this.playThisList})
}
