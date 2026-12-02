package commandline

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/audiofiles"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/trace"
	"os"
	"strings"
	"testing"
)

func TestXxx(t *testing.T) {
	var (
		commandLine string
	)

	parseAndFilterByLastArg := func(st string) {
		commandLine = strings.ReplaceAll(st, "<", K.CHAR_OPEN_PRECISE)
		commandLine = strings.ReplaceAll(commandLine, ">", K.CHAR_CLOSE_PRECISE)
		fmt.Println(commandLine)
		Line.ParseAll(commandLine)
		// utils.DumpJsonOut("command line", CmmLine)
		utils.DumpJsonOut("last arg", Line.GetLastArg())
		// utils.DumpJsonOut("arg before last", CmmLine.GetArgBeforeLast())

		FilterByLastArg()
		fmt.Println("db indexes len is", Line.DbIndexes.Len())
		lastArgName := Line.GetLastArg().Name
		fmt.Printf("----- results after filtering by %s:\n", lastArgName)
		for _, dbIndex := range Line.DbIndexes.Sl {
			audiof := &audiofiles.Sl[dbIndex]
			fmt.Printf("   %04d  %s · %s · %s\n", dbIndex, audiof.Artist, audiof.Album, audiof.Title)
		}
	}

	parseAndFilter := func(st string) {
		fmt.Printf("----- parse and filter '%s'\n", st)
		commandLine = strings.ReplaceAll(st, "<", K.CHAR_OPEN_PRECISE)
		commandLine = strings.ReplaceAll(commandLine, ">", K.CHAR_CLOSE_PRECISE)
		fmt.Println(commandLine)
		Line.Start()
		Line.ParseAll(commandLine)
		Line.Filter()
		for i := range len(Line.Args) {
			arg := &Line.Args[i]
			utils.DumpJsonOut("arg", arg)
		}
		fmt.Printf("----- results after filtering:\n")
		for _, dbIndex := range Line.DbIndexes.Sl {
			audiof := &audiofiles.Sl[dbIndex]
			fmt.Printf("   %04d  %s · %s · %s\n", dbIndex, audiof.Artist, audiof.Album, audiof.Title)
		}
	}

	os.Chdir(K.TEST_CHDIR)
	trace.Start()
	audiofiles.LoadDataFromFile()
	audiofiles.PrepareAllDbIndexes()
	Line.Start()
	fmt.Println("db indexes len is", Line.DbIndexes.Len())

	// parse command
	commandLine = "play "
	ParseOnlyCommand(commandLine)
	fmt.Printf("CmmLine.Command is '%s'\n", Line.Command)
	commandLine = "play"
	ParseOnlyCommand(commandLine)
	fmt.Printf("CmmLine.Command is '%s'\n", Line.Command)

	// parseCmmLine(`p artist=<David Bowie> genre=a:f volume=110 album=best,<Lucio> year=1980:1988 composer title=love,"i love" speed=1.2`)
	// parseCmmLine(`p album=<Songs>,<Other songs>,a:f,best,"best of" speed=2.3`)

	parseAndFilterByLastArg(`p title=disp`)
	parseAndFilter(`p artist=beat speed=1.2 shuffle title=love composer`)
}
