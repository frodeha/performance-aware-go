package main

import "fmt"

type Instruction struct {
	Match    Literal
	Encoding []Something
}

type Literal struct {
	Op      OpCode
	Pattern uint8
	Count   int
}

type Match func(byte) (string, int)

type Something func(byte, int) (string, int, int)

func enc(t string, size int) Something {
	return func(b byte, at int) (string, int, int) {
		return t, int(read(b, at, size)), size
	}
}

func read(b byte, at int, count int) byte {
	_assert(at+count <= 8)
	b = b >> (8 - at - count)
	b &= ^(0b1111_1111 << count)
	return b
}

func parseInstructions(bytes []byte) []Instr {

	var (
		D    = enc("D", 1)
		W    = enc("W", 1)
		MOD  = enc("MOD", 2)
		REG  = enc("REG", 3)
		RM   = enc("RM", 3)
		DATA = func(b byte, i int) (string, int, int) {
			return "DATA", 1, 0
		}
		DATA_IF_W = func(b byte, i int) (string, int, int) {
			return "DATA_IF_W", 1, 0
		}

		IMPL = func(t string, value int) Something {
			return func(b byte, i int) (string, int, int) {
				return t, value, 0
			}
		}
	)

	is := []Instruction{
		{
			Match:    Literal{Op: OP_MOV, Pattern: 0b100010, Count: 6},
			Encoding: []Something{D, W, MOD, REG, RM},
		},
		{
			Match:    Literal{Op: OP_MOV, Pattern: 0b1100011, Count: 6},
			Encoding: []Something{IMPL("D", 1), W, MOD, IMPL("REG", 0), RM},
		},
		{
			Match:    Literal{Op: OP_MOV, Pattern: 0b1011, Count: 4},
			Encoding: []Something{W, REG, DATA, DATA_IF_W},
		},
	}

	var (
		instructions []Instr
	)

	for {
		if len(bytes) == 0 {
			break
		}

		var matched bool
		for _, i := range is {
			if (bytes[0] >> (8 - i.Match.Count)) == i.Match.Pattern {
				matched = true

				instr := parseInstruction(bytes, i)
				instructions = append(instructions, instr)
				bytes = bytes[instr.Size:]

				_debug("found instruction %T with size %d\n", instr.OpCode, instr.Size)
				break
			}
		}

		if !matched {
			panic(fmt.Errorf("unsupported instruction byte: %b", bytes[0]))
		}
	}

	return instructions
}

func parseInstruction(bytes []byte, i Instruction) Instr {
	_debug("%08b\n", bytes)
	var (
		bytesRead = 1
		bitsRead  = i.Match.Count

		_byte = bytes[bytesRead-1]

		m = make(map[string]int)
	)

	for _, e := range i.Encoding {
		if bitsRead == 8 {
			bytesRead++
			_byte = bytes[bytesRead-1]
			bitsRead = 0
		}

		ee, v, c := e(_byte, bitsRead)
		m[ee] = v
		bitsRead += c

	}

	var (
		instr    = Instr{OpCode: i.Match.Op, Size: bytesRead}
		operand1 interface{}
		operand2 interface{}
	)

	switch m["MOD"] {
	case 0b11: // Register to register mode
		operand1 = OperandRegister{Reg: parseRegister(m["REG"], m["W"])}
		operand2 = OperandRegister{Reg: parseRegister(m["RM"], m["W"])}
	default:
		panic("unsupported MOD")
	}

	if m["D"] == 1 {
		instr.Operands[0] = operand1
		instr.Operands[1] = operand2
	} else {
		instr.Operands[0] = operand2
		instr.Operands[1] = operand1
	}

	return instr
}

func parseRegister(r int, w int) Reg {
	regs := []Reg{REG_AL, REG_CL, REG_BL, REG_DL, REG_AH, REG_CH, REG_DH, REG_BH, REG_AX, REG_CX, REG_DX, REG_BX, REG_SP, REG_BP, REG_SI, REG_DI}
	d := w<<3 | r
	return regs[d]
}
