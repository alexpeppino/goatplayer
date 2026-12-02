package main

import (
	"fmt"
	"goatplayer/internal/K"
	a "goatplayer/internal/K/args"
	cl "goatplayer/internal/commandline"
	"goatplayer/internal/configurator"
	lr "goatplayer/internal/linereader"
	"goatplayer/internal/mediaplayer"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/term"
	"goatplayer/internal/term/ctlseqs"
	"goatplayer/internal/term/stty"
	"goatplayer/internal/trace"
)

// goats
var (
	playerGoat        *GBrowser
	browserGoat       *GBrowser
	historyGoat       *GHistory
	propertiesGoat    *GProperties
	selectionGoat     *GSelectionlist
	setGoat           *GSet
	contextGoat       *GContextualMenu
	equalizerGoat     *GEqualizer
	equsetEditorGoat  *GEqusetEditor
	equsetEditor2Goat *GEqusetEditor2
	keybindingsGoat   *GKeybindings
	listGoat          *GList
	settingsGoat      *GSettings
	mpcommandsGoat    *GMpCommands
	mostlistenedGoat  *GMostlistened
	activeGoat        *Goat
)

func goatherdLoop() {
	inputMode = CommandMode
	activeGoat = &playerGoat.Goat
	ctlseqs.AltScreenOn()
	ctlseqs.SetCursorPos(sd.Rows.CommandLine, 0)

	for {
		switch inputMode {
		case KeyMode:
			// read key
			trace.Printf("--- active goat is %s, waiting for input key", activeGoat.name)
			lr.ReadKey()
			key := lr.Key
			// fmt.Println("read key", key)

			switch key {
			case K.F8:
				trace.Println("--- input key is F8, switch to command mode")
				inputMode = CommandMode
				ctlseqs.SetCursorNormal()
				printCommandBoard("$ ")
			default:
				if activeGoat != nil {
					trace.Printf("--- active goat is %s, input key is %v", activeGoat.name, lr.GetKeyName(key))
					// flashCommandLineMessage(&key)
					var done bool
					if !ui_pl.playerIsWaiting {
						for i := range len(playCommands) {
							cmm := &playCommands[i]
							if cmm.Key == key {
								cmm.Func()
								done = true
								break
							}
						}
					}
					if !done {
						for i := range len(activeGoat.cmms) {
							cmm := &activeGoat.cmms[i]
							if cmm.Key == key {
								cmm.Func()
								break
							}
						}
					}
				}
			}
		case CommandMode:
			// read line
			if doReadCommand {
				trace.Printf("--- calling line reader: read command line")
				lr.ReadLine(nil, "", "")
				trace.Printf("--- line reader returned text '%v'", lr.GetKeyName(cl.Line.Text))
			}
			doReadCommand = true

			trace.Printf("--- command is '%v', set active goat", cl.Line.Command)
			switch cl.Line.Command {
			case K.F8, K.ALT_K:
				trace.Printf("--- key is F8, switch to key mode")
				ctlseqs.SetCursorInvisible()
				inputMode = KeyMode
				printCommandBoard(" [ Key Mode ]")
				printSettingsLine()
				goto nextIter
			case "z":
				flashMessage("ciao")
				lr.ReadLine(&lr.Behaviors.Text, "text:", "")
				flashTimingMessage(&cl.Line.Text)
			case a.RELOAD:
				term.StartNormalScreen()
				configurator.LoadMusicLibrary()
				term.EndNormalScreen()
			case a.TAGSET:
				activeGoat = &propertiesGoat.Goat
			case a.SET:
				activeGoat = &setGoat.Goat
			case a.HISTORY:
				activeGoat = &historyGoat.Goat
				ctlseqs.SetCursorInvisible()
				inputMode = KeyMode
				printCommandBoard("")
			case a.EQUALIZER:
				activeGoat = &equalizerGoat.Goat
				ctlseqs.SetCursorInvisible()
				inputMode = KeyMode
				printCommandBoard("")
			case a.PLAY:
				activeGoat = &playerGoat.Goat
				ctlseqs.SetCursorInvisible()
				inputMode = KeyMode
				printCommandBoard("")
			case a.VIEW:
				activeGoat = &browserGoat.Goat
				ctlseqs.SetCursorInvisible()
				inputMode = KeyMode
				printCommandBoard("")
			case a.QUIT, "q":
				stty.EchoOn()
				ctlseqs.AltScreenOff()
				mediaplayer.Quit()
				terminateAllGoats()
				// mediaplayer.Conn.Close()
				fmt.Println("bye")
				return
			default:
				inputMode = KeyMode
				activeGoat = &playerGoat.Goat
				goto nextIter
			}
			if activeGoat != nil {
				trace.Printf("--- command mode, active goat is '%s'", activeGoat.name)
				activeGoat.outer.execCommandLine()
			}
			// for {
			// 	for i := range SinglekeyCmm {
			// 		cmm := &SinglekeyCmm[i]

			// 	}
			// }
		}
	nextIter:
	}
}

func setAllGoats() {
	playerGoat = NewPlayerGoat("play")
	browserGoat = NewPlayerGoat("view")
	historyGoat = NewHistory("history")
	propertiesGoat = NewPropertiesGoat("properties")
	selectionGoat = NewSelectionlist("selection list")
	setGoat = NewSetGoat("set")
	contextGoat = NewContexualtMenu("contextual menu")
	equalizerGoat = newEqualizer("equalizer")
	equsetEditorGoat = NewEqusetEditor("equ editor")
	equsetEditor2Goat = NewEqusetEditor2("equ editor 2")
	keybindingsGoat = NewKeybindingsGoat("key bindings")
	listGoat = NewListGoat("lists")
	settingsGoat = newSettingsGoat("settings")
	mpcommandsGoat = newMpCommandsGoat("mp commands")
	mostlistenedGoat = newMostlistenedGoat("most listened")
	mediaplayer.Client = playerGoat
	lr.SelectionGoat = selectionGoat
}

func terminateAllGoats() {
	for _, thisGoat := range allGoats {
		thisGoat.outer.terminate()
	}
}
