package audiofiles

import (
	"fmt"
	"goatplayer/internal/trace"
	"testing"
)

func TestAF(t *testing.T) {
	t.Chdir("../..")
	defer trace.Fd.Close()
	defer trace.FdErr.Close()

	// musicscanner.InitMusicScanner()
	MusicDir = "/home/alex/Music"
	// err := CheckDb()
	// if err != nil {
	// 	t.Error("error")
	// }

	var dbIndexes TDbIndexes
	dbIndexes.AppendIndex(10)
	dbIndexes.AppendIndex(20)
	dbIndexes.AppendIndex(30)
	dbIndexes.AppendIndex(40)
	fmt.Println(dbIndexes)
	ok := dbIndexes.DeleteIndex(6)
	fmt.Println(dbIndexes, ok)
}
