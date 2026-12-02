package main

import (
	"goatplayer/internal/echo"
	sd "goatplayer/internal/shareddata"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/stylist"
)

func updateSettingsLine() {
	var seg []stylist.TSegment
	seg = append(seg,
		stylist.TSegment{Text: " speed ", Style: stylist.NormalLightSel2},
		stylist.TSegment{Text: playerGoat.cfg.speed.StrValue, Style: stylist.TimingSel2},
		stylist.TSegment{Text: " · volume ", Style: stylist.NormalLightSel2},
		stylist.TSegment{Text: ui_pl.Volume, Style: stylist.TimingSel2},
		stylist.TSegment{Text: " · equ ", Style: stylist.NormalLightSel2},
		stylist.TSegment{Text: equalizerGoat.getActiveEquset().Name, Style: stylist.TimingSel2},
	)
	settingsLine = stylist.EchoSliceUntilWidth(&seg, sd.TermSize.ColsN)
}

func printSettingsLine() {
	echo.AddStringWithRowI(sd.Rows.CommandLine, settingsLine)
	echo.FlushRestoringCursor()
}

func flashMessage(message string) {
	flashTimingMessage(&message)
}

func flashTimingMessage(message *string) {
	s := stylist.Timing.EchoWidth(Term.ColsN-1, " "+*message)
	echo.AddStringWithRowI(sd.Rows.Timing, s)
	echo.FlushRestoringCursor()
	// fmt.Printf("\r %s", *message)
	countMessages++
	// trace.Printf("flash message, counter increased to %d", countMessages)
	isTimingPaused = true
	go func() {
		utils.SleepMilli(1500)
		if countMessages > 0 {
			countMessages--
			// trace.Printf("flash message, counter decreased to %d", countMessages)
		}
		if countMessages == 0 {
			isTimingPaused = false
		}
	}()
}

// func flashCommandLineMessage(message *string) {
// 	s := style.BorderTitle.EchoWidth(Term.ColsN-1, " "+lr.GetKeyName(*message))
// 	echo.AddStringWithRowI(sd.Rows.CommandLine, s)
// 	echo.FlushRestoringCursor()
// 	// fmt.Printf("\r %s", *message)
// 	countKeyMessages++
// 	go func() {
// 		utils.SleepMilli(1000)
// 		countKeyMessages--
// 		if countKeyMessages == 0 {
// 			echo.AddStringWithRowI(sd.Rows.CommandLine, style.Normal.EchoWidth(Term.ColsN, " "))
// 			echo.FlushRestoringCursor()
// 		}
// 	}()
// }

func printCommandBoard(message string) {
	message = " "
	utils.AdjustWidth(&message, Term.ColsN)
	echo.AddStringWithPos(sd.Rows.CommandLine, 0, message)
	echo.FlushRestoringCursor()
}
