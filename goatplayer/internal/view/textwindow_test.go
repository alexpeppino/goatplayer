package view

// import (
// 	"fmt"
// 	"goatplayer/internal/K"
// 	"goatplayer/internal/echo"
// 	"goatplayer/internal/help"
// 	"goatplayer/internal/small/utils"
// 	"goatplayer/internal/style"
// 	"os"
// )

// func testHelp() {
// 	var err error
// 	var w TextWindow
// 	w.Title = "Help page"
// 	w.TRect = TRect{5, 25, 10, 94}
// 	w.frameEcho = MakeFrame(w.TRect, &FrameDouble, w.Title, &style.Normal)
// 	var lines *[]string
// 	var delay uint16 = 400
// 	var width = w.GetPageWidth()

// 	help.Init()
// 	lines, err = help.MakePrintableStrings(K.HELPFILE_BROWSERS, width)
// 	if err != nil {
// 		fmt.Println(err.Error())
// 		os.Exit(1)
// 	}
// 	w.Lines.Make(len(*lines))
// 	for i, line := range *lines {
// 		w.Lines.Sl[i].Normal = line
// 	}

// 	echo.PositionalFlush(w.Top, w.Left, w.frameEcho)
// 	for i := range len(*lines) {
// 		w.FirstLineI = uint16(i)
// 		w.PrintPage()
// 		utils.SleepMilli(delay)
// 	}
// 	w.FirstLineI = 0
// 	w.PrintPage()
// }
