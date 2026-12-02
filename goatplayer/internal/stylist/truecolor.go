package stylist

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/small/json"
	"goatplayer/internal/trace"
	"os"
)

type GTrueColor struct {
	Hex    string
	defHex string
	red    uint16
	green  uint16
	blue   uint16
}

func newTrueColor(defHex string) *GTrueColor {
	var this GTrueColor
	this.defHex = defHex
	this.Hex = defHex
	colorsList = append(colorsList, &this)
	return &this
}

func (this *GTrueColor) Echo(bg *GTrueColor) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm", this.red, this.green, this.blue, bg.red, bg.green, bg.blue)
}

func (this *GTrueColor) EchoFg() string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", this.red, this.green, this.blue)
}

func (this *GTrueColor) EchoBg() string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", this.red, this.green, this.blue)
}

var colorsList []*GTrueColor

var Colors = struct {
	NormalFg       *GTrueColor
	NormalBg       *GTrueColor
	SelectedBg     *GTrueColor
	SelectedBgBlue *GTrueColor
	ActiveFg       *GTrueColor
	ActiveValueFg  *GTrueColor
	ActiveValueBg  *GTrueColor
	SelActValueFg  *GTrueColor
	NormalLightFg  *GTrueColor
	Folder1Fg      *GTrueColor
	Folder2Fg      *GTrueColor
	Yellow         *GTrueColor
	LightBlue      *GTrueColor
	RedFg          *GTrueColor
	TitleGrey      *GTrueColor
	WhiteBg        *GTrueColor
	DarkGrey       *GTrueColor // border fg
	BlackBg        *GTrueColor
	ProgressBar1   *GTrueColor
	ProgressBar2   *GTrueColor
	RoutineDash    *GTrueColor
	RoutineBg      *GTrueColor
	ArgName        *GTrueColor
	Rossino        *GTrueColor
}{
	NormalFg:       newTrueColor("#F0F0F0"),
	NormalBg:       newTrueColor("#000000"),
	SelectedBg:     newTrueColor("#333333"),
	SelectedBgBlue: newTrueColor("#333355"),
	ActiveFg:       newTrueColor("#8ACC27"),
	ActiveValueFg:  newTrueColor("#272222"),
	ActiveValueBg:  newTrueColor("#DDDDDD"),
	SelActValueFg:  newTrueColor("#A4A5CE"),
	NormalLightFg:  newTrueColor("#888888"),
	Folder1Fg:      newTrueColor("#0D811C"),
	Folder2Fg:      newTrueColor("#DF916F"),
	Yellow:         newTrueColor("#FFFF00"),
	LightBlue:      newTrueColor("#5D5DC8"),
	RedFg:          newTrueColor("#D73639"),
	TitleGrey:      newTrueColor("#BBBBBB"),
	WhiteBg:        newTrueColor("#6F6F6F"),
	DarkGrey:       newTrueColor("#444444"), // border fg
	BlackBg:        newTrueColor("#111122"),
	ProgressBar1:   newTrueColor("#8B0808"),
	ProgressBar2:   newTrueColor("#661111"),
	RoutineDash:    newTrueColor("#6F7CCB"),
	RoutineBg:      newTrueColor("#0C4C4D"),
	ArgName:        newTrueColor("#E49BA4"),
	Rossino:        newTrueColor("#FFAAAA"),
}

type TCfg struct{}

var Cfg TCfg

// UseDefaultValues
func (this *TCfg) UseDefaultValues() {
}

// SaveConfig
func (this *TCfg) SaveConfig() {
	trace.Println("truecolor, save config")
	json.WriteJSON(K.FILE_CONFIG_COLORS, &Colors, true)
}

// LoadConfig and parse hexes.
func (this *TCfg) LoadConfig() string {
	filename := K.FILE_CONFIG_COLORS
	var answer string
	if _, err := os.Stat(filename); err == nil {
		json.ReadJSON(filename, &Colors)
		trace.Println("truecolor, load config, file exists")
		answer = "Colors: config file exists; load config file."
		UseConfigValues()
	} else {
		trace.Println("truecolor, load config, file does not exist")
		answer = "Colors: config file does not exist, use default values and save config file."
		UseDefaultValues()
		this.SaveConfig()
	}
	return answer
}

func UseDefaultValues() {
	for _, color := range colorsList {
		color.ParseHex(true)
	}
}

func UseConfigValues() {
	for _, color := range colorsList {
		color.ParseHex(false)
	}
}

// ParseHex: hex must be a string in the format "#aabbff"
func (this *GTrueColor) ParseHex(useDef bool) {
	var st *string
	if useDef {
		st = &this.defHex
	} else {
		st = &this.Hex
	}
	fmt.Sscanf((*st)[1:3], "%X", &this.red)
	fmt.Sscanf((*st)[3:5], "%X", &this.green)
	fmt.Sscanf((*st)[5:7], "%X", &this.blue)
}
