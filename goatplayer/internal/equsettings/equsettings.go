package equsettings

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/trace"
	"slices"
)

type EWidthType uint16

const (
	QFactor EWidthType = iota
	Octave
	Hertz
	WidthTypesN
)

type TFreq struct {
	Gain      int16      `json:"g"`
	WidthType EWidthType `json:"wt"`
	Width     int16      `json:"w"`
}

func (this *TFreq) GetWidth() string {
	switch this.WidthType {
	case QFactor:
		return fmt.Sprintf("%.1f", float32(this.Width)/10)
	case Octave:
		return fmt.Sprintf("%.1f", float32(this.Width)/10)
	case Hertz:
		return fmt.Sprintf("%d", this.Width)
	}
	return ""
}

func (this *TFreq) GetWidthName() string {
	switch this.WidthType {
	case QFactor:
		return "q factor"
	case Octave:
		return "octave"
	case Hertz:
		return "hertz"
	}
	return ""
}

func (this *TFreq) GetWidthChar() string {
	switch this.WidthType {
	case QFactor:
		return "q"
	case Octave:
		return "o"
	case Hertz:
		return "h"
	}
	return ""
}

func newFreqs(gains [32]int16) [32]TFreq {
	var freqs [32]TFreq
	for i := range 32 {
		freqs[i].Gain = gains[i]
		freqs[i].Width = 3
		freqs[i].WidthType = Octave
	}
	return freqs
}

type TEquset struct {
	Name   string    `json:"n"`
	Freqs  [32]TFreq `json:"f"`
	Preamp uint16    `json:"p"`
	echo   string
}

func (this *TEquset) GetSignature() string {
	var text string
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		i := (freq.Gain/100+12)/3 - 1
		if i < 0 {
			i = 0
		} else if i > 7 {
			i = 7
		}
		text += K.CHAR_V[i]
	}
	return text
}

func (this *TEquset) Make10Q() {
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		freq.WidthType = QFactor
		freq.Width = 14
		if !slices.Contains(Freq10Indexes, uint16(i)) {
			freq.Gain = 0
		}
	}
}

// 20Q: gain 2.9

// Make32Q
func (this *TEquset) Make32Q() {
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		freq.WidthType = QFactor
		freq.Width = 43
	}
}

func (this *TEquset) Make10() {
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		freq.WidthType = Octave
		freq.Width = 10
		if !slices.Contains(Freq10Indexes, uint16(i)) {
			freq.Gain = 0
		}
	}
}

func (this *TEquset) Make32() {
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		freq.WidthType = Octave
		freq.Width = 3
	}
}

func (this *TEquset) MakeGain0() {
	for i := range len(this.Freqs) {
		freq := &this.Freqs[i]
		freq.Gain = 0
	}
}

func UseDefaultEqusets() []TEquset {
	trace.Println("reset values")
	var equsets []TEquset
	equsets = append(equsets,
		TEquset{
			Name:   "EquSet 1",
			Preamp: 0,
			Freqs: newFreqs([32]int16{
				100,
				0, 0, 100,
				0, 0, 450,
				400, 400, 600,
				400, 400, 600,
				400, 400, 300,
				0, 0, -275,
				0, 0, -200,
				0, 0, 0,
				0, 0, -100,
				0, 100, 100,
				200})},
		TEquset{
			Name:   "EquSet 2",
			Preamp: 0,
			Freqs:  newFreqs(EmptyGains)},
		TEquset{
			Name:   "EquSet 3",
			Preamp: 0,
			Freqs:  newFreqs(EmptyGains)},
		TEquset{
			Name:   "Classical",
			Preamp: 0,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, 0,
				0, 0, 0,
				0, 0, 0,
				0, 0, 0,
				0, 0, 0,
				0, 0, 0,
				0, 0, -725,
				0, 0, -725,
				0, 0, -725,
				0, 0, -950,
				0})},
		TEquset{
			Name:   "Dance",
			Preamp: 500,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, 950,
				0, 0, 725,
				0, 0, 250,
				0, 0, 0,
				0, 0, 0,
				0, 0, -550,
				0, 0, -725,
				0, 0, -725,
				0, 0, 0,
				0, 0, 0,
				0})},
		TEquset{
			Name:   "Large hall",
			Preamp: 500,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, 1025,
				0, 0, 1025,
				0, 0, 550,
				0, 0, 550,
				0, 0, 0,
				0, 0, -475,
				0, 0, -475,
				0, 0, -475,
				0, 0, 0,
				0, 0, 0,
				0})},
		TEquset{
			Name:   "Live",
			Preamp: 700,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, -475,
				0, 0, 0,
				0, 0, 400,
				0, 0, 550,
				0, 0, 550,
				0, 0, 550,
				0, 0, 400,
				0, 0, 250,
				0, 0, 250,
				0, 0, 250,
				0})},
		TEquset{
			Name:   "Pop",
			Preamp: 600,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, -150,
				0, 0, 475,
				0, 0, 725,
				0, 0, 800,
				0, 0, 550,
				0, 0, 0,
				0, 0, -250,
				0, 0, -250,
				0, 0, -150,
				0, 0, -150,
				0})},
		TEquset{
			Name:   "Club",
			Preamp: 600,
			Freqs: newFreqs([32]int16{
				0,
				0, 0, 0,
				0, 0, 0,
				0, 0, 800,
				0, 0, 550,
				0, 0, 550,
				0, 0, 550,
				0, 0, 325,
				0, 0, 0,
				0, 0, 0,
				0, 0, 0,
				0})})

	return equsets
}

var Freq10 = []string{"36", "64", "125", "250", "500", "1000", "2000", "4000", "8000", "16000"}
var Freq10_ = []string{"36", "64", "125", "250", "500", "1K", "2K", "4K", "8K", "16K"}

var Freq10Indexes = []uint16{3, 6, 9, 12, 15, 18, 21, 24, 27, 30}

// values 32 should be 31.5
var Freq32 = [32]uint16{
	16,
	20, 25, 31,
	39, 50, 63,
	79, 99, 125,
	157, 198, 250,
	315, 397, 500,
	630, 794, 1000,
	1260, 1587, 2000,
	2520, 3175, 4000,
	5040, 6350, 8000,
	10079, 12699, 16000,
	20159}

var Freq10Names = [32]string{
	"31 ",
	"63 ",
	"125",
	"250",
	"500",
	"1K ",
	"2K ",
	"4K ",
	"8K ",
	"16K",
}

var EmptyGains = [32]int16{
	0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0, 0, 0,
	0}
