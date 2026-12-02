package table

import (
	"goatplayer/internal/K"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/trace" /*d*/
)

type TKeys struct {
	Sl            []TKey
	SelectedI     uint16
	ActiveI       uint16
	OldSelectedI  uint16
	OldActiveI    uint16
	ActiveIndexes []uint16
	Counter       uint16
}

type TKey struct {
	Value    string
	LineI    uint16
	DbIndex  uint16
	IsActive bool
	Any      any
}

func (this *TKeys) ResetData() {
	this.Sl = nil
}

func (this *TKeys) ResetIndexes() {
	// this.iSelected = 0

	//!
	if this.OldSelectedI == 0 {
		this.SelectedI = 0
		this.OldSelectedI = K.UNSET
	}
	//!better
	// if this.iSelected == 0 && this.IOldSelected == 0 { // this is true only at the beginning
	// 	this.iSelected = 0
	// 	this.IOldSelected = 1
	// }

	this.ActiveI = K.UNSET
	this.OldActiveI = K.UNSET
}

func (this *TKeys) Unselect() {
	this.SelectedI = K.UNSET
}

func (this *TKeys) Make(size int) {
	this.Sl = make([]TKey, size)
}

func (this *TKeys) Append(x *TKey) {
	this.Sl = append(this.Sl, *x)
}

func (this *TKeys) GetLast() *TKey {
	return &this.Sl[len(this.Sl)-1]
}

/* Selects the item #i */
func (this *TKeys) Select(i uint16) bool {
	if i < this.Len() {
		this.OldSelectedI = this.SelectedI
		this.SelectedI = i
		return true
	}
	trace.Printf("Keys, select, invalid index: %d", i)
	return false
}

func (this *TKeys) Activate(i uint16) bool {
	if i < this.Len() {
		this.OldActiveI = this.ActiveI
		this.ActiveI = i
		return true
	}
	trace.Printf("Keys, activate, invalid index: %d", i)
	return false
}

func (this *TKeys) GetSelected() *TKey {
	return this.Get(this.SelectedI)
}

func (this *TKeys) GetActive() *TKey {
	return this.Get(this.ActiveI)
}

func (this *TKeys) GetIndexByFilename(filename string) uint16 {
	var i uint16
	for i = range uint16(len(this.Sl)) {
		key := &this.Sl[i]
		if key.Value == filename {
			return i
		}
	}
	return K.UNSET
}

func (this *TKeys) GetIndexByDbIndex(dbIndex uint16) uint16 {
	var i uint16
	for i = range uint16(len(this.Sl)) {
		key := &this.Sl[i]
		if key.DbIndex == dbIndex {
			return i
		}
	}
	return K.UNSET
}

// Returns 'nil' if index is invalid.
func (this *TKeys) Get(i uint16) *TKey {
	if i >= this.Len() {
		// b //
		var s string
		if i == K.UNSET {
			s = "unset"
		} else {
			s = "invalid"
		}
		// e //
		trace.Printf("Keys, index is %s: %d/%d", s, i, this.Len())
		return nil
	}
	return &this.Sl[i]
}

func (this *TKeys) Len() uint16 {
	return uint16(len(this.Sl))
}

func (this *TKeys) TraceSelected(tab string) {
	if p := this.GetSelected(); p != nil {
		trace.Printf("%skeys.ISelected: %d/%d (%d) => '%s'", tab, this.SelectedI, this.Len(), this.OldSelectedI, p.Value)
	}
}

func (this *TKeys) TraceActive(tab string) {
	if p := this.GetActive(); p != nil {
		trace.Printf("%skeys.IActive: %d/%d (%d) => '%s'", tab, this.ActiveI, this.Len(), this.OldActiveI, p.Value)
	}
}

func (this *TKeys) TraceAll() {

	for i := 0; i < len(this.Sl); i++ {
		trace.Printf("%3d (%3d) %4d %s", i, this.Sl[i].LineI, this.Sl[i].DbIndex, this.Sl[i].Value)
	}
}

func (this *TKeys) GetActiveFiltersCount() uint16 {
	var n uint16
	for i := range this.Sl {
		k := &this.Sl[i]
		if k.IsActive {
			n++
		}
	}
	return n
}

func (this *TKeys) TraceActiveFilters() {
	for i := range this.Sl {
		k := &this.Sl[i]
		if k.IsActive {
			trace.Printf("key %3d '%s' is an active filter", i, k.Value)
		}
	}
}

func (this *TLines) TraceAll() {
	for i := 0; i < len(this.Sl); i++ {
		trace.Printf("%2d (%2d) %s", i, this.Sl[i].KeyI, this.Sl[i].Text)
	}
}

//////	t__TableLines

func (this *TLines) ResetData() {
	this.Sl = nil
}

func (this *TLines) ResetIndexes() {
	this.OldSelectedI = K.UNSET
}

func (this *TLines) Unselect() {
	this.SelectedI = K.UNSET
}

func (this *TLines) Make(size int) {
	this.Sl = make([]TLine, size)
}

func (this *TLines) Append(x *TLine) {
	if x == nil {
		this.Sl = append(this.Sl, TLine{})
	} else {
		this.Sl = append(this.Sl, *x)
	}
}

func (this *TLines) Select(i uint16) bool {
	if i < this.Len() {
		this.OldSelectedI = this.SelectedI
		this.SelectedI = i
		return true
	}
	trace.Printf("Lines, select, invalid index: %d", i)
	return false
}

func (this *TLines) GetSelected() *TLine {
	return this.Get(this.SelectedI)
}

// Returns 'nil' if the index is invalid.
func (this *TLines) Get(i uint16) *TLine {
	if i >= this.Len() {
		// b //
		var s string
		if i == K.UNSET {
			s = "unset"
		} else {
			s = "invalid"
		}
		// e //
		trace.Printf("Lines, index is %s: %d/%d", s, i, this.Len())
		return nil
	}
	return &this.Sl[i]
}

func (this *TLines) Len() uint16 {
	return uint16(len(this.Sl))
}

func (this *TLines) Last() *TLine {
	return &this.Sl[len(this.Sl)-1]
}

func (this *TLines) TraceSelected(tab string) {
	if p := this.GetSelected(); p != nil {
		trace.Printf("%slines.ISelected: %d/%d (%d) => '%s'", tab, this.SelectedI, this.Len(), this.OldSelectedI, p.Text)
	}
}

//////////////////////////////////////////////////////////////////////////////h1
//	StringArray

func (this *TStringArray) Get(i uint16) string {
	if i < uint16(len(this.Sl)) {
		return this.Sl[i]
	}
	// var v0 string
	// if this.Len() > 0 {
	// 	v0 = this.sl[0]
	// }
	trace.Printf("---------- ERROR with array: index %d is out of range, len is %d", i, this.Len())
	mediaplayer.Stop()
	return this.Sl[i] // OOPS
	// return PF_ERROR
}

func (this *TStringArray) Append(s string) uint16 {

	this.Sl = append(this.Sl, s)
	return uint16(len(this.Sl))
}

func (this *TStringArray) Reset() {

	this.Sl = nil
}

func (this *TStringArray) Len() uint16 {

	return uint16(len(this.Sl))
}

type TLines struct {
	Sl           []TLine
	SelectedI    uint16
	OldSelectedI uint16
	Counter      uint16
}

type TLine struct {
	Text           string
	Normal         string
	Selected       string
	Active         string
	SelectedActive string
	KeyI           uint16
	IsFolder       bool
}

type TStringArray struct {
	Sl []string
}

// const (
// 	K.UNSET       uint16 = 65535
// 	NEVERSET    uint16 = 65534
// 	OUT_OF_PAGE uint16 = 65535
// 	UNDEF              = "UNDEFINED"
// 	K.UNSET_S            = "K.UNSET"
// 	NONE               = "NONE"
// )
