package settinger

import "goatplayer/internal/small/utils"

type TItem struct {
	name    string
	valuesI []uint16
	valuesS []string
	min     uint16
	max     uint16
	incr    uint16
	Pos     uint16 // position or value
}

type TSettings struct {
	Listview        TItem
	Seconds         TItem
	TimingDelay     TItem
	Repeat          TItem
	EqualizerBands  TItem
	EqualizerEditor TItem
}

func (this *TSettings) Init() {
	this.Listview.name = "Playlist view type"
	this.Listview.valuesS = []string{FOLDED, UNFOLDED}

	this.Seconds.name = "Play only the first N seconds"
	this.Seconds.min, this.Seconds.max, this.Seconds.incr = 0, 60, 5

	this.TimingDelay.name = "Timing delay"
	this.TimingDelay.min, this.TimingDelay.max, this.TimingDelay.incr = 100, 2000, 100
	this.TimingDelay.Pos = this.TimingDelay.min

	this.Repeat.name = "Repeat the playlist"
	this.Repeat.valuesS = []string{NO, ONE, ALL}

	this.EqualizerBands.name = "Equalizer bands"
	this.EqualizerBands.valuesS = []string{"10", "16", "32"}

	this.EqualizerEditor.name = "Equalizer editor"
	this.EqualizerEditor.valuesS = []string{DEFAULT, SIMPLE}
}

func (this *TItem) GetValueI() uint16 {
	return this.valuesI[this.Pos]
}

func (this *TItem) GetName() string {
	return this.name
}

func (this *TItem) SetValues(values []string, pos uint16) {
	this.valuesS = values
	this.Pos = pos
}

func (this *TItem) GetValueS() string {
	if len(this.valuesS) > 0 {
		return this.valuesS[this.Pos]
	} else if len(this.valuesI) > 0 {
		return utils.Uint2str(this.valuesI[this.Pos])
	} else {
		return utils.Uint2str(this.Pos)
	}
}

func (this *TItem) Minus() bool {
	valuesLen := max(len(this.valuesI), len(this.valuesS))
	if valuesLen > 0 {
		if this.Pos > 0 {
			this.Pos--
			return true
		} else {
			return false
		}
	} else {
		if this.Pos > this.min+this.incr {
			this.Pos -= this.incr
		} else {
			this.Pos = this.min
		}
		return true
	}
}

func (this *TItem) Plus() bool {
	valuesLen := max(len(this.valuesI), len(this.valuesS))
	if valuesLen > 0 {
		if this.Pos < uint16(valuesLen-1) {
			this.Pos++
			return true
		} else {
			return false
		}
	} else {
		if this.Pos+this.incr < this.max {
			this.Pos += this.incr
		} else {
			this.Pos = this.max
		}
		return true
	}
}
