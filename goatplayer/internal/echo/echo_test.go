package echo

import "testing"

func TestEcho(t *testing.T) {
	AddStringWithPos(10, 10, "ciao\n")
	Flush()
}
