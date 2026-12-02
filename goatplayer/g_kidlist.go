package main

import (
	"goatplayer/internal/K"
	kl "goatplayer/internal/kidlists"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GList struct {
	Goat
}

func NewListGoat(name string) *GList {
	this := &GList{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader("Lists")
	return this
}

func (this *GList) terminate() {}

func (this *GList) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GList) prepare(reset bool) {
	var iLine uint16
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.header = view.MakeHeader(this.capitalizedName)

	kl.LoadDataFromFile()

	for _, list := range kl.Kidlists {
		var segments []stylist.TSegment
		segments = append(segments,
			stylist.TSegment{Text: " " + list.Name, Style: stylist.Normal, Width: sd.TermSize.ColsN - 12},
			stylist.TSegment{Text: utils.Int2str(len(list.Lines)), Style: stylist.NormalLight, Width: 10})
		textNormal := stylist.EchoSliceColumns(&segments, true)
		segments = nil
		segments = append(segments,
			stylist.TSegment{Text: " " + list.Name, Style: stylist.NormalSel, Width: sd.TermSize.ColsN - 12},
			stylist.TSegment{Text: utils.Int2str(len(list.Lines)), Style: stylist.NormalLightSel, Width: 10})
		textSelected := stylist.EchoSliceColumns(&segments, true)

		this.keys.Append(&table.TKey{Value: list.Name, LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:           list.Name,
			Normal:         textNormal,
			Selected:       textSelected,
			SelectedActive: list.Name,
			KeyI:           iLine})
		iLine++
	}
}

func (this *GList) execCommandLine() { this.printWindow() }

func (this *GList) viewThisList() {
	trace.Println(this.t, "view this list")
	browserGoat.loadKidlist(this.keys.GetSelected().Value)
	browserGoat.setActiveAndPrint()
}

func (this *GList) playThisList() {
	trace.Println(this.t, "play this list")
	playerGoat.loadKidlist(this.keys.GetSelected().Value)
	activeGoat.setActiveAndPrint()
}

func (this *GList) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ENTER, Desc: "Play this list", Func: this.playThisList},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
	)

	this.window.ContextCmms = append(this.window.ContextCmms,
		typedef.TCommand{Key: "v", Desc: "View this list", Func: this.viewThisList},
		typedef.TCommand{Key: "p", Desc: "Play this list", Func: this.playThisList})
}
