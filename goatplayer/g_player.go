package main

import (
	"fmt"
	"goatplayer/internal/K"
	af "goatplayer/internal/audiofiles"
	"goatplayer/internal/echo"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/settinger"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/dura"
	"goatplayer/internal/small/incr"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
	"goatplayer/internal/term/ctlseqs"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os"
	"strings"
)

func (this *GBrowser) startPlaying() {
	this.stopPlaying()
	ui_pl.stopPlaying = false
	ui_pl.Volume = "100"
	this.keys.ActiveI = this.cfg.startPos
	go func() {
		signalToStartPlaying <- 1
	}()
	stopTiming = false

	// Print playing audiofiles's line. Print timing line.
	if !this.playingBoardHasStarted {
		go runPlayingBoardUpdater()
	}
}

func (this *GBrowser) playThisView() {
	this.cfg.startPos = this.keys.SelectedI
	playerGoat.cfg = this.cfg
	trace.Println(playerGoat.cfg.speed, this.cfg.speed)
	incr.Copy(&playerGoat.cfg.speed, this.cfg.speed)
	trace.Println(playerGoat.cfg.speed, this.cfg.speed)

	playerGoat.dbIndexes.CopyFrom(&this.dbIndexes)
	playerGoat.prepare(true)
	playerGoat.startPlaying()
}

func (this *GBrowser) stopPlaying() {
	eventStopPlaying()
	// stty.EchoOn()
	// stopTiming = true
	ui_pl.stopPlaying = true
	mediaplayer.Stop()
}

func (this *GBrowser) calcPrecDuration() {
	iActive := this.keys.ActiveI
	if iActive == 0 {
		this.precDuration = 0
		return
	}
	this.precDuration = 0
	for i := range iActive {
		du := af.GetAudiof(this.dbIndexes.Sl[i]).Duration
		this.precDuration += du
	}
	trace.Println(this.t, "calc prec duration:", this.precDuration)
}

func (this *GBrowser) MakeEqusetString() string {
	return equalizerGoat.makeEqusetString(true)
}

func (this *GBrowser) GetSpeed() string {
	return this.cfg.speed.StrValue
}

func (this *GBrowser) OnStartOfFile(newPos uint16) {
	trace.Println(this.t, "on start of file, new pos is", newPos)
	this.keys.ActiveI = newPos
	playerGoat.calcPrecDuration()

	mostlistenedGoat.incr(this.keys.GetActive().DbIndex)
	this.loopA = ""
	this.loopB = ""

	this.printIfActive()
	printPlayingBoard()
}

func (this *GBrowser) OnEndOfFile() {
	trace.Println(this.t, "on end of file")
}

func (this *GBrowser) playListAtSelected() {
	trace.Println(this.t, "play list at selected:", this.keys.SelectedI)
	var text string
	for i := range len(this.keys.Sl) {
		text += this.keys.Sl[i].Value + K.ENTER
	}
	os.WriteFile(K.FILE_MPV_PLAYLIST, []byte(text), 0774)
	mediaplayer.Quit()
	mediaplayer.StartPlaylist(this.keys.SelectedI)
	if !this.playingBoardHasStarted {
		go runPlayingBoardUpdater()
	}
	printPlayingBoard()
	mostlistenedGoat.incr(this.keys.GetSelected().DbIndex)
}

func (this *GBrowser) isThePlayer() bool {
	return this == playerGoat
}

// printPlayingBoard
func printPlayingBoard() {
	var echoText string
	active := playerGoat.keys.GetActive()
	if active == nil {
		return
	}
	audiof := &af.Sl[active.DbIndex]
	// A new audiofile is playing
	redrawPlaying = false
	// ctlseqs.MoveUp(3)
	// fmt.Printf("%s\r", ctlseqs.ERASE_TO_LEFT)
	echoText = view.GetBorderTop("playing")

	var segments []stylist.TSegment
	pos := utils.Uint2str(playerGoat.keys.ActiveI + 1)
	sss := fmt.Sprintf("%s • %s", audiof.Title, audiof.Artist)
	if settingsGoat.Listview.GetValueS() == settinger.FOLDED {
		segments = append(segments,
			stylist.TSegment{Text: "  ▶  ", Style: stylist.Normal, Width: 5},
			stylist.TSegment{Text: sss, Style: stylist.Playing, Width: sd.TermSize.ColsN - 11},
			stylist.TSegment{Text: pos + " ", Style: stylist.NormalLightRight, Width: 4})
	} else {
		segments = append(segments,
			stylist.TSegment{Text: " ▶  ", Style: stylist.Normal, Width: 4},
			stylist.TSegment{Text: sss, Style: stylist.Playing, Width: sd.TermSize.ColsN - 10},
			stylist.TSegment{Text: pos + " ", Style: stylist.NormalLightRight, Width: 4})
	}
	echoText += stylist.EchoSliceColumns(&segments, true)
	// sss := fmt.Sprintf(" ▶ %3d · %s • %s", playerGoat.keys.ActiveI+1, audiof.Title, audiof.Artist)
	// echoText += view.GetBorderedText(sss, style.Playing)

	echoText += view.GetBorderBottom()
	echo.AddStringWithPos(sd.Rows.Player, 0, echoText)
	echo.FlushRestoringCursor()
	ctlseqs.SetTermTitle(fmt.Sprintf("%s  •  %s", audiof.Title, audiof.Artist))
}

// printTimingLine
func printTimingLine() {
	// mediaplayer.GetABLoop()
	time := mediaplayer.GetFileTime()
	active := playerGoat.keys.GetActive()
	if active == nil {
		return
	}
	audiof := &af.Sl[active.DbIndex]
	// timing line
	bar1, perc := dura.FormatPartialAndTotalBoth(time/100, audiof.Duration/100, "")
	bar2, percList := dura.FormatPartialAndTotalBoth((time+playerGoat.precDuration)/100, playerGoat.totDuration/100, "")
	var bar3 string
	if playerGoat.loopA != "" {
		bar3 += " A=" + playerGoat.loopA
	}
	if playerGoat.loopB != "" {
		bar3 += " B=" + playerGoat.loopB
	}
	le := len(bar1) + len(bar2) + len(bar3)
	if bar3 != "" {
		bar3 = stylist.NormalBold.EchoStyle(bar3, 0)
	}
	finalLen := int(Term.ColsN) - le - 4
	var fill string
	if finalLen > 0 {
		fill = strings.Repeat(" ", finalLen)
	}
	echo.AddStringWithRowI(sd.Rows.Timing, stylist.Timing.EchoStyle(fmt.Sprintf(" %s%s %s ", bar1, bar3, fill), 0)+stylist.ProgressBar1.EchoStyle(fmt.Sprintf("%s ", bar2), 0))

	// progress bar
	upperHalfBlock := K.CHAR_UPPER_HALF_BLOCK
	lowerHalfBlock := K.CHAR_LOWER_HALF_BLOCK
	percCols := uint16(perc) * Term.ColsN / 100
	percListCol := uint16(percList) * Term.ColsN / 100
	if percCols < 1 {
		percCols = 1
	}
	if percListCol < 1 {
		percListCol = 1
	}
	if percCols > Term.ColsN {
		percCols = Term.ColsN
	}
	if percListCol >= Term.ColsN {
		percListCol = Term.ColsN - 1
	}
	var segments []stylist.TSegment
	var part1, part2, part3 string

	if percCols <= percListCol {
		part1 = strings.Repeat(upperHalfBlock, int(percCols))
		part2 = strings.Repeat(lowerHalfBlock, int(percListCol-percCols))
		part3 = strings.Repeat(" ", int(sd.TermSize.ColsN-percListCol))
		segments = append(segments,
			stylist.TSegment{Text: part1, Style: stylist.ProgressBar3},
			stylist.TSegment{Text: part2, Style: stylist.ProgressBar2},
			stylist.TSegment{Text: part3, Style: stylist.Normal},
		)
	} else {
		part1 = strings.Repeat(upperHalfBlock, int(percListCol))
		part2 = strings.Repeat(upperHalfBlock, int(percCols-percListCol))
		part3 = strings.Repeat(" ", int(sd.TermSize.ColsN-percCols))
		segments = append(segments,
			stylist.TSegment{Text: part1, Style: stylist.ProgressBar3},
			stylist.TSegment{Text: part2, Style: stylist.ProgressBar1},
			stylist.TSegment{Text: part3, Style: stylist.Normal},
		)
	}
	bar := stylist.EchoSliceColumns(&segments, false)
	echo.AddStringWithRowI(sd.Rows.ProgressBar, bar)
}

// runPlayingBoardUpdater
func runPlayingBoardUpdater() {
	playerGoat.playingBoardHasStarted = true
	for {
		// check signal to stop
		if stopTiming {
			return
		}
		// sleep
		utils.SleepMilli(settingsGoat.TimingDelay.Pos)
		// don't print if
		if isTimingPaused {
			continue
		}
		printTimingLine()
		echo.FlushRestoringCursor()
	}
}
