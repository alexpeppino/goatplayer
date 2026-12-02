package stylist

import (
	"fmt"
	"goatplayer/internal/K"
	"os"
	"strings"
	"testing"
)

func TestStyle(t *testing.T) {
	os.Chdir("../..")
	fmt.Println(Normal, NormalSel)
	fmt.Printf("%#v\n", Normal.JustTheColors())
	fmt.Printf("%#v\n", NormalSel.JustTheColors())
	fmt.Println()

	hb := K.CHAR_UPPER_HALF_BLOCK
	text := strings.Repeat(hb, 50)
	fmt.Println(ProgressBar1.EchoStyle(text, 50))

	fmt.Println("-- segments --")
	var segments []TSegment
	segments = append(segments, TSegment{Text: "ciao", Style: Playing})
	segments = append(segments, TSegment{Text: " a tutti come va", Style: FolderBoldItalic})
	segments = append(segments, TSegment{Text: " andate", Style: Normal})
	segments = append(segments, TSegment{Text: " a quel paese", Style: NormalBold})
	segments = append(segments, TSegment{Text: " tutti quanti", Style: Playing})
	fmt.Printf("'%s'\n", EchoSliceUntilWidth(&segments, 43))

	fmt.Println("-- init by func --")
	colorPtr := newTrueColor("#7160d2")
	fmt.Printf("colorPtr: %#v\n", colorPtr)

	fmt.Println("-- columns --")
	segments = nil
	segments = append(segments, TSegment{Text: "andate", Style: NormalRight, Width: 16})
	segments = append(segments, TSegment{Text: "a quel paese", Style: NormalBold, Width: 16})
	segments = append(segments, TSegment{Text: "tutti quanti", Style: Playing, Width: 16})
	fmt.Printf("'%s'\n", EchoSliceColumns(&segments, true))
	fmt.Println("' ^...............^...............^...............")
}
