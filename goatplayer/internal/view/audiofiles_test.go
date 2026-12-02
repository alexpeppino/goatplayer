package view

// import (
// 	"fmt"
// 	AF "goatplayer/internal/audiofiles"
// 	"goatplayer/internal/echo"
// 	"goatplayer/internal/small/utils"
// 	"goatplayer/internal/style"
// 	"goatplayer/internal/table"
// 	"os"
// 	"strings"
// )

// func testFilelistWindow() {
// 	var w GAudiofList
// 	var lines []string
// 	var delay uint16 = 300
// 	w.Title = "Go's history"
// 	w.TRect = TRect{5, 18, 5, 110}
// 	w.frameEcho = MakeFrame(w.TRect, &FrameLightRounded, w.Title, &style.Normal)
// 	var width = w.GetPageWidth()

// 	lines = strings.Split(text, "\n")
// 	w.Lines.Make(len(lines))
// 	for i, line := range lines {
// 		w.Lines.Sl[i].Normal = style.Normal.EchoStyle(" "+line, width)
// 		w.Lines.Sl[i].Selected = style.Selected.EchoStyle(" "+line, width)
// 	}
// 	echo.PositionalFlush(w.Top, w.Left, w.frameEcho)
// 	var i uint16

// 	w.FirstLineI = 0
// 	for i = range 10 {
// 		w.Lines.SelectedI = i
// 		w.PrintPage()
// 		utils.SleepMilli(delay)
// 	}

// 	for i = range 20 {
// 		w.Lines.SelectedI = i
// 		w.FirstLineI = i
// 		w.PrintPage()
// 		utils.SleepMilli(delay)
// 	}

// 	w.Lines.SelectedI = 8
// 	for range 2 {
// 		for i = range 22 {
// 			w.FirstLineI = i
// 			w.PrintPage()
// 			utils.SleepMilli(delay)
// 		}
// 	}

// 	w.FirstLineI = 0
// 	w.PrintPage()
// 	fmt.Println()
// 	fmt.Println()
// 	// f1(&w)
// }

// func testFilelistWindow2() {
// 	var w GAudiofList
// 	var fields1 = style.StyleBold("F") + "ields"
// 	w.Title = style.Active.EchoStyle("View", 0) + " | " + fields1 + " | Fields2 | Dirs | Properties"
// 	w.TRect = TRect{5, 32, 5, 85}
// 	w.PaddingTop = 1
// 	w.frameEcho = MakeFrame(w.TRect, &FrameLightRounded, w.Title, &style.NormalLight)
// 	var delay uint16 = 300
// 	var width = w.GetPageWidth()
// 	var i uint16
// 	var oldAlbum string

// 	os.Chdir("../..")
// 	AF.LoadDataFromFile()
// 	fmt.Println("AF len:", len(AF.Sl))
// 	for i := range AF.Sl {
// 		audiof := &AF.Sl[i]
// 		if audiof.Artist == "David Bowie" {
// 			if audiof.Album != oldAlbum {
// 				w.Lines.Append(&table.TLine{
// 					Normal: *w.MakeFolderLine(audiof)})
// 			}
// 			// fmt.Println(i, audiof.Title)
// 			w.Lines.Append(&table.TLine{
// 				Normal:   *w.MakeAudiofLine(audiof),
// 				Selected: style.Selected.EchoStyle(audiof.Title, width)})
// 		}
// 		oldAlbum = audiof.Album
// 	}
// 	echo.PositionalFlush(w.Top, w.Left, w.frameEcho)
// 	var br1 = style.Active.EchoStyle("Browser", 0) + style.StyleBold("1")
// 	var br2 = "Browser" + style.StyleBold("2")
// 	var pl = style.StyleBold("P") + "layer"
// 	var sett = style.StyleBold("S") + "ettings"
// 	var he = style.StyleBold("H") + "elp"
// 	echo.PositionalFlush(w.Top-2, w.Left, br1+" | "+br2+" | "+pl+" | "+sett+" | "+he)
// 	w.FirstLineI = 0
// 	w.PrintPage()

// 	w.Lines.SelectedI = 999
// 	w.FirstLineI = 0
// 	w.PrintPage()
// 	utils.SleepMilli(2000)
// 	for i = range uint16(len(w.Lines.Sl)) {
// 		w.FirstLineI = i
// 		w.PrintPage()
// 		utils.SleepMilli(delay)
// 	}
// 	w.FirstLineI = 0
// 	w.PrintPage()
// }

// func f1(w *GAudiofList) {
// 	for range 3 {
// 		fmt.Println()
// 	}
// 	fmt.Printf("w.TRect %+v\n", w.TRect)
// 	fmt.Println("w.Height()", w.Height())
// 	fmt.Println("w.Width()", w.Width())
// 	fmt.Println("w.GetPageHeight()", w.GetPageHeight())
// 	fmt.Println("w.GetPageWidth()", w.GetPageWidth())
// 	fmt.Println("w.GetPageTop()", w.GetPageTop())
// 	fmt.Println("w.GetPageBottom()", w.GetPageBottom())
// 	fmt.Println("w.GetPageLeft()", w.GetPageLeft())
// }

// var text = `Go was conceived in September 2007 by Robert Griesemer, Rob Pike, and Ken Thompson, all
// at Google, and was announced in November 2009. The goals of the language and its accom-
// panying tools were to be expressive, efficient in both compilation and execution, and effective
// in writing reliable and robust programs.
// Go bears a surface similarity to C and, like C, is a tool for professional programmers, achiev-
// ing maximum effect with minimum means. But it is much more than an updated version of
// C. It borrows and adapts good ideas from many other languages, while avoiding features that
// have led to complexity and unreliable code. Its facilities for concurrency are new and efficient,
// and its approach to data abstraction and object-oriented programming is unusually flexible. It
// has automatic memory management or garbage collection.
// Go is especially well suited for building infrastructure like networked servers, and tools and
// systems for programmers, but it is truly a general-purpose language and finds use in domains
// as diverse as graphics, mobile applications, and machine learning. It has become popular as a
// replacement for untyped scripting languages because it balances expressiveness with safety :
// Go programs typically run faster than programs written in dynamic languages and suffer far
// fewer crashes due to unexpected type errors.
// Go is an open-source project, so source code for its compiler, libraries, and tools is freely avail-
// able to anyone. Contributions to the project come from an active worldwide community. Go
// runs on Unix-like systems—Linux, FreeBSD, OpenBSD, Mac OS X—and on Plan 9 and
// Microsoft Windows. Programs written in one of these environments generally work without
// modification on the others.`
