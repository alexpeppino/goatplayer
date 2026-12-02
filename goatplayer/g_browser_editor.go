package main

import "goatplayer/internal/trace"

func (this *GBrowser) appendDbIndex(dbIndex uint16) {
	trace.Println(this.t, "add db index to list", dbIndex)
	selected := this.keys.SelectedI
	active := this.keys.ActiveI
	this.dbIndexes.AppendIndex(dbIndex)
	this.prepare(true)
	this.keys.SelectedI = selected
	this.keys.ActiveI = active
	this.window.FirstLineI = active
}

func (this *GBrowser) moveSelectedUp() {
	trace.Println(this.t, "move selected up")

	selected := this.keys.SelectedI
	if selected == 0 {
		return
	}
	firstLine := this.window.FirstLineI
	active := this.keys.ActiveI
	this.dbIndexes.Sl[selected], this.dbIndexes.Sl[selected-1] = this.dbIndexes.Sl[selected-1], this.dbIndexes.Sl[selected]

	this.prepare(true)

	this.keys.SelectedI = selected - 1
	if selected == active {
		this.keys.ActiveI = active - 1
	} else if selected-1 == active {
		this.keys.ActiveI = active + 1
	} else {
		this.keys.ActiveI = active
	}

	selLine := this.keys.GetSelected().LineI
	// trace.Println(firstLine, selLine)
	if selLine < firstLine {
		this.window.FirstLineI = selLine
	} else {
		this.window.FirstLineI = firstLine
	}

	this.printWindow()
}

func (this *GBrowser) moveSelectedDown() {
	trace.Println(this.t, "move selected down")

	selected := this.keys.SelectedI
	if selected == this.keys.Len()-1 {
		return
	}
	firstLine := this.window.FirstLineI
	active := this.keys.ActiveI
	this.dbIndexes.Sl[selected], this.dbIndexes.Sl[selected+1] = this.dbIndexes.Sl[selected+1], this.dbIndexes.Sl[selected]

	this.prepare(true)

	this.keys.SelectedI = selected + 1
	if selected == active {
		this.keys.ActiveI = active + 1
	} else if selected+1 == active {
		this.keys.ActiveI = active - 1
	} else {
		this.keys.ActiveI = active
	}

	// if selected line is invisible, changes the value of firstline.
	selLine := this.keys.GetSelected().LineI
	windowHeight := this.WindowHeight()
	// trace.Println(firstLine, selLine, windowHeight)
	if selLine > firstLine+windowHeight {
		this.window.FirstLineI = firstLine + windowHeight + 1
	} else {
		this.window.FirstLineI = firstLine
	}
	// trace.Println(this.window.FirstLineI, selLine, windowHeight)

	this.printWindow()
}

func (this *GBrowser) deleteSelected() {
	trace.Println(this.t, "delete selected")
	this.dbIndexes.DeleteIndex(this.keys.SelectedI)
	this.prepare(true)
	this.playSelected()
	this.printWindow()
}

// func (this *GBrowser) isEditing() bool {
// 	return this.kidlistname != ""
// }
