// reference https://austinmorlan.com/posts/chip8_emulator/
package main

import (
	"dovakin0007/chip-8/internal/chip8"
	"dovakin0007/chip-8/internal/platform"
	"time"
	"unsafe"
)

func main() {
	videoScale := 10
	cycleDelay := 4
	romFilename := "Tetris.ch8"
	platform := platform.NewPlatform("Chip-8 Emulator", 64*videoScale, 32*videoScale, 64, 32)
	chip8 := chip8.NewChip8()
	chip8.LoadRom(romFilename)

	videoPitch := int(unsafe.Sizeof(chip8.Video[0])) * 64
	lastCycleTime := time.Now()
	quit := false

	for {
		quit = platform.ProcessEvents(chip8.Keypad[:])
		currentTime := time.Now()

		dt := float32(currentTime.Sub(lastCycleTime).Seconds() * 1000) // ms as float

		if dt >= float32(cycleDelay) {
			lastCycleTime = currentTime
			chip8.Cycle()

			platform.Update(chip8.Video[:], videoPitch)
		}
		if quit {
			break
		}
	}
	defer platform.Destroy()
}
