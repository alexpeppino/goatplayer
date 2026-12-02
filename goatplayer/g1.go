package main

import (
	"fmt"
	af "goatplayer/internal/audiofiles"
	"goatplayer/internal/shareddata"
	"goatplayer/internal/term/ctlseqs"
	"goatplayer/internal/term/stty"
	"os"

	"golang.org/x/term"
)

var Term vTerm
var Set gSettings
var ui_pl tUiToPlayer
var pl_ft tPlayerToFiletime

type tUiToPlayer struct {
	signal             chan uint16
	playerIsWaiting    bool
	stopPlaying        bool
	playlistHasChanged bool
	playSelectedFile   bool
	RepeatList         bool
	Volume_i           uint16
	Volume             string
	isVerbose          bool
	startPoint         uint32
}

type tPlayerToFiletime struct {
	signal            chan uint16
	stop              bool
	filetimeIsWaiting bool
	duration          uint32
}

func (this *vTerm) GetTermSize() {
	width, height, _ := term.GetSize(0)
	// fmt.Printf("window resize %d %d %v\n", width, height, err)
	this.ColsN = uint16(width)
	this.RowsN = uint16(height)
	// this.termSize.RowsN = this.RowsN
	// this.termSize.ColsN = this.ColsN
}

type vTerm struct {
	shareddata.TTermSize
}

// type uCommand struct {
// 	key  string
// 	desc string
// 	f    func()
// 	rect *tRect
// }

// func (this *mBasicModel) Reset() {
// 	this.keys.Reset()
// 	this.w.lines.Reset()
// 	this.tableHasChanged = true
// 	this.keys.Counter = 0
// 	this.w.lines.Counter = 0
// 	this.w.iOldPage = K.UNSET
// }

func (this *vTerm) Quit() {
	// if this.doSaveAtQuit {
	// 	PFListsData.SaveDataToFile()
	// 	Set.SaveSettings()
	// 	mpv.Stop()
	// }
	os.Remove("/tmp/echo.sock")
	ctlseqs.MouseOff()
	ctlseqs.TputCNorm()
	stty.EchoOn()
	// Term.Clear()
	// if this.isAltScreenOn {
	// 	this.AltScreenOff()
	// }
	// fmt.Print("\x1b[0;0H")
	if af.DoSortAndSaveAtQuit {
		fmt.Println("Sorting and saving the database...")
		af.SortAudiofiles(af.SortAudiofilesAATT)
		af.SaveDataToFile()
	}
	// if Term.quitMessage != "" {
	// 	fmt.Println(Term.quitMessage)
	// }
	fmt.Println()
	fmt.Println("Bye. Thank you for using GoatPlayer.")
	os.Exit(0)
}

// func player_WakeUp() {
// 	ui_pl.signal <- 1
// }
