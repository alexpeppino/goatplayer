package trace // Single-instance package

import (
	"bytes"
	"fmt"
	"goatplayer/internal/K"
	"log"
	"os"
)

var (
	Fd          *os.File
	FdErr       *os.File
	ErrorBuffer bytes.Buffer
	doPrint     bool
)

func _println(a ...any) {
	if doPrint && Fd != nil {
		fmt.Fprintln(Fd, a...)
	}
}

func _printf(format string, a ...any) {
	if doPrint && Fd != nil {
		fmt.Fprintf(Fd, format, a...)
	}
}

func Start() {
	var err error
	doPrint = true
	Fd, err = os.OpenFile(K.FILE_LOG, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, K.PERM_OPEN_FILE)
	if err != nil {
		Fd, err = os.OpenFile(K.TEST_CHDIR+"/"+K.FILE_LOG, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, K.PERM_OPEN_FILE)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
	}
	FdErr, err = os.OpenFile(K.FILE_ERRLOG, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, K.PERM_OPEN_FILE)
	if err != nil {
		FdErr, err = os.OpenFile(K.TEST_CHDIR+"/"+K.FILE_ERRLOG, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, K.PERM_OPEN_FILE)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
	}
	log.SetOutput(&ErrorBuffer)
	// log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	_println("\n\n\n\n")
}

func Printf(format string, a ...any) {
	_printf(format+"\n", a...)
	// fmt.Fprintf(Fd, tracestyleNormal.Echo(tab()+"   "+format+"\n"), a...)
}

func Println(a ...any) {
	_println(a...)
}

func PrintfGreen(format string, a ...any) {
	_printf(traceStyleGreen.Echo(format+"\n"), a...)
}

func PrintfError(format string, a ...any) {
	_printf(traceStyleError.Echo(format+"\n"), a...)
}

func PrintfGo(format string, a ...any) {
	_printf(traceStyleError.Echo(format+"\n"), a...)
}

func PrintfPlayer(format string, a ...any) {
	_printf(traceStylePlayer.Echo("player, "+format+"\n"), a...)
}

func PrintlnPlayer(a ...any) {
	st := fmt.Sprintln(a...)
	_printf("%s", traceStylePlayer.Echo("player, "+st))
}

func Err(err error) {
	_printf("err: %v\n", err)
}

type gTraceStyle struct {
	textColor int
	// backColor int
	fontStyle string
}

func (this *gTraceStyle) JustTheColor() string {
	return fmt.Sprintf("\x1b[38;5;%dm", this.textColor)
}

func (this *gTraceStyle) Bold(s string) string {
	return K.DC_BOLD + s + K.DC_RESET + tracestyleNormal.JustTheColor()
}

func (this *gTraceStyle) Echo(s string) string {
	s = fmt.Sprintf("\x1b[38;5;%dm", this.textColor) +
		this.fontStyle + s
	if true { //this.font != K.FONT_NORMAL {
		s += K.FONT_RESET
	}
	return s
}

var (
	tracestyleNormal = gTraceStyle{231, K.FONT_NORMAL}
	traceStyleError  = gTraceStyle{3, K.FONT_NORMAL}
	traceStylePlayer = gTraceStyle{6, K.FONT_NORMAL}
	traceStyleGreen  = gTraceStyle{83, K.FONT_NORMAL}
)
