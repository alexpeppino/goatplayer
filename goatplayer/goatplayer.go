package main

import (
	"fmt"
	"goatplayer/internal/K"
	af "goatplayer/internal/audiofiles"
	"goatplayer/internal/configurator"
	"goatplayer/internal/kidlists"
	"goatplayer/internal/linereader/history"
	"goatplayer/internal/mediaplayer"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/dura"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/term/ctlseqs"
	"goatplayer/internal/term/stty"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os"
	"os/signal"
	"syscall"
)

type InputMode uint16

const (
	KeyMode InputMode = iota
	CommandMode
)

var (
	inputMode            InputMode
	activeEqualizer      string
	signalToStartPlaying chan uint16
	pos                  uint16
	secsArg              string
	fav                  af.TDbIndexes
	isTimingPaused       bool
	redrawPlaying        bool
	stopTiming           bool
	doReadCommand        bool = true
	aliases              map[string]string
	countMessages        uint16
	playCommands         []typedef.TCommand
	settingsLine         string
	// SinglekeyCmm         []uCommand
	// countKeyMessages uint16
	// playCommandLine      string
	// useAlias             bool
)

var ciao = "ciao"

func sharedFunc() *string {
	return &ciao
}

func init() {
	// init
	signalToStartPlaying = make(chan uint16)
	aliases = make(map[string]string)
	// Play = &PlayTest
	// Set.InitSettings()
	Set.LoadSettings()
	Set.LoadSettingsPart2()
	ctlseqs.SetTermTitle(TEXT_GOAT)
}

// registerConfig.
func registerConfig() {
	configurator.Append(
		equalizerGoat,
		&stylist.Cfg,
		mpcommandsGoat,
		&history.Cfg)
}

func main() {
	var err error
	getNotifiedOnSigterm()
	prepare()
	setAllGoats()
	registerConfig()
	err = configurator.Init()
	if err != nil {
		fmt.Println("error: ", err)
		stty.EchoOn()
		os.Exit(1)
	}
	view.SetBordino()
	configurator.LoadAudiofilesData()
	setPlayCommands()
	eventStart()
	getNotifiedOnWindowResize()
	goatherdLoop()

	// Exiting...
	stty.EchoOn()
	ctlseqs.AltScreenOff()
	Set.SaveSettingsPart2()
	af.SaveDataToFile()
}

func prepare() {
	sd.TermSize = &Term.TTermSize
	sd.SharedFunc = sharedFunc
	sd.Settings = &Set
	Term.GetTermSize()
	// ctlseqs.ClearScreen()
	stty.CBreakMin1()
	stty.EchoOff()
	setVolume("100")
	Set.RepeatMode.Pos = K.SET_POS_REPEAT_OFF
	setRowIndexes()
}

func setRowIndexes() {
	sd.Rows.Procedure = 0
	sd.Rows.Window = 3
	sd.Rows.Player = Term.RowsN - 6
	sd.Rows.ProgressBar = Term.RowsN - 3
	sd.Rows.Timing = Term.RowsN - 2
	sd.Rows.CommandLine = Term.RowsN - 1
}

// func loadDataFromFileSystem() {
// 	af.LoadDataFromFilesystem()
// 	af.PrepareMpFilenameIndex()
// 	af.PrepareAllDbIndexes()
// }

// func testLinereader() {
// 	stty.EchoOff()
// 	stty.CBreakMin1()
// 	ctlseqs.SetCursorPos(0, 0)

// 	// row, col := ctlseqs.GetCursorPosition()
// 	// fmt.Printf("\n%d %d", row, col)

// 	lr.ReadLine(&lr.Behaviors.Play, "")
// 	fmt.Println("text:", cl.Line.Text)

// 	stty.EchoOn()
// 	os.Exit(0)
// }

func trapWindowResize() {
	Term.GetTermSize()
	if Term.ColsN <= 56 || Term.RowsN <= 16 {
		ctlseqs.ClearScreen()
		fmt.Print("Screen is too small")
		return
	}
	setRowIndexes()
	trace.Println("trap: resize", Term.RowsN, Term.ColsN)
	ctlseqs.ClearScreen()

	activeGoat.outer.prepare(false)
	activeGoat.printWindow()
	if activeGoat != &playerGoat.Goat {
		playerGoat.prepare(false)
	}

	printPlayingBoard()
	printTimingLine()
	updateSettingsLine()
	printSettingsLine()
}

func getNotifiedOnSigterm() {
	chSigTerm := make(chan os.Signal, 1)
	signal.Notify(chSigTerm, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-chSigTerm
		ctlseqs.SetCursorNormal()
		stty.EchoOn()
		ui_pl.stopPlaying = true
		mediaplayer.Stop()
		terminateAllGoats()
		mediaplayer.Conn.Close()
		af.SaveDataToFile()
		ctlseqs.AltScreenOff()
		os.Exit(1)
	}()
}

func getNotifiedOnWindowResize() {
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGWINCH)
		// fmt.Println("waiting for signal...")
		for {
			<-sig
			trapWindowResize()
		}
		// fmt.Println("signal received")
	}()
}

// func printAliases() {}

func eventStart() {
	kidlists.LoadDataFromFile()
	// fmt.Println(PFListsData.sl)
	restorePlayerData()
	// fmt.Println(Play.dbIndexes)
}

// !
func restorePlayerData() {
	// for i := range kidlists.Kidlists {
	// 	row := &kidlists.Kidlists[i]
	// 	if row.Name == kidlists.PLAYER_LIST {
	// 		if dbIndex := af.GetIndexByFilename(row.filename); dbIndex != K.UNSET {
	// 			playerGoat.dbIndexes.AppendIndex(dbIndex)
	// 		}
	// 	}
	// }
}

// func eventQuit() {
// 	stty.EchoOn()
// 	Set.SaveSettingsPart2()
// }

func eventStopPlaying() {
	ctlseqs.SetTermTitle(TEXT_GOAT)
	playerGoat.isEmpty = false
	// PFListsData.SaveDataToFile()
}

const (
	TEXT_GOAT = "Goat Player"
)

func setPlayCommands() {
	playCommands = append(playCommands,
		typedef.TCommand{Key: K.ALT_W, Desc: "Seek -5s", Func: mediaplayer.SeekM5s},
		typedef.TCommand{Key: K.ALT_E, Desc: "Seek +5s", Func: mediaplayer.SeekP5s},
		typedef.TCommand{Key: K.ALT_R, Desc: "Seek -30s", Func: mediaplayer.SeekM30s},
		typedef.TCommand{Key: K.ALT_T, Desc: "Seek +30s", Func: mediaplayer.SeekP30s},
		typedef.TCommand{Key: K.ALT_Z, Desc: "Set speed -0.01", Func: func() {
			if playerGoat.cfg.speed.SetValueMinus(1) {
				playerGoat.sendSpeedToMpvAndPrint()
			}
		}},
		typedef.TCommand{Key: K.ALT_U, Desc: "Set speed +0.01", Func: func() {
			if playerGoat.cfg.speed.SetValuePlus(1) {
				playerGoat.sendSpeedToMpvAndPrint()
			}
		}},
		typedef.TCommand{Key: K.ALT_I, Desc: "Set speed 1.00", Func: func() {
			playerGoat.cfg.speed.SetNormalValue()
			playerGoat.sendSpeedToMpvAndPrint()
		}},
		typedef.TCommand{Key: K.ALT_O, Desc: "Set volume -2", Func: playerGoat.volumeM2},
		typedef.TCommand{Key: K.ALT_P, Desc: "Set volume +2", Func: playerGoat.volumeP2},
		typedef.TCommand{Key: K.ALT_A, Desc: "Pause / unpause", Func: playerGoat.pause},
		typedef.TCommand{Key: K.ALT_B, Desc: "AB loop", Func: func() {
			mediaplayer.ABLoop()
			a, b := mediaplayer.GetABLoop()
			// flashMessage("AB loop")
			if a > 0 {
				playerGoat.loopA = dura.FormatWithCents(a)
			} else {
				playerGoat.loopA = ""
			}
			if b > 0 {
				playerGoat.loopB = dura.FormatWithCents(b)
			} else {
				playerGoat.loopB = ""
			}
		}},
		typedef.TCommand{Key: K.ALT_Y, Desc: "Play prev", Func: mediaplayer.PlayPrev},
		typedef.TCommand{Key: K.ALT_X, Desc: "Play next", Func: mediaplayer.PlayNext},
		typedef.TCommand{Key: K.ALT_M, Desc: "Mute / unmute", Func: playerGoat.mute})
}
