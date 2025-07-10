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

func (s Something) NumBits() int {
	_, _, size := s(0, 0)
	return size
}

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

func parseInstructions(bytes []byte) ([]Instr, error) {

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

		EXPL = func(t string, value int, size int) Something {
			return func(b byte, i int) (string, int, int) {
				return t, value, size
			}
		}

		IMPL = func(t string, value int) Something {
			return func(b byte, i int) (string, int, int) {
				return t, value, 0
			}
		}
	)

	is := []Instruction{
		{
			// Register/Memory to/from register
			Match:    Literal{Op: OP_MOV, Pattern: 0b100010, Count: 6},
			Encoding: []Something{D, W, MOD, REG, RM},
		},
		{
			// Immediate to register/memory
			Match:    Literal{Op: OP_MOV, Pattern: 0b1100011, Count: 7},
			Encoding: []Something{IMPL("D", 1), W, MOD, EXPL("REG", -1, 3), RM, DATA, DATA_IF_W},
		},
		{
			// Immediate to register
			Match:    Literal{Op: OP_MOV, Pattern: 0b1011, Count: 4},
			Encoding: []Something{W, REG, DATA, DATA_IF_W, IMPL("D", 1)},
		},
		{
			// Memory to accumulator
			Match:    Literal{Op: OP_MOV, Pattern: 0b1010000, Count: 7},
			Encoding: []Something{W, IMPL("REG", 0b000), IMPL("D", 1), IMPL("MOD", 0b00), IMPL("RM", 0b110)},
		},
		{
			// Accumulator to memory
			Match:    Literal{Op: OP_MOV, Pattern: 0b1010001, Count: 7},
			Encoding: []Something{W, IMPL("REG", 0b000), IMPL("D", 0), IMPL("MOD", 0b00), IMPL("RM", 0b110)},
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

				instr, err := parseInstruction(bytes, i)
				if err != nil {
					return instructions, fmt.Errorf("failed to parse instruction matching pattern %b, first byte %b. Error: %s", i.Match.Pattern, bytes[0], err)
				}

				_debug("found instruction Op(%d) [%T, %T] with size %d\n", instr.OpCode, instr.Operands[0], instr.Operands[1], instr.Size)
				instructions = append(instructions, instr)
				bytes = bytes[instr.Size:]
				break
			}
		}

		if !matched {
			return instructions, fmt.Errorf("unsupported instruction byte: %b", bytes[0])
		}
	}

	return instructions, nil
}

func parseInstruction(bytes []byte, i Instruction) (Instr, error) {
	_debug("%08b\n", bytes)

	var (
		nextByteIdx = 0
		m           = make(map[string]int)
	)

	next := func() byte {
		b := bytes[nextByteIdx]
		nextByteIdx++
		return b
	}

	nexti8 := func() int {
		b := next()
		return int(int8(b))
	}

	nexti16 := func() int {
		b0 := next()
		b1 := next()
		return int(int16(b1)<<8 | int16(b0))
	}

	var (
		b        = next()
		bitsRead = i.Match.Count
	)

	for _, e := range i.Encoding {
		// If the encoding expects to read more than zero bits
		// from the byte and we have read the entire current byte we
		// need to load the next one
		if e.NumBits() > 0 && bitsRead == 8 {
			b = next()
			bitsRead = 0
		}

		ee, v, c := e(b, bitsRead)
		m[ee] = v
		bitsRead += c
	}

	// We should always end on a byte boundary when all encodings have been applied
	_assert(bitsRead == 8)
	_debug("parsed encoding parts: %+v\n", m)

	var (
		operand1 interface{}
		operand2 interface{}
	)

	mod := m["MOD"]
	reg := m["REG"]
	rm := m["RM"]
	w := m["W"]

	hasData := mod != 0b11 && m["DATA"] != 0
	hasWideData := hasData && w != 0 && m["DATA_IF_W"] != 0

	hasDisplacement := (mod == 0b01)
	hasWideDisplacement := (mod == 0b10) || (mod == 0b00 && rm == 0b110)

	var displacement int
	if hasWideDisplacement {
		displacement = nexti16()
	} else if hasDisplacement {
		displacement = nexti8()
	}

	var data int
	if hasWideData {
		data = nexti16()
	} else if hasData {
		data = nexti8()
	}

	if reg != -1 {
		operand1 = OperandRegister{Reg: parseRegister(reg, w)}
	} else {
		operand1 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
	}

	if mod == 0b11 {
		operand2 = OperandRegister{Reg: parseRegister(rm, w)}
	} else if mod == 0b00 && rm == 0b110 {
		operand2 = OperandMemory{Address: ADDRESS_CALCULATION_DIRECT_ADDRESS, Displacement: displacement}
	} else if hasData {
		operand2 = OperandImmediate{Data: data}
	} else {
		operand2 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
	}

	if operand1 == nil || operand2 == nil {
		return Instr{}, fmt.Errorf("missing one or more operands")
	}

	var (
		instr = Instr{OpCode: i.Match.Op, Size: nextByteIdx, Wide: w == 1}
	)

	if m["D"] == 1 {
		instr.Operands[0] = operand1
		instr.Operands[1] = operand2
	} else {
		instr.Operands[0] = operand2
		instr.Operands[1] = operand1
	}

	return instr, nil
}

func parseRegister(r int, w int) Reg {
	regs := []Reg{REG_AL, REG_CL, REG_BL, REG_DL, REG_AH, REG_CH, REG_DH, REG_BH, REG_AX, REG_CX, REG_DX, REG_BX, REG_SP, REG_BP, REG_SI, REG_DI}
	d := w<<3 | r
	return regs[d]
}

func parseAddressCalculation(rm int) AddressCalculation {
	calcs := []AddressCalculation{
		ADDRESS_CALCULATION_BX_SI,
		ADDRESS_CALCULATION_BX_DI,
		ADDRESS_CALCULATION_BP_SI,
		ADDRESS_CALCULATION_BP_DI,
		ADDRESS_CALCULATION_SI,
		ADDRESS_CALCULATION_DI,
		ADDRESS_CALCULATION_BP,
		ADDRESS_CALCULATION_BX,
	}
	_assert(rm < len(calcs))
	return calcs[rm]
}
