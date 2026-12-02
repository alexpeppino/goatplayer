package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/echo"
	"goatplayer/internal/equsettings"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"slices"
)

type GEqusetEditor struct {
	Goat
	iSelectedFreq uint16
	simple        bool
	iEquset       uint16
}

func NewEqusetEditor(name string) *GEqusetEditor {
	this := &GEqusetEditor{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.addCommands()
	this.header = view.MakeHeader(this.capitalizedName)
	return this
}

func (this *GEqusetEditor) terminate() {}

func (this *GEqusetEditor) execCommandLine() {}

/*

br 4	-0.25	-0.00
br 3	-0.50	-0.25
br 2	-0.75	-0.50
br 1	-1.00	-0.75
*/

func (this *GEqusetEditor) prepare(reset bool) {
	this.preparex(this.iEquset, reset)
}

func (this *GEqusetEditor) preparex(iEquset uint16, reset bool) {
	trace.Println(this.t, "prepare", this.window.GetPageHeight(), this.window.GetPageWidth())

	var iLine uint16
	this.iEquset = iEquset
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	if reset {
		this.keys.ActiveI = K.UNSET
	}
	this.header = view.MakeHeader(fmt.Sprintf("%s: %s", this.capitalizedName, equalizerGoat.equSets[iEquset].Name))

	var gainRow int16
	var freq uint16
	var isMatch bool

	addSegment := func(text string) {
		u3 := "___"
		u1 := "_"
		var iCol = 2 + freq*3
		var iRow = 15 - uint16(gainRow)
		switch text {
		case "_":
			echo.AddStringWithPos(iRow, iCol, u3)
		case "K":
			echo.AddStringWithPos(iRow, iCol, equsettings.Freq10Names[freq/3-1])
		case " ":
			echo.AddStringWithPos(iRow, iCol, "   ")
		default:
			if gainRow == 0 {
				echo.AddStringWithPos(iRow, iCol, u1+text+u1)
			} else {
				echo.AddStringWithPos(iRow, iCol, " "+text+" ")
			}
		}
	}

	equset := equalizerGoat.equSets[iEquset]

	for freq = range 32 {
		isMatch = false

		for gainRow = 11; gainRow >= -12; gainRow-- {
			gain := equset.Freqs[freq].Gain

			if gain >= 0 {
				// POSITIVE VALUES
				gain100 := gain / 100
				// trace.Println("gain row", gainRow, "freq", freq, "gain100", gain100, "gain", gain, gain%100)
				if gain100 == gainRow {
					isMatch = true
					// trace.Println("match")
					switch gain % 100 {
					case 0, -75:
						addSegment(K.CHAR_BRAI_1p)
					case 25, -50:
						addSegment(K.CHAR_BRAI_2p)
					case 50, -25:
						addSegment(K.CHAR_BRAI_3p)
					case 75:
						addSegment(K.CHAR_BRAI_4p)
					}
				} else {
					if gainRow == 0 {
						if isMatch {
							addSegment(K.CHAR_BRAI_4p)
						} else {
							addSegment("_")
						}
					} else {
						if gainRow >= 0 && isMatch {
							addSegment(K.CHAR_BRAI_4p)
						} else {
							if gainRow == -2 && slices.Contains(equsettings.Freq10Indexes, freq) {
								addSegment("K")
							} else {
								addSegment(" ")
							}
						}
					}
				}
			} else {
				// NEGATIVE VALUES
				gain -= 75
				gain100 := gain / 100
				// trace.Println("gain row", gainRow, "freq", freq, "gain100", gain100, "gain-75", gain, gain%100)
				if gain100 == gainRow {
					isMatch = true
					// trace.Println("match")
					switch gain % 100 {
					case -75:
						addSegment(K.CHAR_BRAI_1n)
					case -50:
						addSegment(K.CHAR_BRAI_2n)
					case -25:
						addSegment(K.CHAR_BRAI_3n)
					case 0:
						addSegment(K.CHAR_BRAI_4n)
					}
				} else {
					if gainRow == 0 {
						addSegment("_")
					} else {
						if gainRow < 0 && !isMatch {
							addSegment(K.CHAR_BRAI_4p)
						} else {
							if gainRow == 1 && slices.Contains(equsettings.Freq10Indexes, freq) {
								addSegment("K")
							} else {
								addSegment(" ")
							}
						}
					}
				}

			}
		}
		// st := this.prepareLine(uint16(i), equalizer32Goat.equSets[iEquset].Gains[i])

		var ecco string
		var fgStyle, bgStyle *stylist.GStyle
		echo.SlurpContents(&ecco)

		if slices.Contains(equsettings.Freq10Indexes, freq) {
			fgStyle = stylist.NormalBold
			bgStyle = stylist.NormalBoldSel
		} else {
			fgStyle = stylist.NormalLight
			bgStyle = stylist.NormalLightSel
		}

		this.keys.Append(&table.TKey{LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:     "",
			Normal:   fgStyle.EchoStyle(ecco, 0),
			Selected: bgStyle.EchoStyle(ecco, 0),
			KeyI:     iLine})
		iLine++
	}
}

func (this *GEqusetEditor) SelectPrevEquset() {
	equalizerGoat.SelectPrev()
	this.preparex(equalizerGoat.keys.SelectedI, true)
	this.updateHeader()
	this.printWindow()
}

func (this *GEqusetEditor) SelectNextEquset() {
	equalizerGoat.SelectNext()
	this.preparex(equalizerGoat.keys.SelectedI, true)
	this.updateHeader()
	this.printWindow()
}

func (this *GEqusetEditor) close() {
	equalizerGoat.setActiveAndPrint()
}

func (this *GEqusetEditor) minus(value int16) {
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

func (this *GEqusetEditor) reprint(iEquset uint16) {
	this.preparex(iEquset, true)
	this.updateHeader()
	this.printWindow()
	if iEquset == equalizerGoat.keys.ActiveI {
		mediaplayer.AudiofilterRemove(fmt.Sprintf("@e%d", this.iSelectedFreq))
		mediaplayer.AudiofilterAdd(equalizerGoat.makeEqusetStringOneFreq(iEquset, this.iSelectedFreq))
	}
}

func (this *GEqusetEditor) minusWidthType() {
	iEquset := equalizerGoat.keys.SelectedI
	widthType := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].WidthType
	if *widthType > 0 {
		(*widthType)--
	}
	this.reprint(iEquset)
}

func (this *GEqusetEditor) plusWidthType() {
	iEquset := equalizerGoat.keys.SelectedI
	widthType := &equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].WidthType
	if *widthType < equsettings.WidthTypesN-1 {
		(*widthType)++
	}
	this.reprint(iEquset)
}

func (this *GEqusetEditor) minusWidth(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width -= value
	this.reprint(iEquset)
}

func (this *GEqusetEditor) plusWidth(value int16) {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width += value
	this.reprint(iEquset)
}

func (this *GEqusetEditor) updateHeader() {
	iEquset := equalizerGoat.keys.SelectedI
	this.header = view.MakeHeader(fmt.Sprintf("%s ‣ freq: %d ‣ gain: %.2f ‣ width: %s ‣ type: %s",
		equalizerGoat.equSets[iEquset].Name,
		equsettings.Freq32[this.iSelectedFreq],
		float32(equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain)/100,
		equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].GetWidth(),
		equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].GetWidthName()))
}

func (this *GEqusetEditor) plus(value int16) {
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

func (this *GEqusetEditor) gain0() {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Gain = 0
	this.reprint(iEquset)
}

func (this *GEqusetEditor) width0() {
	iEquset := equalizerGoat.keys.SelectedI
	equalizerGoat.equSets[iEquset].Freqs[this.iSelectedFreq].Width = 0
	this.reprint(iEquset)
}

func (this *GEqusetEditor) selectPrevFreq() {
	trace.Println(this.t, "select prev freq")
	if this.iSelectedFreq > 0 {
		this.iSelectedFreq--
		this.keys.SelectedI = this.iSelectedFreq
		this.updateHeader()
		this.printWindow()
	}
	trace.Println("- selected freq", this.iSelectedFreq)
}

func (this *GEqusetEditor) selectNextFreq() {
	trace.Println(this.t, "select next freq")
	if this.iSelectedFreq < 31 {
		this.iSelectedFreq++
		this.keys.SelectedI = this.iSelectedFreq
		this.updateHeader()
		this.printWindow()
	}
	trace.Println("- selected freq", this.iSelectedFreq)
}

func (this *GEqusetEditor) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ARROW_LEFT, Desc: "select previous", Func: this.selectPrevFreq},
		typedef.TCommand{Key: K.ARROW_RIGHT, Desc: "select next", Func: this.selectNextFreq},
		typedef.TCommand{Key: K.ALT_ARROW_UP, Desc: "equ select previous", Func: this.SelectPrevEquset},
		typedef.TCommand{Key: K.ALT_ARROW_DOWN, Desc: "equ select next", Func: this.SelectNextEquset},
		typedef.TCommand{Key: K.PAGE_DOWN, Desc: "Gain -1", Func: func() { this.minus(100) }},
		typedef.TCommand{Key: K.PAGE_UP, Desc: "Gain +1", Func: func() { this.plus(100) }},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Gain -0.1", Func: func() { this.minus(25) }},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Gain +0.1", Func: func() { this.plus(25) }},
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
