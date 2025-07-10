package main

import "fmt"

type Instruction struct {
	Match    Literal
	Encoding []BitEncoding
}

type Literal struct {
	Op      OpCode
	Pattern uint8
	Count   int
}

type BitField int

const (
	BitField_OPCODE BitField = iota
	BitField_D
	BitField_W
	BitField_MOD
	BitField_REG
	BitField_RM
	BitField_S
	BitField_DATA
	BitField_DATA_IF_W

	BitField_LiteralBits
)

type BitEncoding struct {
	// The Field value of the BitEncoding (`D`, `W`, `MOD` etc)
	Field BitField
	// Whether the encoding is Implicit or not.
	// An encoding is implicit if it's given by the context of the operator its used with instead of
	// read from the instruction byte(s) itself
	Implicit bool
	// The Size of the encoding in bits, should be zero if the encoding is implicit
	Size int
	// The Value of the encoding if the encoding is implicit
	Value int
}

func NewBitEncoding(field BitField, size int) BitEncoding {
	return BitEncoding{Field: field, Size: size}
}

func NewImplicitBitEncoding(field BitField, value int) BitEncoding {
	return BitEncoding{Field: field, Size: 0, Implicit: true, Value: value}
}

var (
	D   = NewBitEncoding(BitField_D, 1)
	W   = NewBitEncoding(BitField_W, 1)
	MOD = NewBitEncoding(BitField_MOD, 2)
	REG = NewBitEncoding(BitField_REG, 3)
	RM  = NewBitEncoding(BitField_RM, 3)
	S   = NewBitEncoding(BitField_S, 1)

	IMPL_D   = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_D, value) }
	IMPL_REG = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_REG, value) }
	IMPL_MOD = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_MOD, value) }
	IMPL_RM  = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_RM, value) }
	EXPECT   = func(value int, size int) BitEncoding { return BitEncoding{BitField_LiteralBits, false, size, value} }

	DATA      = NewImplicitBitEncoding(BitField_DATA, 1)
	DATA_IF_W = NewImplicitBitEncoding(BitField_DATA_IF_W, 1)
)

var InstructionSet = []Instruction{
	// Move Register/Memory to/from register
	NewInstructionEncoding(Literal{Op: OP_MOV, Pattern: 0b100010, Count: 6}, D, W, MOD, REG, RM),
	// Move Immediate to register/memory
	NewInstructionEncoding(Literal{Op: OP_MOV, Pattern: 0b1100011, Count: 7}, IMPL_D(1), W, MOD, EXPECT(0b000, 3), RM, DATA, DATA_IF_W),
	// Move Immediate to register
	NewInstructionEncoding(Literal{Op: OP_MOV, Pattern: 0b1011, Count: 4}, W, REG, DATA, DATA_IF_W, IMPL_D(1)),
	// Move Memory to accumulator
	NewInstructionEncoding(Literal{Op: OP_MOV, Pattern: 0b1010000, Count: 7}, IMPL_D(1), W, IMPL_MOD(0b00), IMPL_REG(0b000), IMPL_RM(0b110)),
	// Move Accumulator to memory
	NewInstructionEncoding(Literal{Op: OP_MOV, Pattern: 0b1010001, Count: 7}, IMPL_D(0), W, IMPL_MOD(0b00), IMPL_REG(0b000), IMPL_RM(0b110)),

	// Add Register/Memory with register to either
	NewInstructionEncoding(Literal{Op: OP_ADD, Pattern: 0b000000, Count: 6}, D, W, MOD, REG, RM),
	// Add Immediate to register/memory
	NewInstructionEncoding(Literal{Op: OP_ADD, Pattern: 0b100000, Count: 6}, IMPL_D(1), S, W, MOD, EXPECT(0b000, 3), RM, DATA, DATA_IF_W),
	// Add Immediate to accumulator
	NewInstructionEncoding(Literal{Op: OP_ADD, Pattern: 0b0000010, Count: 7}, IMPL_D(1), W, IMPL_MOD(0b11), IMPL_REG(0b000), DATA, DATA_IF_W),

	// Sub Register/Memory with register to either
	NewInstructionEncoding(Literal{Op: OP_SUB, Pattern: 0b001010, Count: 6}, D, W, MOD, REG, RM),
	// Sub Immediate to register/memory
	NewInstructionEncoding(Literal{Op: OP_SUB, Pattern: 0b100000, Count: 6}, IMPL_D(1), S, W, MOD, EXPECT(0b101, 3), RM, DATA, DATA_IF_W),
	// Sub Immediate to accumulator
	NewInstructionEncoding(Literal{Op: OP_SUB, Pattern: 0b0010110, Count: 7}, IMPL_D(1), W, IMPL_MOD(0b11), IMPL_REG(0b000), DATA, DATA_IF_W),
}

func NewInstructionEncoding(lit Literal, encoding ...BitEncoding) Instruction {
	return Instruction{Match: lit, Encoding: encoding}
}

func parseInstructions(bytes []byte) ([]Instr, error) {
	var (
		instructions []Instr
	)
	for {
		if len(bytes) == 0 {
			break
		}

		var matched bool
		for _, encoding := range InstructionSet {
			if (bytes[0] >> (8 - encoding.Match.Count)) == encoding.Match.Pattern {
				instr, err := parseInstruction(bytes, encoding)
				if err != nil {
					return instructions, fmt.Errorf("failed to parse instruction matching pattern %b, first byte %b. Error: %s", encoding.Match.Pattern, bytes[0], err)
				}

				_debug("found instruction Op(%d) [%T, %T] with size %d\n", instr.OpCode, instr.Operands[0], instr.Operands[1], instr.Size)
				instructions = append(instructions, instr)
				bytes = bytes[instr.Size:]

				matched = true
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
	_debug("Instruction bytes: %08b\n", bytes)

	var (
		nextByteIdx = 0
		m           = make(map[BitField]int)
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

	for _, enc := range i.Encoding {
		// If the encoding expects to read more than zero bits
		// from the byte and we have read the entire current byte we
		// need to load the next one
		if enc.Size > 0 && bitsRead == 8 {
			b = next()
			bitsRead = 0
		}

		if enc.Implicit {
			m[enc.Field] = enc.Value
			continue
		}

		bitVal := int(readBits(b, bitsRead, enc.Size))
		if enc.Field == BitField_LiteralBits {
			_assert(bitVal == enc.Value, "bits did not match expected literal - expected: %b, actual: %b", enc.Value, bitVal)
			m[enc.Field] = enc.Value
		} else {
			m[enc.Field] = bitVal
		}

		bitsRead += enc.Size
	}

	// We should always end on a byte boundary when all encodings have been applied
	_assert(bitsRead == 8, "expected bit pattern to end on a byte boundary")
	_debug("parsed encoding parts: %+v\n", m)

	var (
		operand1 interface{}
		operand2 interface{}
	)

	mod := m[BitField_MOD]
	reg, hasRegister := m[BitField_REG]
	rm := m[BitField_RM]
	w := m[BitField_W]
	d := m[BitField_D]
	s := m[BitField_S]

	hasData := m[BitField_DATA] != 0
	hasWideData := hasData && w != 0 && m[BitField_DATA_IF_W] != 0 && s == 0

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

	if hasRegister {
		// If there's a register, that becomes operand 1 always
		operand1 = OperandRegister{Reg: parseRegister(reg, w)}
	} else if !hasRegister && mod == 0b11 {
		// If this is register to register mode, but we don't have reg, the register must be
		// in the rm, which becomes operand 1, and operand 2 is an immediate
		operand1 = OperandRegister{Reg: parseRegister(rm, w)}
	} else {
		// Operand 1 is an address
		operand1 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
	}

	if hasData {
		operand2 = OperandImmediate{Data: data}
	} else if mod == 0b11 && !hasData {
		operand2 = OperandRegister{Reg: parseRegister(rm, w)}
	} else if mod == 0b00 && rm == 0b110 {
		operand2 = OperandMemory{Address: ADDRESS_CALCULATION_DIRECT_ADDRESS, Displacement: displacement}
	} else {
		operand2 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
	}

	if operand1 == nil || operand2 == nil {
		return Instr{}, fmt.Errorf("missing one or more operands")
	}

	instr := Instr{
		OpCode: i.Match.Op,
		Size:   nextByteIdx,
		Wide:   w == 1,
	}

	if d == 1 {
		instr.Operands[0] = operand1
		instr.Operands[1] = operand2
	} else {
		instr.Operands[0] = operand2
		instr.Operands[1] = operand1
	}

	return instr, nil
}

func readBits(b byte, at int, count int) byte {
	_assert(at+count <= 8, "tried to read %d bits from byte with only %d unread bits", count, 8-at)
	b = b >> (8 - at - count)
	b &= ^(0b1111_1111 << count)
	return b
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

	_assert(rm < len(calcs), "RM is too large to contain an address calculation - expected < %d, actual %d", len(calcs), rm)
	return calcs[rm]
}
