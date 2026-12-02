package incr

import (
	"fmt"
	"goatplayer/internal/small/utils"
)

type TIncr struct {
	Value       uint16
	StrValue    string
	isHun       bool
	normalValue uint16
	minValue    uint16
	maxValue    uint16
}

func NewIncr(normalValue, minValue, maxValue uint16, isHun bool) *TIncr {
	var this TIncr
	this.normalValue = normalValue
	this.Value = normalValue
	this.minValue = minValue
	this.maxValue = maxValue
	this.isHun = isHun
	this.convert()
	return &this
}

// Copy. Being dst a pointer, Copy must have its address (**CIncr).
func Copy(dst **TIncr, src *TIncr) {
	var this TIncr = *src
	*dst = &this
}

// func (this *CIncr) Copy(src *CIncr) {
// 	this.Value = src.Value
// 	this.StrValue = src.StrValue
// 	this.minValue = src.minValue
// 	this.maxValue = src.maxValue
// 	this.normalValue = src.normalValue
// }

func (this *TIncr) convert() {
	if this.isHun {
		this.StrValue = utils.HunToStr(this.Value)
	} else {
		this.StrValue = utils.Uint2str(this.Value)
	}
}

func (this *TIncr) SetValue(i uint16) bool {
	if i < this.minValue || i > this.maxValue {
		return false
	}
	this.Value = i
	this.convert()
	return true
}

func (this *TIncr) SetValueByStr(s string) {
	this.StrValue = s
	var fl float32
	n, err := fmt.Sscanf(s, "%f", &fl)
	fmt.Println(n, err)
	fmt.Println(this.StrValue, fl)
	this.Value = uint16(fl * 100)
}

func (this *TIncr) SetNormalValue() {
	this.Value = this.normalValue
	this.convert()
}

func (this *TIncr) SetValuePlus(i uint16) bool {
	if (this.Value + i) <= this.maxValue {
		this.Value += i
		this.convert()
		return true
	}
	return false
}

func (this *TIncr) SetValueMinus(i uint16) bool {
	if this.Value >= i && (this.Value-i) >= this.minValue {
		this.Value -= i
		this.convert()
		return true
	}
	return false
}
