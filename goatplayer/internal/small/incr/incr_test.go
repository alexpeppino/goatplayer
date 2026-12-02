package incr

import (
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	speed := NewIncr(100, 50, 120, true)
	fmt.Println(speed.StrValue)
	speed.SetValue(53)
	fmt.Println(speed.StrValue)
	speed.SetValueMinus(2)
	fmt.Println(speed.StrValue)
	speed.SetValueMinus(2)
	fmt.Println(speed.StrValue)

	speed2 := NewIncr(125, 50, 200, true)
	fmt.Println("speed", speed)
	fmt.Println("speed2", speed2)
	// speed2.Copy(speed)
	Copy(&speed2, speed)
	speed.SetValue(112)
	fmt.Println("speed", speed)
	fmt.Println("speed2", speed2)
	speed2.SetValue(128)
	fmt.Println("speed", speed)
	fmt.Println("speed2", speed2)

	speed.SetValueByStr("1.234")
	fmt.Println("value by str 1.08 speed", speed)
}
