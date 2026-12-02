package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/equsettings"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
)

type GEqusetEditor2 struct {
	Goat
	iSelectedFreq uint16
	simple        bool
	iEquset       uint16
}

func NewEqusetEditor2(name string) *GEqusetEditor2 {
	this := &GEqusetEditor2{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader(this.capitalizedName)
	return this
}

func (this *GEqusetEditor2) terminate() {}

func (this *GEqusetEditor2) execCommandLine() {}

func (this *GEqusetEditor2) prepareLine(iLine uint16, gain int16, pEquset *equsettings.TEquset) string {
	var s2 string
	var pallina = "●"
	var barra = "┊"
	gain100 := gain / 100
	if gain < 0 {
		s2 = fmt.Sprintf("%*s%*s", 17+gain100, pallina, 0-gain100, barra)
	} else if gain100 > 0 {
		s2 = fmt.Sprintf("%*s%*s", 17, barra, gain100, pallina)
	} else {
		s2 = fmt.Sprintf("%17s", pallina)
	}
	return fmt.Sprintf("%7d %5.2f  %s%5s    %s", equsettings.Freq32[iLine], float32(gain)/100, pEquset.Freqs[iLine].GetWidthChar(), pEquset.Freqs[iLine].GetWidth(), s2)
}

func (this *GEqusetEditor2) prepare(reset bool) {
	this.preparex(this.iEquset, reset)
}

func (this *GEqusetEditor2) preparex(iEquset uint16, reset bool) {
	trace.Printf("equ2 goat, prepare")
	this.iEquset = iEquset
	var pEquset = &equalizerGoat.equSets[iEquset]
	var iLine uint16
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.title = fmt.Sprintf("%s (%d)", pEquset.Name, iEquset+1)

	for i := range 32 {
		st := this.prepareLine(uint16(i), pEquset.Freqs[i].Gain, pEquset)

		this.keys.Append(&table.TKey{LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:     st,
			Normal:   this.window.GetBorderedText(st, stylist.Normal),
			Selected: this.window.GetBorderedText(st, stylist.NormalSel),
			KeyI:     iLine})
		iLine++
	}
}

func (this *GEqusetEditor2) SelectPrevEquset() {
	equalizerGoat.SelectPrev()
	this.preparex(equalizerGoat.keys.SelectedI, true)
	this.updateHeader()
	this.printWindow()
}

func (this *GEqusetEditor2) SelectNextEquset() {
	equalizerGoat.SelectNext()
	this.preparex(equalizerGoat.keys.SelectedI, true)
	this.updateHeader()
	this.printWindow()
}

func (this *GEqusetEditor2) close() {
	equalizerGoat.setActiveAndPrint()
}

func (this *GEqusetEditor2) minus(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	gain := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain
	if *gain > -1500 {
		trace.Println("equset goat, minus")
		*gain -= value
		if *gain < -1500 {
			*gain = -1500
		}
		this.reprint(iEquset)
	}
}

func (this *GEqusetEditor2) reprint(iEquset uint16) {
	this.preparex(iEquset, true)
	this.updateHeader()
	this.printWindow()
	if iEquset == equalizerGoat.keys.ActiveI {
		mediaplayer.AudiofilterRemove(fmt.Sprintf("@e%d", this.iSelectedFreq))
		mediaplayer.AudiofilterAdd(equalizerGoat.makeEqusetStringOneFreq(iEquset, this.iSelectedFreq))
	}
}

func (this *GEqusetEditor2) minusWidthType() {
	iEquset := equalizerGoat.keys.SelectedI
	widthType := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].WidthType
	if *widthType > 0 {
		(*widthType)--
	}
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) plusWidthType() {
	iEquset := equalizerGoat.keys.SelectedI
	widthType := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].WidthType
	if *widthType < equsettings.WidthTypesN-1 {
		(*widthType)++
	}
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) minusWidth(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width -= value
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) plusWidth(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width += value
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) updateHeader() {
	iEquset := equalizerGoat.keys.SelectedI
	this.header = view.MakeHeader(fmt.Sprintf("%s ‣ freq: %d ‣ gain: %.2f ‣ width: %s ‣ type: %s",
		equalizerGoat.equSets[iEquset].Name,
		equsettings.Freq32[this.iSelectedFreq],
		float32(equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain)/100,
		equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].GetWidth(),
		equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].GetWidthName()))
}

func (this *GEqusetEditor2) plus(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	gain := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain
	if *gain < 1500 {
		trace.Println("equset goat, plus")
		*gain += value
		if *gain > 1500 {
			*gain = 1500
		}
		this.reprint(iEquset)
	}
}

func (this *GEqusetEditor2) gain0() {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain = 0
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) width0() {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width = 0
	this.reprint(iEquset)
}

func (this *GEqusetEditor2) selectPrevFreq() {
	trace.Println(this.t, "select prev freq")
	this.iSelectedFreq = this.keys.SelectedI
	this.updateHeader()
}

func (this *GEqusetEditor2) selectNextFreq() {
	trace.Println(this.t, "select next freq")
	this.iSelectedFreq = this.keys.SelectedI
	this.updateHeader()
	view.PrintHeaderAS(&this.header)
}

func (this *GEqusetEditor2) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: func() {
			this.SelectPrev()
			this.selectPrevFreq()
		}},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: func() {
			this.SelectNext()
			this.selectNextFreq()
		}},
		typedef.TCommand{Key: K.ALT_ARROW_UP, Desc: "equ select previous", Func: this.SelectPrevEquset},
		typedef.TCommand{Key: K.ALT_ARROW_DOWN, Desc: "equ select next", Func: this.SelectNextEquset},

		typedef.TCommand{Key: K.PAGE_DOWN, Desc: "Gain -1", Func: func() { this.minus(100) }},
		typedef.TCommand{Key: K.PAGE_UP, Desc: "Gain +1", Func: func() { this.plus(100) }},
		typedef.TCommand{Key: K.ARROW_LEFT, Desc: "Gain -0.1", Func: func() { this.minus(25) }},
		typedef.TCommand{Key: K.ARROW_RIGHT, Desc: "Gain +0.1", Func: func() { this.plus(25) }},

		typedef.TCommand{Key: "0", Desc: "Gain 0", Func: func() { this.gain0() }},
		typedef.TCommand{Key: "9", Desc: "Width 0", Func: func() { this.width0() }},

		typedef.TCommand{Key: "a", Desc: "Next width type", Func: func() { this.plusWidthType() }},
		typedef.TCommand{Key: "y", Desc: "Prev width type", Func: func() { this.minusWidthType() }},

		typedef.TCommand{Key: "s", Desc: "Width +1 units", Func: func() { this.plusWidth(1) }},
		typedef.TCommand{Key: "x", Desc: "Width -1 units", Func: func() { this.minusWidth(1) }},
		typedef.TCommand{Key: "d", Desc: "Width +10 units", Func: func() { this.plusWidth(10) }},
		typedef.TCommand{Key: "c", Desc: "Width -10 units", Func: func() { this.minusWidth(10) }},
		typedef.TCommand{Key: "f", Desc: "Width +100 units", Func: func() { this.plusWidth(100) }},
		typedef.TCommand{Key: "v", Desc: "Width -100 units", Func: func() { this.minusWidth(100) }},

		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
	)
}

func (this *GEqualizer) getActiveEquset() *equsettings.TEquset {
	return &this.equSets[this.keys.SelectedI]
}
