package configurator

import (
	"fmt"
	"goatplayer/internal/K"
	af "goatplayer/internal/audiofiles"
	"goatplayer/internal/commandline"
	"goatplayer/internal/linereader"
	"goatplayer/internal/stylist"
	"goatplayer/internal/term"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"log"
	"os"
	"strings"
)

type IConfigItem interface {
	// LoadConfig uses default values and creates the config file if it does not exist, otherwise loads the file.
	LoadConfig() string
	SaveConfig()
}

var AllItems []IConfigItem

func Append(items ...IConfigItem) {
	AllItems = append(AllItems, items...)
}

// Init
func Init() error {
	trace.Println("---- config")
	stylist.UseDefaultValues()
	view.SetBordino()
	view.PrintHeaderNS("Goat Player")
	var err error

	// Directories
	if err = MakeDirectories(); err != nil {
		return err
	}
	trace.Start()

	// Audiofiles database
	if _, err = os.Stat(K.FILE_AUDIOFILES); err == nil {
		fmt.Println("Audiofile's database exists.")
		LoadAudiofilesData()
	} else {
		fmt.Println("Audiofile's database does not exist.")
		linereader.ReadLine(&linereader.Behaviors.Text, "Enter music library's path:", "")
		fmt.Println()
		af.MusicDir = strings.TrimSuffix(commandline.Line.Text, "/")
		if _, err = os.Stat(af.MusicDir); err != nil {
			return err
		}
		if err = LoadMusicLibrary(); err != nil {
			return err
		}
	}

	// Configuration files
	view.PrintHeaderNS("Configuration files")
	for _, i := range AllItems {
		fmt.Println(i.LoadConfig())
	}

	linereader.PressEnterToContinue()
	term.EndNormalScreen()
	return nil
}

func MakeDirectories() error {
	var err error

	for _, dirName := range []string{K.DIR_CONFIG, K.DIR_DATA, K.DIR_LOG} {
		if _, err = os.Stat(dirName); err != nil {
			fmt.Println("Directory", dirName, "does not exist.")
			if err = os.Mkdir(dirName, K.PERM_DIR); err != nil {
				return err
			}
			fmt.Println("Directory", dirName, "created.")
		}
	}
	return nil
}

func LoadConfig() {
	for _, i := range AllItems {
		i.LoadConfig()
	}
}

func SaveConfig() {
	for _, i := range AllItems {
		i.SaveConfig()
	}
}

func LoadAudiofilesData() {
	err := af.LoadDataFromFile()
	if err != nil {
		log.Fatal(err)
	}
	af.PrepareMpFilenameIndex()
	af.PrepareAllDbIndexes()
	// BrowserWsp1.PrepareContainers(&af.AllDbIndexes)
}

func LoadMusicLibrary() error {
	var err error
	view.PrintHeaderNS("Loading music library from file system...")
	// Reload music library
	af.LoadDataFromFilesystem()
	af.PrepareMpFilenameIndex()
	af.PrepareAllDbIndexes()

	fmt.Println("Saving audiofiles data to file and load from file...")
	af.SaveDataToFile()
	// Save data, reset, load data from file (this is done to check now the integrity of data)
	af.Sl = nil
	if err := af.LoadDataFromFile(); err != nil {
		fmt.Printf("err: %v\n", err)
	}
	af.PrepareMpFilenameIndex()
	af.PrepareAllDbIndexes()

	// if playerGoat != nil {
	// 	playerGoat.resetData()
	// 	playerGoat.resetIndexes()
	// }

	fmt.Println("Audiofile's database length: ", len(af.Sl))

	linereader.PressEnterToContinue()

	return err
}
