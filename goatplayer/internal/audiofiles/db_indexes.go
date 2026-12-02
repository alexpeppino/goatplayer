package audiofiles

import (
	"goatplayer/internal/trace"
	"slices"
	"sort"
)

type TDbIndexes struct {
	Sl []uint16
}

func (this *TDbIndexes) Len() uint16 {
	return uint16(len(this.Sl))
}

func (this *TDbIndexes) AppendIndex(dbIndex uint16) {
	this.Sl = append(this.Sl, dbIndex)
}

func (this *TDbIndexes) InsertIndex(pos int, dbIndex uint16) {
	this.Sl = slices.Insert(this.Sl, pos, dbIndex)
}

func (this *TDbIndexes) DeleteIndex(pos uint16) bool {
	trace.Println("db indexes, delete index at pos", pos)
	if pos >= this.Len() {
		return false
	}
	this.Sl = slices.Delete(this.Sl, int(pos), int(pos)+1)
	return true
}

func (this *TDbIndexes) ClearSlice() {
	this.Sl = nil
}

func (this *TDbIndexes) SortSlice(f f_int_int_bool) {
	sort.Slice(this.Sl, f)
}

func (this *TDbIndexes) MakeSliceByFilter(filter f_audiof_bool) {
	// trace.Begin("MakeSliceByFilter")
	this.Sl = nil
	for i := range Sl {
		if filter(&Sl[i]) {
			// trace.Print("valid %d %s", i, AF.Sl[i].title)
			this.Sl = append(this.Sl, uint16(i))
		}
	}
	// trace.End()
}

// CopyFrom copies that.Sl to Sl.
func (this *TDbIndexes) CopyFrom(that *TDbIndexes) {
	this.Sl = make([]uint16, len(that.Sl))
	copy(this.Sl, that.Sl)
}
