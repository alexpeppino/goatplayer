package mediaplayer

import (
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/trace"
	"os/exec"
	"strings"
	"time"

	"github.com/dexterlb/mpvipc"
)

var (
	SocketName string
	Conn       *mpvipc.Connection
	Client     IClient
	t          = "mediaplayer"
)

type IClient interface {
	OnEndOfFile()
	OnStartOfFile(newPos uint16)
	MakeEqusetString() string
	GetSpeed() string
}

func makeSocketName() {
	h := time.Now().Hour()
	m := time.Now().Minute()
	s := time.Now().Second()
	SocketName = fmt.Sprintf("mpvsocket%02d%02d%02d", h, m, s)
}

func StartPlaylist(index uint16) {
	makeSocketName()
	trace.PrintlnPlayer("mp, start", SocketName)
	var events = make(chan *mpvipc.Event)
	var stop = make(chan struct{})

	// Starts mpv async.
	go func() {
		_, err := exec.Command(
			"mpv",
			"--speed="+Client.GetSpeed(),
			Client.MakeEqusetString(),
			"--audio-pitch-correction=no",
			"--playlist="+K.FILE_MPV_PLAYLIST,
			"--playlist-start="+utils.Uint2str(index),
			"--loop-playlist=inf",
			"--no-audio-display",
			"--input-ipc-server=/tmp/"+SocketName,
		).Output()
		// trace.Println(string(out))
		if err != nil {
			trace.Println(err.Error())
		}
	}()

	// Tries connecting to mpv every tot milliseconds. When ok, returns.
	go func() {
		for {
			utils.SleepMilli(100)
			trace.PrintlnPlayer("mp, start, new connection")
			Conn = mpvipc.NewConnection("/tmp/" + SocketName)
			err := Conn.Open()
			if err != nil {
				trace.PrintfError("mp, error: %v", err)
			} else {
				trace.PrintlnPlayer("mp, connection is open")
				go Conn.ListenForEvents(events, stop)
				break
			}
		}
		// Conn.Call("observe_property", 1, "speed")

		trace.PrintlnPlayer("START LISTENING TO EVENTS")
		for event := range events {
			switch event.ID {
			case 0:
				// trace.PrintfPlayer("    (%s, %d)", event.Name, event.ID)
				switch event.Name {
				case "end-file":
					trace.PrintlnPlayer("event is: end of file")
					Client.OnEndOfFile()
				case "start-file":
					pos, _ := Conn.Call("get_property", "playlist-pos")
					trace.PrintlnPlayer("event is: start of file, pos: ", pos)
					Client.OnStartOfFile(uint16(pos.(float64)))
				}
			case 1:
				trace.PrintfPlayer("speed changed to %f\n", event.Data.(float64))
			case 2:
				trace.PrintfPlayer("volume changed to %f\n", event.Data.(float64))
			}
		}
	}()
}

func SetEqualization(text string) {
	Conn.Call(text)
}

// set loop-playlist inf|no
// ab-loop
// set loop-file inf|no

func ABLoop()           { Conn.Call("ab-loop") }
func LoopPlaylist()     { Conn.Call("set loop-playlist inf") }
func DontLoopPlaylist() { Conn.Call("set loop-playlist no") }
func LoopFile()         { Conn.Call("set loop-file inf") }
func DontLoopFile()     { Conn.Call("set loop-file no") }
func PlayNext()         { Conn.Call("playlist-next") }
func PlayPrev()         { Conn.Call("playlist-prev") }

// loadlist <url> [<flags>]

// playlist-start
func PlaylistStart(index uint16) {
	_, err := Conn.Call("set", "playlist-start", index)
	if err != nil {
		trace.PrintfError("err: %v", err)
	}
}

func Quit() {
	if SocketName != "" {
		Conn.Call("quit")
	}
}

func LoadFile_AppendPlay(filename string) { Conn.Call("loadfile", filename, "append-play") }
func LoadFile_Append(filename string)     { Conn.Call("loadfile", filename, "append") }
func LoadFile_Replace(filename string)    { Conn.Call("loadfile", filename, "replace") }

// MovePlaylistEntry.
// mpv command: playlist-move <index1> <index2>
func MovePlaylistEntry(index1, index2 uint16) {
	Conn.Call("playlist-move", index1, index2)
}

// ClearPlaylist.
// mpv: "Clear the playlist, except the currently played file."
func ClearPlaylist() {
	trace.PrintlnPlayer("clear playlist")
	Conn.Call("playlist-clear")
}

// ExecCommand, command is a string with words separated by a space.
func ExecCommand(command string) any {
	trace.Println(t, "exec command:", command)
	var aa []any
	for _, value := range strings.Split(command, " ") {
		aa = append(aa, value)
	}
	re, err := Conn.Call(aa...)
	if err != nil {
		trace.PrintfError("%s err: %v", t, err)
	}
	return re

	// pr, pw := io.Pipe()
	// defer pr.Close()
	// cmd := exec.Command("socat", "-", "/tmp/"+SocketName)
	// cmd.Stdin = pr
	// go func() {
	// 	defer pw.Close()
	// 	fmt.Fprintln(pw, command)
	// }()
	// v, _ := cmd.Output()
	// return string(v)
}

func GetABLoop() (uint32, uint32) {
	var a, b uint32
	if Conn != nil {
		value, _ := Conn.Call("get_property", "ab-loop-a")
		switch va := value.(type) {
		case float64:
			a = uint32(va * 100)
		default:
			a = 0
		}
		value, _ = Conn.Call("get_property", "ab-loop-b")
		switch va := value.(type) {
		case float64:
			b = uint32(va * 100)
		default:
			b = 0
		}
	}
	return a, b
}

// Returns a value in 1/100 secs.
func GetFileTime() uint32 {
	if Conn != nil {
		value, _ := Conn.Call("get_property", "playback-time")
		switch va := value.(type) {
		case float64:
			return uint32(va * 100)
		default:
			return 0
		}
	}
	return 0
	// value, _ = strings.CutSuffix(value, "\n")

	// trace.Print("file time value: %s", value)
	// if value == "" {
	// 	return 0
	// }
	// res := tMpvJson{}
	// json.Unmarshal([]byte(value), &res)
	// // trace.Print("file time res: %v", res)
	// return uint32(res.Data * 100)
}

// {"data":8.567633,"request_id":0,"error":"success"}
// str="{ \"command\": [\"get_property\", \"playback-time\"] }"

func SetProperty(p, v string) {
	ExecCommand(fmt.Sprintf("{ \"command\": [\"set_property\", \"%s\", \"%s\"] }", p, v))
}

// af remove @e$equ_active_freq
// af add @e$equ_active_freq:equalizer=f=${equ_freqs[equ_active_freq]}:t=q:w=1:g=$(Equ_GetActiveValue)"

func AudiofilterRemove(s string) {
	trace.Printf("remove audio filter: '%s'", s)
	ExecCommand("af remove " + s)
}

func AudiofilterRemoveAll() {
	trace.Printf("remove all audio filters")
	ExecCommand("af remove @e0,@e1,@e2,@e3,@e4,@e5,@e6,@e7,@e8,@e9")
}

func AudiofilterAdd(s string) {
	trace.Printf("add audiofilter '%s'", s)
	ExecCommand("af add " + s)
}

func SetSpeed(value string) {
	ExecCommand("set speed " + value)
}

func SetVolume(s string) {
	ExecCommand("set volume " + s)
}

func Stop() {
	trace.Printf("call mpv: stop")
	ExecCommand("stop")
}

func CyclePause() {
	trace.Printf("call mpv: cycle pause")
	ExecCommand("cycle pause")
	// Play.isPaused = !Play.isPaused
	// Display.AddLineToPrint(1, 4, "").Flush()
}

func CycleMute() {
	trace.Printf("call mpv: cycle mute")
	ExecCommand("cycle mute")
	// Play.isMuted = !Play.isMuted
	// Display.AddLineToPrint(1, 4, "").Flush()
}

func SeekAbsolute(pos float32) {
	s := fmt.Sprintf("seek %.2f absolute", pos)
	ExecCommand(s)
}

func SeekP5s() {
	ExecCommand("seek 5")
}

func SeekM5s() {
	ExecCommand("seek -5")
}

func SeekP30s() {
	ExecCommand("seek 30")
}

func SeekM30s() {
	ExecCommand("seek -30")
}
