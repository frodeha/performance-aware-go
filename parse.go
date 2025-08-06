package main

import "fmt"

type Instruction struct {
	Op       OpCode
	Encoding []BitEncoding
}

type BitField int

const (
	BitField_LIT BitField = iota
	BitField_D
	BitField_W
	BitField_MOD
	BitField_REG
	BitField_SEG_REG
	BitField_RM
	BitField_S
	BitField_DATA
	BitField_DATA_IF_W
	BitField_IP_DISP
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
	IMPL_W   = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_W, value) }
	IMPL_REG = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_REG, value) }
	IMPL_MOD = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_MOD, value) }
	IMPL_RM  = func(value int) BitEncoding { return NewImplicitBitEncoding(BitField_RM, value) }

	DATA      = NewImplicitBitEncoding(BitField_DATA, 1)
	DATA_IF_W = NewImplicitBitEncoding(BitField_DATA_IF_W, 1)

	IP_DISP_8 = NewImplicitBitEncoding(BitField_IP_DISP, 8)

	LIT = func(value int, size int) BitEncoding { return BitEncoding{BitField_LIT, false, size, value} }
)

var InstructionSet = []Instruction{
	//
	// Moves
	//

	// Move Register/Memory to/from register
	NewInstructionEncoding(OP_MOV, LIT(0b100010, 6), D, W, MOD, REG, RM),
	// Move Immediate to register/memory
	NewInstructionEncoding(OP_MOV, LIT(0b1100011, 7), IMPL_D(1), W, MOD, LIT(0b000, 3), RM, DATA, DATA_IF_W),
	// Move Immediate to register
	NewInstructionEncoding(OP_MOV, LIT(0b1011, 4), W, REG, DATA, DATA_IF_W, IMPL_D(1)),
	// Move Memory to accumulator
	NewInstructionEncoding(OP_MOV, LIT(0b1010000, 7), IMPL_D(1), W, IMPL_MOD(0b00), IMPL_REG(0b000), IMPL_RM(0b110)),
	// Move Accumulator to memory
	NewInstructionEncoding(OP_MOV, LIT(0b1010001, 7), IMPL_D(0), W, IMPL_MOD(0b00), IMPL_REG(0b000), IMPL_RM(0b110)),

	//
	// Additions
	//

	// Add Register/Memory with register to either
	NewInstructionEncoding(OP_ADD, LIT(0b000000, 6), D, W, MOD, REG, RM),
	// Add Immediate to register/memory
	NewInstructionEncoding(OP_ADD, LIT(0b100000, 6), IMPL_D(1), S, W, MOD, LIT(0b000, 3), RM, DATA, DATA_IF_W),
	// Add Immediate to accumulator
	NewInstructionEncoding(OP_ADD, LIT(0b0000010, 7), IMPL_D(1), W, IMPL_MOD(00), IMPL_REG(0b000), DATA, DATA_IF_W),

	//
	// Subtractions
	//

	// Sub Register/Memory with register to either
	NewInstructionEncoding(OP_SUB, LIT(0b001010, 6), D, W, MOD, REG, RM),
	// Sub Immediate to register/memory
	NewInstructionEncoding(OP_SUB, LIT(0b100000, 6), IMPL_D(1), S, W, MOD, LIT(0b101, 3), RM, DATA, DATA_IF_W),
	// Sub Immediate to accumulator
	NewInstructionEncoding(OP_SUB, LIT(0b0010110, 7), IMPL_D(1), W, IMPL_MOD(0b00), IMPL_REG(0b000), DATA, DATA_IF_W),

	// Cmp Register/Memory with register to either
	NewInstructionEncoding(OP_CMP, LIT(0b001110, 6), D, W, MOD, REG, RM),
	// Cmp Immediate with register/memory
	NewInstructionEncoding(OP_CMP, LIT(0b100000, 6), IMPL_D(1), S, W, MOD, LIT(0b111, 3), RM, DATA, DATA_IF_W),
	// Cmp Immediate with accumulator
	NewInstructionEncoding(OP_CMP, LIT(0b0011110, 7), IMPL_D(1), W, IMPL_MOD(0b00), IMPL_REG(0b000), DATA, DATA_IF_W),

	//
	//Jumps
	//

	// Jump on equal/zero
	NewInstructionEncoding(OP_JE, LIT(0b01110100, 8), IMPL_D(1), IP_DISP_8),
	// Jump on less/not greater or equal
	NewInstructionEncoding(OP_JL, LIT(0b01111100, 8), IMPL_D(1), IP_DISP_8),
	// Jump on less or equal/not greater
	NewInstructionEncoding(OP_JLE, LIT(0b01111110, 8), IMPL_D(1), IP_DISP_8),
	// Jump on below/not above or equal
	NewInstructionEncoding(OP_JB, LIT(0b01110010, 8), IMPL_D(1), IP_DISP_8),
	// Jump on below or equal/not above
	NewInstructionEncoding(OP_JBE, LIT(0b01110110, 8), IMPL_D(1), IP_DISP_8),
	// Jump on parity/parity even
	NewInstructionEncoding(OP_JP, LIT(0b01111010, 8), IMPL_D(1), IP_DISP_8),
	// Jump on overflow
	NewInstructionEncoding(OP_JO, LIT(0b01110000, 8), IMPL_D(1), IP_DISP_8),
	// Jump on sign
	NewInstructionEncoding(OP_JS, LIT(0b01111000, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not equal/not zero
	NewInstructionEncoding(OP_JNE, LIT(0b01110101, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not less/greater or equal
	NewInstructionEncoding(OP_JNL, LIT(0b01111101, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not less or equal/greater
	NewInstructionEncoding(OP_JG, LIT(0b01111111, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not below/above or equal
	NewInstructionEncoding(OP_JNB, LIT(0b01110011, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not below or equal/above
	NewInstructionEncoding(OP_JA, LIT(0b01110111, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not par/par odd
	NewInstructionEncoding(OP_JNP, LIT(0b01111011, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not overflow
	NewInstructionEncoding(OP_JNO, LIT(0b01110001, 8), IMPL_D(1), IP_DISP_8),
	// Jump on not overflow
	NewInstructionEncoding(OP_JNS, LIT(0b01111001, 8), IMPL_D(1), IP_DISP_8),

	//
	// Loops
	//

	// Loop CX times
	NewInstructionEncoding(OP_LOOP, LIT(0b1110_0010, 8), IMPL_D(1), IP_DISP_8),
	// Loop while zero/equal
	NewInstructionEncoding(OP_LOOPZ, LIT(0b1110_0001, 8), IMPL_D(1), IP_DISP_8),
	// Loop while not zero/equal
	NewInstructionEncoding(OP_LOOPNZ, LIT(0b1110_0000, 8), IMPL_D(1), IP_DISP_8),
	// Jump on CX zero
	NewInstructionEncoding(OP_JCXZ, LIT(0b11100011, 8), IMPL_D(1), IP_DISP_8),

	//
	// Push
	//

	// Push register/memory
	NewInstructionEncoding(OP_PUSH, LIT(0b1111_1111, 8), IMPL_D(1), IMPL_W(1), MOD, LIT(0b110, 3), RM),
	// Push register
	NewInstructionEncoding(OP_PUSH, LIT(0b01010, 5), REG, IMPL_D(1), IMPL_W(1)),
	// Push segment register
	NewInstructionEncoding(OP_PUSH, LIT(0b000, 3), NewBitEncoding(BitField_SEG_REG, 2), LIT(0b110, 3), IMPL_D(1), IMPL_W(1)),

	//
	// Pop
	//

	// Pop register/memory
	NewInstructionEncoding(OP_POP, LIT(0b1000_1111, 8), IMPL_D(1), IMPL_W(1), MOD, LIT(0b000, 3), RM),
	// Pop register
	NewInstructionEncoding(OP_POP, LIT(0b01011, 5), REG, IMPL_D(1), IMPL_W(1)),
	// Pop segment register
	NewInstructionEncoding(OP_POP, LIT(0b000, 3), NewBitEncoding(BitField_SEG_REG, 2), LIT(0b111, 3), IMPL_D(1), IMPL_W(1)),

	//
	// Xchg (Exchange)
	//

	// Exchange Register/Memory with register
	NewInstructionEncoding(OP_XCHG, LIT(0b1000011, 7), IMPL_D(1), W, MOD, REG, RM),
	// Exchange register with accumulator
	NewInstructionEncoding(OP_XCHG, LIT(0b10010, 5), REG, IMPL_W(1), IMPL_MOD(0b11), IMPL_RM(0b000)),
}

func NewInstructionEncoding(code OpCode, encoding ...BitEncoding) Instruction {
	return Instruction{Op: code, Encoding: encoding}
}

func parseInstructions(bytes []byte) ([]Instr, error) {
	var (
		instructions []Instr
	)
	for {
		if len(bytes) == 0 {
			break
		}

		_debug("Instruction bytes: %08b\n", bytes)

		var matched bool
		for _, encoding := range InstructionSet {
			instr, ok := tryParseInstruction(bytes, encoding)
			if ok {
				_debug("found instruction Op(%d) [%T, %T] with size %d\n", instr.OpCode, instr.Operands[0], instr.Operands[1], instr.Size)

				instructions = append(instructions, instr)
				bytes = bytes[instr.Size:]
				matched = true
				break
			}
		}

		if !matched {
			return instructions, fmt.Errorf("unsupported instruction byte: %08b", bytes[0])
		}
	}

	return instructions, nil
}

func tryParseInstruction(bytes []byte, i Instruction) (Instr, bool) {
	var (
		nextByteIdx = 0
	)

	hasNext := func() bool {
		return nextByteIdx < len(bytes)
	}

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
		bitsRead = 0

		found     = true
		bitFields = make(map[BitField]int)

		instruction Instr
	)

	for _, enc := range i.Encoding {
		// If the encoding expects to read more than zero bits
		// from the byte and we have read the entire current byte we
		// need to load the next one
		if enc.Size > 0 && bitsRead == 8 {
			if !hasNext() {
				found = false
				break
			}

			b = next()
			bitsRead = 0
		}

		if enc.Implicit {
			bitFields[enc.Field] = enc.Value
			continue
		}

		bitValue := int(readBits(b, bitsRead, enc.Size))
		bitsRead += enc.Size

		if enc.Field == BitField_LIT {
			// When the encoding has one or more literal bit field(s)
			// we expect and check that the read bit pattern matches the expected
			// bit pattern exactly. Every literal must match up for the encoding
			// to be used to decode the instruction.
			//
			// If they don't match, the encoding is not "a match" and there is (probably)
			// some other encoding that should be used instead.
			found = found && bitValue == enc.Value
		} else {
			bitFields[enc.Field] = bitValue
		}
	}

	// We should always end on a byte boundary when all encodings have been applied
	_assert(bitsRead == 8, "expected bit pattern to end on a byte boundary")

	if found {
		if true {
			_debug("W   = %1b\n", bitFields[BitField_W])
			_debug("MOD = %02b\n", bitFields[BitField_MOD])
			_debug("REG = %03b\n", bitFields[BitField_REG])
			_debug("RM  = %03b\n", bitFields[BitField_RM])
		}

		_debug("parsed encoding parts: %+v\n", bitFields)

		var (
			operand1 any
			operand2 any
		)

		mod, hasMod := bitFields[BitField_MOD]
		reg, hasRegister := bitFields[BitField_REG]
		sreg, hasSRegister := bitFields[BitField_SEG_REG]
		rm := bitFields[BitField_RM]
		w := bitFields[BitField_W]
		d := bitFields[BitField_D]
		s := bitFields[BitField_S]

		isRegisterMode := hasMod && mod == 0b11
		isMemoryMode := hasMod && (mod == 0b01 || mod == 0b10 || mod == 0b00)
		isDirectAddressMode := (mod == 0b00 && rm == 0b110)

		hasShortData := bitFields[BitField_DATA] != 0
		hasWideData := hasShortData && w != 0 && bitFields[BitField_DATA_IF_W] != 0 && s == 0
		hasData := hasShortData || hasWideData

		hasShortDisplacement := (mod == 0b01) || bitFields[BitField_IP_DISP] != 0
		hasWideDisplacement := (mod == 0b10) || isDirectAddressMode
		hasDisplacement := hasShortDisplacement || hasWideDisplacement

		var displacement int
		if hasWideDisplacement {
			displacement = nexti16()
		} else if hasShortDisplacement {
			displacement = nexti8()
		}

		var data int
		if hasWideData {
			data = nexti16()
		} else if hasShortData {
			data = nexti8()
		}

		// Resolve `Operand 1`
		if hasRegister {
			// If we have a register we parse that as operand 1
			operand1 = OperandRegister{Reg: parseRegister(reg, w)}
		} else if hasSRegister {
			operand1 = OperandRegister{Reg: parseSegmentRegister(sreg)}
		} else if isRegisterMode && !hasRegister {
			// If we are in register mode, but have no register the register is encoded in `rm`
			// and we use that as operand 1 :shrug:
			operand1 = OperandRegister{Reg: parseRegister(rm, w)}
		} else if hasDisplacement && !hasMod {
			operand1 = OperandMemory{Address: ADDRESS_CALCULATION_IP_DISP, Displacement: displacement}
		} else if isDirectAddressMode {
			// If we don't have a register, but we're parsing an instruction with `direct address mode` (mod == 00 && rm == 110),
			// we use a direct address calculation as operand 1
			operand1 = OperandMemory{Address: ADDRESS_CALCULATION_DIRECT_ADDRESS, Displacement: displacement}
		} else {
			// If we have no register, and are not in direct address mode, we use the address calculation
			// from `rm` and a potential displacement (if mod == 01 || mod == 10) as operand 1 as there's
			// nothing else it can be :shrug:
			operand1 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
		}

		// Resolve `Operand 2`
		if isRegisterMode && hasRegister {
			// If we're parsing an instruction in register mode (mod == 11), the second register is in `rm` and
			// we use that as operand 2
			operand2 = OperandRegister{Reg: parseRegister(rm, w)}
		} else if hasRegister && isDirectAddressMode {
			// If we have a register while in `direct address mode` (mod == 00 && rm == 110), we use the
			// direct address calculation parsed from `rm` as operand 2
			operand2 = OperandMemory{Address: ADDRESS_CALCULATION_DIRECT_ADDRESS, Displacement: displacement}
		} else if hasData {
			// If we have data, this is an immediate value (a constant) and should be used as operand 2
			operand2 = OperandImmediate{Data: data}
		} else if hasRegister && isMemoryMode {
			// If we are parsing an instruction with with memory mode (mod == 00 || mod == 01 || mod == 10) and we have a register
			// we use the address calculation from `rm` as the operand 2
			operand2 = OperandMemory{Address: parseAddressCalculation(rm), Displacement: displacement}
		} else {
			// Lastly, it's possible that there is no second operand. Certain instructions (like jump instructions)
			// only have one operand (operand 1)
			operand2 = OperandNone{}
		}

		_assert(operand1 != nil, "missing operand 1")
		_assert(operand2 != nil, "missing operand 2")

		instruction.OpCode = i.Op
		instruction.Size = nextByteIdx
		instruction.Wide = w == 1

		if d == 1 {
			instruction.Operands[0] = operand1
			instruction.Operands[1] = operand2
		} else {
			instruction.Operands[0] = operand2
			instruction.Operands[1] = operand1
		}
	}

	return instruction, found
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

func parseSegmentRegister(r int) Reg {
	regs := []Reg{REG_SEGMENT_ES, REG_SEGMENT_CS, REG_SEGMENT_SS, REG_SEGMENT_DS}
	return regs[r]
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
