package main

import (
	"fmt"

	segcalculator "github.com/tuanphuong-dev/twilio-segment-calculator"
)

func main() {
	msg, err := segcalculator.NewSegmentedMessage("Hello from segcalculator!")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("segments:", msg.SegmentsCount())
	fmt.Println("encoding:", msg.EncodingName)
	fmt.Println("chars:", msg.NumberOfCharacters)

	// Output:
	// segments: 1
	// encoding: GSM-7
	// chars: 22
}
