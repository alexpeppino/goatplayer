package main

import (
	"encoding/json"
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/linereader/history"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/trace" /*d*/
	"goatplayer/internal/view"
	"os"
)

func (this *gSettings) marshall(filename string, x any) {
	fd, _ := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, K.PERM_OPEN_FILE)
	defer fd.Close()
	by, _ := json.MarshalIndent(x, "", "  ")
	fmt.Fprint(fd, string(by))
}

func (this *gSettings) unmarshall(filename string, x any) {
	by, _ := os.ReadFile(filename)
	// trace.Print("::::::::::::::::::::::::::::: json: %s", string(by))
	json.Unmarshal([]byte(by), &x)
	// trace.Print("set unmarshal:\n%+v", x)
}

func (this *gSettings) SaveSettings() {
	if k := playerGoat.keys.GetActive(); k != nil {
		Set.LastPlayedFile = k.Value
		Set.LastTime = mediaplayer.GetFileTime()
	} else {
		Set.LastPlayedFile = ""
	}
	this.marshall(K.FILE_CONFIG_UIPL, &ui_pl)
	this.marshall(K.FILE_CONFIG_SETS, &Set)
	// this.marshall(K.FILE_SETTINGS_STYLES, &style.AllStyleSettings)
	// this.marshall(K.FILE_SETTINGS_EQU, &Equalizer.EquSets)
}

func (this *gSettings) SaveSettingsPart2() {
	trace.Printf("settings, save settings part 2")
	this.marshall("alias.json", aliases)
	// this.marshall(K.FILE_CONFIG_HISTORY, &history.Items)
}

func (this *gSettings) LoadSettingsPart2() {
	this.unmarshall("alias.json", &aliases)
	this.unmarshall(K.FILE_CONFIG_HISTORY, &history.Items)
	// stylist.ParseColorHexes(false)
	view.SetBordino()
}

func (this *gSettings) LoadSettings() {
	trace.Printf("settings, load from file")
	this.unmarshall(K.FILE_CONFIG_UIPL, &ui_pl)
	this.unmarshall(K.FILE_CONFIG_SETS, &Set)
	// this.unmarshall(K.FILE_SETTINGS_STYLES, &style.AllStyleSettings)
	// trace.Print("Set: %+v", Set)
	// trace.Print("Equalizer.EquSets: %+v", Equalizer.EquSets)
	// Equalizer.keys.ActiveI = this.Equalizer.Pos
}

func (this *gSetSt) GetDesc() string {
	return this.desc
}

func (this *gSetSt) GetValue() string {
	return this.values[this.Pos]
}

func (this *gSetSt) GetAllValues() string {
	var st string
	for i, v := range this.values {
		st += v
		if i < len(this.values)-1 {
			st += " "
		}
	}
	return st
}

func (this *gSetSt) ModifyValue(b bool) {
	if b == true {
		this.Pos++
		if this.Pos >= uint16(len(this.values)) {
			this.Pos = 0
		}
	} else {
		if this.Pos > 0 {
			this.Pos--
		} else {
			this.Pos = uint16(len(this.values) - 1)
		}
	}
	if this._fWhenModified != nil {
		this._fWhenModified()
	}
}

type gSettings struct {
	///
	consoleModeOn          bool
	LastSectionLeftWindow  string
	LastSectionRightWindow string
	LastPlayedFile         string
	LastTime               uint32
	allSettings            []inSet

	RepeatMode gSetSt
	// Shuffle              cSetBo
	// ShowRemainingTime    cSetBo
	Equalizer gSetStEqu
	// ResumeSession       cSetBo
	SleepTime            gSetUi
	AudioPitchCorrection gSetBo
	// MusicBarRune         cSetSt
	Bro1Folding          gSetSt
	Bro2Folding          gSetSt
	OpenInBrowserGoogle  gSetBo
	OpenInBrowserApple   gSetBo
	OpenInBrowserYoutube gSetBo
	// ShowNumbers          cSetBo
	PlaySecs           gSetSt
	BlinkPlaying       gSetBo
	PlayerSelectActive gSetBo
}

type inSet interface {
	GetDesc() string
	GetValue() string
	GetAllValues() string
	ModifyValue(bool)
}

type gSetSt struct {
	// value  string
	values         []string
	desc           string
	Pos            uint16
	_fWhenModified func()
}

type gSetStEqu struct {
	// value  string
	desc           string
	Pos            uint16
	_fWhenModified func()
}

type gSetUi struct {
	// value  uint16
	values []uint16
	desc   string
	Pos    uint16
}

type gSetBo struct {
	Value          bool
	values         [2]string
	desc           string
	_fWhenModified func()
}
