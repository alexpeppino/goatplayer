package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/trace" /*d*/
	"log"
	"os/exec"
)

var MPV_SOCKET string = "--input-ipc-server=/tmp/" + mediaplayer.SocketName

const MPV_NO_TERM string = "--no-terminal"
const MPV_NO_AUDIO_DISPLAY string = "--no-audio-display"

func PlayAudiofile(filename string) {
	var start, end, speed, pitch string
	if ui_pl.startPoint != 0 {
		start = fmt.Sprintf("--start=%.2f", float32(ui_pl.startPoint)/100.0)
		ui_pl.startPoint = 0
	}
	// if Play.isEditor {
	// 	line := &Play.data.sl[Play.keys.ActiveI]
	// 	if line.start != 0 {
	// 		start = fmt.Sprintf("--start=%.2f", float32(line.start)/100)
	// 	}
	// 	if line.end != 0 && line.end > line.start {
	// 		end = fmt.Sprintf("--end=%.2f", float32(line.end)/100)
	// 	}
	// 	if line.speed != 0 {
	// 		speed = fmt.Sprintf("--speed=%.2f", float32(line.speed)/100)
	// 	}
	// }
	trace.PrintfError("speed is %s", playerGoat.cfg.speed.StrValue)

	if speed == "" {
		speed = "--speed=" + playerGoat.cfg.speed.StrValue
	}
	trace.PrintfPlayer("speed parameter is '%s'", speed)

	if secsArg != "" {
		end = "--end=" + secsArg
	} else {
		secs := settingsGoat.Seconds.GetValueS()
		if secs != "0" {
			end = "--end=" + secs
		}
	}

	if !Set.AudioPitchCorrection.Value {
		pitch = "--audio-pitch-correction=no"
	}

	equsetString := equalizerGoat.makeEqusetString(true)

	var parameters []string
	parameters = append(parameters,
		filename,
		// "--speed="+ui_pl.Speed,
		"--volume="+ui_pl.Volume,
		start,
		end,
		speed,
		equsetString,
		MPV_NO_TERM,
		pitch,
		// "--idle=yes",
		MPV_NO_AUDIO_DISPLAY,
		MPV_SOCKET)
	// for i := range parameters { /*c*/
	// trace.Player("-- %2d  %s", i, parameters[i])
	// } /*c*/

	trace.PrintfPlayer("<<< before >>>")
	_, err := exec.Command("mpv", parameters...).Output()
	trace.PrintfPlayer("<<< after >>>")
	// _, err := exec.Command("mpv",
	// 	name,
	// 	"--speed="+ui_pl.Speed,
	// 	"--volume="+ui_pl.Volume,
	// 	start, end,
	// 	Equalizer.GetEqusetString(K.UNSET, true),
	// 	MPV_NO_TERM,
	// 	pitch,
	// 	// "--idle=yes",
	// 	MPV_NO_AUDIO_DISPLAY,
	// 	MPV_SOCKET).Output()

	//!
	if err != nil {
		log.Print(err)
		// trace.Printf(string(out))
		// trace.Printf(err.Error())
		// dump.TraceAndReportError("PlayFile/exec.Command mpv", false)
	}

	// output := string(out[:])
	// fmt.Println("output: ", output)
}

// Goroutine.
func Player_go(signalToStart chan uint16) {
	for {
		trace.PrintfPlayer("waiting for signalToStart")
		<-signalToStart
		trace.PrintfPlayer("start")
		ui_pl.playerIsWaiting = false
		ui_pl.playlistHasChanged = false
		if pl_ft.filetimeIsWaiting {
			//	Start fileTime
			pl_ft.signal <- 1
		}
		for {
			//	Stop playing ?
			if ui_pl.stopPlaying {
				break
			}

			/// Play the audio file
			active := playerGoat.keys.GetActive()
			if active == nil {
				break
			}
			trace.PrintfPlayer("before playing %d => %s", playerGoat.keys.ActiveI, active.Value)
			playerGoat.calcPrecDuration()
			// pl_ft.duration = PrintFileDuration(active.Value)
			if activeGoat == &playerGoat.Goat {
				playerGoat.printWindow()
			}

			///////////////////////////////////////////////////
			PlayAudiofile(playerGoat.keys.GetActive().Value)
			///////////////////////////////////////////////////
			// { Audio file has finished playing }

			/// Repeat 1
			if Set.RepeatMode.Pos == K.SET_POS_REPEAT_1 {
				trace.PrintfPlayer("repeat audiofile")
				continue
			}
			/// Stop playing ?
			if ui_pl.stopPlaying {
				playerGoat.keys.ActiveI = K.UNSET
				break
			}
			if ui_pl.playSelectedFile {
				trace.PrintfPlayer("play selected/active file: %d", playerGoat.keys.ActiveI)
				ui_pl.playSelectedFile = false
				ui_pl.playlistHasChanged = false
			} else if ui_pl.playlistHasChanged {
				/// Playlist has changed
				// ActivePL.iActive++
				if playerGoat.keys.ActiveI >= playerGoat.keys.Len() {
					playerGoat.keys.ActiveI = 0
				}
				trace.PrintfPlayer("playlist has changed  active_i= %d", playerGoat.keys.ActiveI)
				ui_pl.playlistHasChanged = false
			} else {
				///	Playlist has not changed
				playerGoat.keys.ActiveI++
				if playerGoat.keys.ActiveI == playerGoat.keys.Len() {
					///	Reached the end of list
					if ui_pl.RepeatList {
						///	Repeat the list
						playerGoat.keys.ActiveI = 0
					} else {
						///	Stop playing
						playerGoat.keys.ActiveI = K.UNSET
						break
					}
				}
				trace.PrintfPlayer("playlist has not changed, iActive set to %d", playerGoat.keys.ActiveI)
			}
			// Play.w.UpdateActiveLines()
			// printPlaylist()
		}
		/// Pause playing
		pl_ft.stop = true
		trace.PrintfPlayer("pause")
		ui_pl.playerIsWaiting = true
	}
}
