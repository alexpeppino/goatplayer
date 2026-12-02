package main

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/equsettings"
	"goatplayer/internal/mediaplayer"
	"goatplayer/internal/settinger"
	"goatplayer/internal/small/typedef"
	"goatplayer/internal/stylist"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"goatplayer/internal/view"
	"os"
)

// GEqualizer, 10 sets, user can modify graphically gains value, or the name of the set with line command "set name=..." when the equalizer window is on. Values saved to json file. No initial values.
type GEqualizer struct {
	Goat
	equSets []equsettings.TEquset
}

func newEqualizer(name string) *GEqualizer {
	this := &GEqualizer{}
	this.Goat.outer = this
	this.Goat.ini(name)
	this.header = view.MakeHeader(this.capitalizedName)
	this.addCommands()
	this.keys.ActiveI = 0
	return this
}

func (this *GEqualizer) UseDefaultValues() {}

// LoadConfig
func (this *GEqualizer) LoadConfig() string {
	filename := this.makeJsonFilename()
	var answer string
	if _, err := os.Stat(filename); err == nil {
		trace.Println(this.t, "load config, file exists")
		answer = "Equalizer: config file exists; load config file."
		this.loadConfig(&this.equSets)
	} else {
		trace.Println(this.t, "load config, file does not exist")
		answer = "Equalizer: config file does not exist; use default values and save config file."
		this.equSets = equsettings.UseDefaultEqusets()
		this.saveConfig(this.equSets, true)
	}
	return answer
}

func (this *GEqualizer) SaveConfig() {
	this.saveConfig(this.equSets, true)
}

// func (this *GEqualizer32) getActiveEquset() *tEquset32 {
// 	return &this.equSets[this.keys.SelectedI]
// }

func (this *GEqualizer) terminate() {
	// this.saveConfig(this.equSets, true)
}

func (this *GEqualizer) execCommandLine() {
	trace.Println(this.t, "exec command")
	this.prepare(true)
	this.printWindow()
}

func (this *GEqualizer) prepare(reset bool) {
	trace.Println(this.t, "prepare")

	var iLine uint16
	if reset {
		this.keys.ActiveI = 0
	}
	this.keys.Sl = nil
	this.window.Lines.Sl = nil
	this.header = view.MakeHeader(this.capitalizedName)

	for i := range len(this.equSets) {
		equSet := &this.equSets[i]
		st := fmt.Sprintf(" %s", equSet.Name)
		// st := fmt.Sprintf(" %-20s %s", equSet.Name, equSet.GetSignature())
		this.keys.Append(&table.TKey{Value: equSet.Name, LineI: iLine})
		this.window.Lines.Append(&table.TLine{
			Text:           st,
			Normal:         this.window.GetBorderedText(st, stylist.Normal),
			Selected:       this.window.GetBorderedText(st, stylist.NormalSel),
			SelectedActive: equSet.Name,
			KeyI:           iLine})
		iLine++
	}
}

func (this *GEqualizer) editSelected() {
	trace.Println(this.t, "open selected")

	if settingsGoat.EqualizerEditor.GetValueS() == settinger.SIMPLE ||
		this.window.GetPageHeight() < 24 || this.window.GetPageWidth() < 98 {
		// simple
		equsetEditor2Goat.preparex(this.keys.SelectedI, true)
		equsetEditor2Goat.setActiveAndPrint()
	} else {
		equsetEditorGoat.preparex(this.keys.SelectedI, true)
		equsetEditorGoat.printEmptyPage()
		equsetEditorGoat.setActiveAndPrint()
	}

}

func (this *GEqualizer) close() {
	playerGoat.setActiveAndPrint()
}

func (this *GEqualizer) useSelected() {
	trace.Println(this.t, "use selected")
	activeEqualizer = this.name
	this.keys.ActiveI = this.keys.SelectedI
	this.printWindow()
	mediaplayer.AudiofilterRemoveAll()
	mediaplayer.AudiofilterAdd(this.makeEqusetString(false))
	this.setActiveAndPrint()
	updateSettingsLine()
	printSettingsLine()
}

func (this *GEqualizer) addCommands() {
	this.cmms = append(this.cmms,
		typedef.TCommand{Key: K.ESC, Desc: "Close", Func: this.close},
		typedef.TCommand{Key: K.ARROW_UP, Desc: "Select previous", Func: this.SelectPrev},
		typedef.TCommand{Key: K.ARROW_DOWN, Desc: "Select next", Func: this.SelectNext},
		typedef.TCommand{Key: K.ENTER, Desc: "Edit selected", Func: this.editSelected},
		typedef.TCommand{Key: "S", Desc: "Save data to file", Func: func() { this.saveConfig(this.equSets, true) }},
		typedef.TCommand{Key: K.SPACE, Desc: "Use selected equset", Func: this.useSelected},
	)

	this.window.ContextCmms = append(this.window.ContextCmms,
		typedef.TCommand{Key: K.SPACE, Desc: "Use this equset", Func: this.useSelected},
		typedef.TCommand{Key: K.ENTER, Desc: "Make 10 bands, octave 1.0", Func: func() { this.equSets[this.keys.SelectedI].Make10() }},
		typedef.TCommand{Key: K.ENTER, Desc: "Make 32 bands, octave 0.3", Func: func() { this.equSets[this.keys.SelectedI].Make32() }},
		typedef.TCommand{Key: K.ENTER, Desc: "Make 10 bands, q-factor 1.4", Func: func() { this.equSets[this.keys.SelectedI].Make10Q() }},
		typedef.TCommand{Key: K.ENTER, Desc: "Make 32 bands, q-factor 4.3", Func: func() { this.equSets[this.keys.SelectedI].Make32Q() }},
		typedef.TCommand{Key: K.ENTER, Desc: "Make gain 0", Func: func() { this.equSets[this.keys.SelectedI].MakeGain0() }},
		typedef.TCommand{Key: K.ENTER, Desc: "Edit this equset", Func: this.editSelected},
	)
}

func (this *GEqualizer) makeEqusetStringOneFreq(iEquset, iFreq uint16) string {
	equSet := &this.equSets[iEquset]

	return fmt.Sprintf("@e%d:equalizer=f=%d:t=%s:w=%s:g=%.2f",
		iFreq,
		equsettings.Freq32[iFreq],
		equSet.Freqs[iFreq].GetWidthChar(),
		equSet.Freqs[iFreq].GetWidth(),
		float32(equSet.Freqs[iFreq].Gain)/100)
	// return fmt.Sprintf("@e%d:equalizer=f=%d:t=q:w=1:g=%.2f", iFreq, equsettings.Freq32[iFreq], float32(equSet.Freqs[iFreq].Gain)/100)
}

func (this *GEqualizer) makeEqusetString(addAF bool) string {
	var st string
	if this.keys.ActiveI == K.UNSET {
		return ""
	}
	equSet := &this.equSets[this.keys.ActiveI]
	nFreqs := len(equSet.Freqs)
	if addAF {
		st += "--af="
	}
	for iFreq := range nFreqs {
		// if e.Gains[j] != 0 {

		st2 := fmt.Sprintf("@e%d:equalizer=f=%d:t=%s:w=%s:g=%.2f",
			iFreq,
			equsettings.Freq32[iFreq],
			equSet.Freqs[iFreq].GetWidthChar(),
			equSet.Freqs[iFreq].GetWidth(),
			float32(equSet.Freqs[iFreq].Gain)/100)

		// trace.Println("equstr:", st2)
		st += st2
		if iFreq < nFreqs-1 {
			st += ","
			// }
		}
	}
	return st
}

/*
ffmpeg -i input.mp3 -af "equalizer=f=FREQUENCY:width_type=TYPE:width=WIDTH:g=GAIN" output.mp3

f (Frequency): Specifies the center frequency in Hz. This is the exact frequency you want to target (e.g., f=1000 for 1 kHz).
width_type (Optional): Defines how the bandwidth (width) is measured. Common options include:

    h: Hz (default)
    q: Q-factor (higher Q means narrower bandwidth)
    o: Octaves

width (Bandwidth): Sets the width of the band around the center frequency. If width_type is set to h (Hz), a value of 200 means the filter affects frequencies roughly 100 Hz above and below the center frequency.
g (Gain): Sets the amplification or attenuation in dB. Positive values boost the frequency (e.g., g=6 for +6 dB), while negative values cut it (e.g., g=-10 for -10 dB).

Configuration Examples
Example 1: Boosting Mid-Range Frequencies

To boost the 1000 Hz frequency by 6 dB with a bandwidth of 200 Hz, use the following command:

ffmpeg -i input.wav -af "equalizer=f=1000:width_type=h:width=200:g=6" output.wav

Example 2: Attenuating Low-End Hum (Bass Cut)

To reduce a muddy low-frequency hum at 60 Hz by 12 dB using a narrow Q-factor of 2:

ffmpeg -i input.wav -af "equalizer=f=60:width_type=q:width=2:g=-12" output.wav

Example 3: Combining Multiple Equalizer Filters

You can chain multiple equalizer filters together, separated by commas, to target multiple frequencies at once. This example boosts the bass at 100 Hz and cuts the harsh treble at 4000 Hz:

ffmpeg -i input.wav -af "equalizer=f=100:width_type=h:width=50:g=4,equalizer=f=4000:width_type=h:width=500:g=-6" output.wav

https://salivity.github.io/ffmpeg/article/configure-f-fmpeg-equalizer-frequency-bandwidth-gain
*/

/*
https://ffmpeg.org/ffmpeg-filters.html#equalizer
*/
