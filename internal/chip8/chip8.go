package chip8

import (
	"fmt"
	"io"
	"math/rand"
	"os"
	"time"
)

type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Float interface {
	~float32 | ~float64
}

type Chip8 struct {
	Registers  [16]uint8
	Memory     [4096]uint8
	Index      uint16
	Pc         uint16
	Stack      [16]uint16
	Sp         uint8
	DelayTimer uint8
	SoundTimer uint8
	Keypad     [16]uint8
	Video      []uint32
	OpCode     uint16
	Rng        func() uint8
}

type Chip8Func func(chip *Chip8)

const (
	START_ADDRESS         = 0x200
	FONT_SIZE             = 80
	FONTSET_START_ADDRESS = 0x50
	VIDEO_WIDTH           = 64
	VIDEO_HEIGHT          = 32
)

var (
	fontset [FONT_SIZE]uint8 = [80]uint8{
		0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
		0x20, 0x60, 0x20, 0x20, 0x70, // 1
		0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
		0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
		0x90, 0x90, 0xF0, 0x10, 0x10, // 4
		0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
		0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
		0xF0, 0x10, 0x20, 0x40, 0x40, // 7
		0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
		0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
		0xF0, 0x90, 0xF0, 0x90, 0x90, // A
		0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
		0xF0, 0x80, 0x80, 0x80, 0xF0, // C
		0xE0, 0x90, 0x90, 0x90, 0xE0, // D
		0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
		0xF0, 0x80, 0xF0, 0x80, 0x80, // F
	}

	table  [0xF + 1]Chip8Func
	table0 [0xE + 1]Chip8Func
	table8 [0xE + 1]Chip8Func
	tableE [0xE + 1]Chip8Func
	tableF [0x65 + 1]Chip8Func
)

func init() {
	table[0x0] = (*Chip8).Table0
	table[0x1] = (*Chip8).OP1nnn
	table[0x2] = (*Chip8).OP2nnn
	table[0x3] = (*Chip8).OP3xkk
	table[0x4] = (*Chip8).OP4xkk
	table[0x5] = (*Chip8).OP5xy0
	table[0x6] = (*Chip8).OP6xkk
	table[0x7] = (*Chip8).OP7xkk
	table[0x8] = (*Chip8).Table8
	table[0x9] = (*Chip8).OP9xy0
	table[0xA] = (*Chip8).OPAnnn
	table[0xB] = (*Chip8).OPBnnn
	table[0xC] = (*Chip8).OPCxkk
	table[0xD] = (*Chip8).OPDxyn
	table[0xE] = (*Chip8).TableE
	table[0xF] = (*Chip8).TableF

	for i := 0; i <= 0xE; i++ {
		table0[i] = (*Chip8).OPNull
		table8[i] = (*Chip8).OPNull
		tableE[i] = (*Chip8).OPNull
	}

	table0[0x0] = (*Chip8).OP00E0
	table0[0xE] = (*Chip8).OP00EE
	table8[0x0] = (*Chip8).OP8xy0
	table8[0x1] = (*Chip8).OP8xy1
	table8[0x2] = (*Chip8).OP8xy2
	table8[0x3] = (*Chip8).OP8xy3
	table8[0x4] = (*Chip8).OP8xy4
	table8[0x5] = (*Chip8).OP8xy5
	table8[0x6] = (*Chip8).OP8xy6
	table8[0x7] = (*Chip8).OP8xy7
	table8[0xE] = (*Chip8).OP8xyE
	tableE[0x1] = (*Chip8).OPExA1
	tableE[0xE] = (*Chip8).OPEx9E

	for i := 0; i <= 0x65; i++ {
		tableF[i] = (*Chip8).OPNull
	}

	tableF[0x07] = (*Chip8).OPFx07
	tableF[0x0A] = (*Chip8).OPFx0A
	tableF[0x15] = (*Chip8).OPFx15
	tableF[0x18] = (*Chip8).OPFx18
	tableF[0x1E] = (*Chip8).OPFx1E
	tableF[0x29] = (*Chip8).OPFx29
	tableF[0x33] = (*Chip8).OPFx33
	tableF[0x55] = (*Chip8).OPFx55
	tableF[0x65] = (*Chip8).OPFx65
}

func NewChip8() *Chip8 {
	chip := &Chip8{
		Video: make([]uint32, 64*32),
	}
	chip.Pc = START_ADDRESS

	copy(chip.Memory[FONTSET_START_ADDRESS:], fontset[:])

	randGen := rand.New(rand.NewSource(time.Now().UnixNano()))
	chip.Rng = func() uint8 {
		return uint8(randGen.Intn(256)) // 0–255
	}
	return chip
}

func (chip *Chip8) LoadRom(fileName string) error {
	file, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("open rom: %w", err)
	}
	defer file.Close()
	dest := chip.Memory[START_ADDRESS:]

	_, err = io.ReadFull(file, dest[:])
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {

		return fmt.Errorf("read rom: %w", err)
	}
	return nil
}

func (chip *Chip8) Cycle() {
	// Fetches Op code
	chip.OpCode = (uint16(chip.Memory[chip.Pc]) << 8) | uint16(chip.Memory[chip.Pc+1])

	// Increment program counter before we execute anything
	chip.Pc += 2

	// Decode and Execute
	// Extract most significant nibble to determine which function to call
	// then use that nibble to index into the table of functions and call it
	// passing in the current chip8 instance
	table[(chip.OpCode&0xF000)>>12](chip)

	// Update timers
	if chip.DelayTimer > 0 {
		chip.DelayTimer--
	}
	// Decrease sound timer if it's been set
	if chip.SoundTimer > 0 {
		chip.SoundTimer--
	}
}

func memsetRepeat[T Signed | Unsigned | Float](a []T, v T) {
	if len(a) == 0 {
		return
	}
	a[0] = v
	for bp := 1; bp < len(a); bp *= 2 {
		copy(a[bp:], a[:bp])
	}
}

func (chip *Chip8) Table0() {
	table0[chip.OpCode&0x000F](chip)
}

func (chip *Chip8) Table8() {
	table8[chip.OpCode&0x000F](chip)
}

func (chip *Chip8) TableE() {
	tableE[chip.OpCode&0x000F](chip)
}

func (chip *Chip8) TableF() {
	tableF[chip.OpCode&0x00FF](chip)
}

func (chip *Chip8) OPNull() {
	// Do nothing
}

// 00E0: CLS - Clear display
func (chip *Chip8) OP00E0() {
	memsetRepeat(chip.Video[:], 0)
}

// 00EE: RET - Return from sub routine
func (chip *Chip8) OP00EE() {
	chip.Sp -= 1
	chip.Pc = chip.Stack[chip.Sp]
}

// 1nnn - jumps to a location without modifying the stack ptr
func (chip *Chip8) OP1nnn() {
	var address uint16 = chip.OpCode & 0x0FFF
	chip.Pc = address
}

// 2nnn - calls a subroutine
func (chip *Chip8) OP2nnn() {
	var address uint16 = chip.OpCode & 0xFFF
	chip.Stack[chip.Sp] = chip.Pc
	chip.Sp += 1
	chip.Pc = address
}

// 3xkk - skips the next instruction if Vk == kk
func (chip *Chip8) OP3xkk() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var b uint8 = uint8(chip.OpCode & 0x00FF)

	if chip.Registers[vx] == b {
		chip.Pc += 2
	}
}

// 4xkk - skips the next instruction if Vk != kk
func (chip *Chip8) OP4xkk() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var b uint8 = uint8(chip.OpCode & 0x00FF)

	if chip.Registers[vx] != b {
		chip.Pc += 2
	}
}

// 5xy0 - skips the next instruction if Vx == Vy
func (chip *Chip8) OP5xy0() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)
	if chip.Registers[vx] == chip.Registers[vy] {
		chip.Pc += 2
	}
}

// 6xkk - LD load set Vk = kk
func (chip *Chip8) OP6xkk() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var b uint8 = uint8(chip.OpCode & 0x00FF)

	chip.Registers[vx] = b
}

// 7xkk - ADD add Vx = Vx + kk
func (chip *Chip8) OP7xkk() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var b uint8 = uint8(chip.OpCode & 0x00FF)

	chip.Registers[vx] += b
}

// 8xy0 - LD Vx, Vy Set Vx to Vy
func (chip *Chip8) OP8xy0() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	chip.Registers[vx] = chip.Registers[vy]
}

// 8xy1 - OR Vx, Vy Set Vx as Vx OR Vy
func (chip *Chip8) OP8xy1() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	chip.Registers[vx] |= chip.Registers[vy]
}

// 8xy2 - AND Vx, Vy Set Vx as Vx AND Vy
func (chip *Chip8) OP8xy2() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	chip.Registers[vx] &= chip.Registers[vy]
}

// 8xy3 - XOR Vx, Vy Set Vx as Vx XOR Vy
func (chip *Chip8) OP8xy3() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	chip.Registers[vx] ^= chip.Registers[vy]
}

// 8xy4 - ADD Vx, Vy Set Vx as Vx + Vy and Set VF as carry
func (chip *Chip8) OP8xy4() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	var sum uint16 = uint16(chip.Registers[vx]) + uint16(chip.Registers[vy])

	if sum > 255 {
		chip.Registers[0xF] = 1
	} else {
		chip.Registers[0xF] = 0
	}

	chip.Registers[vx] = uint8(sum & 0x0FF)
}

// 8xy5 - SUB Vx, Vy Set Vx as Vx - Vy and Set VF as Borrow if vx > vy
func (chip *Chip8) OP8xy5() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	if chip.Registers[vx] > chip.Registers[vy] {
		chip.Registers[0xF] = 1
	} else {
		chip.Registers[0xF] = 0
	}

	chip.Registers[vx] -= chip.Registers[vy]
}

// 8xy6 - SHR Vx where it divdes by two and stores the lsb whether its even or odd
func (chip *Chip8) OP8xy6() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	// Save LSB in VF
	chip.Registers[0xF] = (chip.Registers[vx] & 0x1)
	chip.Registers[vx] >>= 1
}

// 8xy7 - SUBN Vx, Vy Set Vx = Vy - Vx, set VF = NOT borrow.
func (chip *Chip8) OP8xy7() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	if chip.Registers[vy] > chip.Registers[vx] {
		chip.Registers[0xF] = 1
	} else {
		chip.Registers[0xF] = 0
	}

	chip.Registers[vx] = chip.Registers[vy] - chip.Registers[vx]
}

// 8xyE Set Vx = Vx SHL 1 multiplies by 2
func (chip *Chip8) OP8xyE() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	// Save MSB in VF
	chip.Registers[0xF] = (chip.Registers[vx] & 0x80) >> 7
	chip.Registers[vx] <<= 1

}

// 9xy0 - SNE Vx, Vy skip next instruction when vx != vy
func (chip *Chip8) OP9xy0() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var vy uint8 = uint8((chip.OpCode & 0x00F0) >> 4)

	if chip.Registers[vx] != chip.Registers[vy] {
		chip.Pc += 2
	}
}

// Annn - LOAD I, Addr set index to the address of nnn
func (chip *Chip8) OPAnnn() {
	var address uint16 = chip.OpCode & 0x0FFF
	chip.Index = address
}

// Bnnn - LOAD I, nnn Program counter advances to an offset
func (chip *Chip8) OPBnnn() {
	var address uint16 = chip.OpCode & 0x0FFF

	chip.Pc = uint16(chip.Registers[0]) + address
}

// Cxkk - RND Vx, byte, Set Vx as random byte
func (chip *Chip8) OPCxkk() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var byte uint8 = uint8(chip.OpCode & 0x00FF)
	chip.Registers[vx] = chip.Rng() & byte
}

// Dxyn - DRW Vx, Vy Draw sprite at (Vx, Vy), n bytes of sprite data
func (chip *Chip8) OPDxyn() {
	xReg := uint8((chip.OpCode & 0x0F00) >> 8)
	yReg := uint8((chip.OpCode & 0x00F0) >> 4)
	height := int(chip.OpCode & 0x000F)

	// work in ints for arithmetic and modulo
	vx := int(chip.Registers[xReg])
	vy := int(chip.Registers[yReg])

	// screen dims as ints
	screenW := int(VIDEO_WIDTH)
	screenH := int(VIDEO_HEIGHT)

	chip.Registers[0xF] = 0

	// safety: ensure Index is within Memory
	memStart := int(chip.Index)
	if memStart < 0 || memStart >= len(chip.Memory) {
		// invalid index: nothing to draw (or choose to log)
		return
	}

	for row := 0; row < height; row++ {
		memIdx := memStart + row
		if memIdx >= len(chip.Memory) { // guard against reading past memory
			break
		}
		spriteByte := chip.Memory[memIdx]

		for col := 0; col < 8; col++ {
			// skip if sprite pixel is 0
			if (spriteByte & (0x80 >> uint(col))) == 0 {
				continue
			}

			px := (vx + col) % screenW
			py := (vy + row) % screenH
			if px < 0 {
				px += screenW
			}
			if py < 0 {
				py += screenH
			}

			idx := py*screenW + px // guaranteed in-bounds [0 .. screenW*screenH-1]

			// collision: pixel was on before toggling
			if chip.Video[idx] == 0xFFFFFFFF {
				chip.Registers[0xF] = 1
			}

			// XOR the pixel (toggle)
			chip.Video[idx] ^= 0xFFFFFFFF
		}
	}
}

// Ex9E - SKP Vx Skip next instruction if key with the value of Vx is pressed
func (chip *Chip8) OPEx9E() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var key uint8 = chip.Registers[vx]
	if chip.Keypad[key] != 0 {
		chip.Pc += 2
	}
}

// ExA1 - SKNP Vx Skip next instruction if key with the value of Vx is not pressed
func (chip *Chip8) OPExA1() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var key uint8 = chip.Registers[vx]
	if chip.Keypad[key] == 0 {
		chip.Pc += 2
	}
}

// Fx07 - LD Vx, DT Set Vx = delay timer value
func (chip *Chip8) OPFx07() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	chip.Registers[vx] = chip.DelayTimer
}

// Fx0A - LD Vx, K Wait for a key press, store the value of the key in Vx
func (chip *Chip8) OPFx0A() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	if chip.Keypad[0] != 0 {
		chip.Registers[vx] = 0
	} else if chip.Keypad[1] != 0 {
		chip.Registers[vx] = 1
	} else if chip.Keypad[2] != 0 {
		chip.Registers[vx] = 2
	} else if chip.Keypad[3] != 0 {
		chip.Registers[vx] = 3
	} else if chip.Keypad[4] != 0 {
		chip.Registers[vx] = 4
	} else if chip.Keypad[5] != 0 {
		chip.Registers[vx] = 5
	} else if chip.Keypad[6] != 0 {
		chip.Registers[vx] = 6
	} else if chip.Keypad[7] != 0 {
		chip.Registers[vx] = 7
	} else if chip.Keypad[8] != 0 {
		chip.Registers[vx] = 8
	} else if chip.Keypad[9] != 0 {
		chip.Registers[vx] = 9
	} else if chip.Keypad[10] != 0 {
		chip.Registers[vx] = 10
	} else if chip.Keypad[11] != 0 {
		chip.Registers[vx] = 11
	} else if chip.Keypad[12] != 0 {
		chip.Registers[vx] = 12
	} else if chip.Keypad[13] != 0 {
		chip.Registers[vx] = 13
	} else if chip.Keypad[14] != 0 {
		chip.Registers[vx] = 14
	} else if chip.Keypad[15] != 0 {
		chip.Registers[vx] = 15
	} else {
		chip.Pc -= 2
	}
}

// Fx15 - LD DT, Vx Set delay timer = Vx
func (chip *Chip8) OPFx15() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	chip.DelayTimer = chip.Registers[vx]
}

func (chip *Chip8) OPFx18() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	chip.SoundTimer = chip.Registers[vx]
}

// Fx1E - ADD I, Vx Set I = I + Vx
func (chip *Chip8) OPFx1E() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	chip.Index += uint16(chip.Registers[vx])
}

// Fx29 - LD F, Vx Set I = location of sprite for digit Vx
func (chip *Chip8) OPFx29() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var digit uint8 = chip.Registers[vx]

	chip.Index = FONTSET_START_ADDRESS + (uint16(digit) * 5)
}

// Fx33 - LD B, Vx Store BCD representation of Vx in memory locations I, I+1, and I+2
func (chip *Chip8) OPFx33() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	var value uint8 = chip.Registers[vx]

	// Ones digit
	chip.Memory[chip.Index+2] = value % 10
	value /= 10
	// Tens digit
	chip.Memory[chip.Index+1] = value % 10
	value /= 10
	// Hundreds digit
	chip.Memory[chip.Index] = value % 10

}

// Fx55 - LD [I], Vx Store registers V0 through Vx in memory starting at location I
func (chip *Chip8) OPFx55() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	for i := uint8(0); i <= vx; i++ {
		chip.Memory[chip.Index+uint16(i)] = chip.Registers[i]
	}
}

// Fx65 - LD Vx, [I] Read registers V0 through Vx from memory starting at location I
func (chip *Chip8) OPFx65() {
	var vx uint8 = uint8((chip.OpCode & 0x0F00) >> 8)
	for i := uint8(0); i <= vx; i++ {
		chip.Registers[i] = chip.Memory[chip.Index+uint16(i)]
	}
}
