package view

type GAudiofiles struct {
	GWindow
}

func (this *GAudiofiles) GetActivelineIndex() uint16 {
	return 9999
}

func (this *GAudiofiles) MakeActiveline(iLine uint16) string {
	return ""
}

func (this *GAudiofiles) MakeSelActiveline(iLine uint16) string {
	return ""
}

// func (this *GAudiofList) MakeAudiofLine(audiof *audiofiles.TAudiofile) *string {
// 	str1 := style.Normal.EchoStyle(fmt.Sprintf("   %s", audiof.Title), this.GetPageWidth())
// 	return &str1
// }

// func (this *GAudiofList) MakeFolderLine(audiof *audiofiles.TAudiofile) *string {
// 	str1 := style.Folder1.EchoStyle(fmt.Sprintf(" %s · %s", audiof.Artist, audiof.Album), this.GetPageWidth())
// 	return &str1
// }

// func (this *GAudiofList) PrintPage() {
// 	var emptyLine = style.Normal.EchoStyle("", this.GetPageWidth())
// 	var left = this.GetPageLeft()
// 	var iLine uint16
// 	var nLines = this.Lines.Len()
// 	var iActiveline = this.GetActivelineIndex()
// 	for iTRow := this.GetPageTop(); iTRow <= this.GetPageBottom(); iTRow++ {
// 		iLine = this.GetLineIndexByTRow(iTRow)
// 		if iLine < nLines {
// 			if iLine == this.Lines.SelectedI {
// 				if iLine == iActiveline {
// 					echo.AddStringWithPos(iTRow, left, this.MakeActiveline(iLine))
// 				} else {
// 					echo.AddStringWithPos(iTRow, left, this.Lines.Sl[iLine].Selected)
// 				}
// 			} else { // not a selected line
// 				if iLine == iActiveline {
// 					echo.AddStringWithPos(iTRow, left, this.MakeSelActiveline(iLine))
// 				} else {
// 					echo.AddStringWithPos(iTRow, left, this.Lines.Sl[iLine].Normal)
// 				}
// 			}
// 		} else {
// 			echo.AddStringWithPos(iTRow, left, emptyLine)
// 		}
// 	}
// 	var status = fmt.Sprintf(" %02d/%02d ", this.FirstLineI+1, this.Lines.Len())
// 	// var status = fmt.Sprintf(" %02d/%02d ", this.Lines.SelectedI+1, this.Lines.Len())
// 	echo.AddStringWithPos(this.Bottom, this.Right-uint16(len(status))-2, status)
// 	echo.Flush()
// }
