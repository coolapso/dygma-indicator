package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"go.bug.st/serial"
)

type side int

const (
	leftSide side = iota
	rightSide
)

var (
	errNoBoardFound    = errors.New("dygma defy or raise 2 keyboard not found")
	errNoReadAvailable = errors.New("no battery level read")
)

type batteryLevel struct {
	Left  int `json:"left"`
	Right int `json:"right"`
}

type WaybarOutput struct {
	Text       string `json:"text"`
	Tooltip    string `json:"tooltip"`
	Class      string `json:"class,omitempty"`
	Percentage int    `json:"percentage"`
}

func parseBuffer(buff []byte) int {
	v := 0
	for _, b := range buff {
		v = v*10 + int(b-'0')
	}

	return v
}

func getBatteryLevel(port serial.Port, buffer []byte, s side) (int, error) {
	var sideStr string
	switch s {
	case leftSide:
		sideStr = "left"
	case rightSide:
		sideStr = "right"
	}
	if _, err := port.Write([]byte("wireless.battery." + sideStr + ".level\n")); err != nil {
		return 0, err
	}

	n, err := port.Read(buffer)
	if err != nil {
		log.Fatal(err)
	}

	if n < 2 {
		return 0, errNoReadAvailable
	}

	for i := range n {
		if buffer[i] == 32 {
			return parseBuffer(buffer[:i]), nil
		}
	}

	return 0, errNoReadAvailable
}

func openSerialCom(name string) (serial.Port, error) {
	mode := &serial.Mode{
		BaudRate: 9600,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	return serial.Open(name, mode)
}

func main() {
	dev, err := findKeyboardDev()
	if err != nil {
		log.Fatal("Could not find keyboard:", err)
	}

	port, errPort := openSerialCom(dev)
	if errPort != nil {
		log.Fatal(errPort)
	}

	var buff [8]byte
	var level int
	var exit int
	battery := batteryLevel{}

	level, err = getBatteryLevel(port, buff[:], leftSide)
	if err != nil {
		log.Print("failed to get left battery level:", err)
		exit = 1
	}
	battery.Left = level

	level, err = getBatteryLevel(port, buff[:], rightSide)
	if err != nil {
		log.Print("failed to get right battery level:", err)
		exit = 1
	}
	battery.Right = level

	port.Close()

	output := WaybarOutput{
		Text:       fmt.Sprintf("L:%d%% R:%d%%", battery.Left, battery.Right),
		Tooltip:    fmt.Sprintf("Left side: %d%%\rRight side: %d%%", battery.Left, battery.Right),
		Percentage: min(battery.Left, battery.Right),
	}

	if battery.Left < 20 || battery.Right < 20 {
		output.Class = "critical"
	}

	jsonOutput, err := json.Marshal(output)
	if err != nil {
		log.Fatal("failed to marshal json:", err)
	}

	fmt.Println(string(jsonOutput))
	os.Exit(exit)
}
