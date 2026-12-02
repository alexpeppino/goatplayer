package main

import (
	"fmt"
	"goatplayer/internal/mediaplayer"
)

func (this *GBrowser) sendSpeedToMpvAndPrint() {
	mediaplayer.SetSpeed(this.cfg.speed.StrValue)
	// flashTimingMessageS(fmt.Sprintf("Speed set to %s", this.cfg.speed.StrValue))
	updateSettingsLine()
	printSettingsLine()
}

func setVolume(s string) {
	ui_pl.Volume = s
	fmt.Sscanf(s, "%d", &ui_pl.Volume_i)
}

func volumePlusV2(x uint16) {
	ui_pl.Volume_i += x
	ui_pl.Volume = fmt.Sprintf("%d", ui_pl.Volume_i)
}

func volumeMinusV2(x uint16) {
	ui_pl.Volume_i -= x
	ui_pl.Volume = fmt.Sprintf("%d", ui_pl.Volume_i)
}

func (this *GBrowser) volumeM2() {
	if ui_pl.Volume_i < 2 {
	}
	volumeMinusV2(2)
	mediaplayer.SetVolume(ui_pl.Volume)
	message := fmt.Sprintf("Volume set to %s", ui_pl.Volume)
	flashTimingMessage(&message)
}

func (this *GBrowser) volumeP2() {
	if ui_pl.Volume_i < 130 {
		volumePlusV2(2)
		mediaplayer.SetVolume(ui_pl.Volume)
		message := fmt.Sprintf("Volume set to %s", ui_pl.Volume)
		flashTimingMessage(&message)
	}
}
