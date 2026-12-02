package stty

import "os/exec"

// stty -F /dev/tty -echo
// stty -F /dev/tty echo
// stty -F /dev/tty cbreak min 1

func EchoOff()    { exec.Command("stty", "-F", "/dev/tty", "-echo").Run() }
func EchoOn()     { exec.Command("stty", "-F", "/dev/tty", "echo").Run() }
func CBreakMin1() { exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run() }
