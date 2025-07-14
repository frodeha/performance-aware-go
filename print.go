package main

import (
	"fmt"
	"io"
	"time"
)

func printHeader(out io.Writer, filename string, instructions []Instr) {
	var bytes int
	for _, i := range instructions {
		bytes += i.Size
	}

	fmt.Fprintf(out, "\n")
	fmt.Fprintf(out, "; ==============================================================\n")
	fmt.Fprintf(out, ";\n")
	fmt.Fprintf(out, "; Performance aware disassembled 8086 ASM \n")
	fmt.Fprintf(out, ";\n")
	fmt.Fprintf(out, "; Input:        %s\n", filename)
	fmt.Fprintf(out, "; Time:         %s\n", time.Now().Format(time.DateTime))
	fmt.Fprintf(out, "; Bytes:        %d\n", bytes)
	fmt.Fprintf(out, "; Instructions: %d\n", len(instructions))
	fmt.Fprintf(out, ";\n")
	fmt.Fprintf(out, "; ==============================================================\n")
	fmt.Fprintf(out, "\n")

}

func printInstructions(out io.Writer, instructions []Instr) {
	fmt.Fprintf(out, "bits 16\n")
	fmt.Fprintf(out, "\n")

	for _, i := range instructions {
		code, err := opCodeToString(i.OpCode)
		_fatal(err)

		op1, err := operandToString(i.Operands[0], i.Wide, false)
		_fatal(err)

		_, destIsAddr := i.Operands[0].(OperandMemory)
		op2, err := operandToString(i.Operands[1], i.Wide, destIsAddr)
		_fatal(err)

		fmt.Fprintf(out, "%s %s, %s\n", code, op1, op2)
	}
	fmt.Fprintf(out, "\n")
}

func opCodeToString(code OpCode) (string, error) {
	switch code {
	case OP_MOV:
		return "mov", nil
	case OP_ADD:
		return "add", nil
	case OP_SUB:
		return "sub", nil
	case OP_CMP:
		return "cmp", nil
	}

	return "", fmt.Errorf("unsupported op code: %T", code)
}

func operandToString(operand interface{}, wide bool, destIsAddr bool) (string, error) {
	switch o := operand.(type) {
	case OperandRegister:
		return registerToString(o.Reg), nil
	case OperandImmediate:
		return immediateToString(o.Data, wide, destIsAddr), nil
	case OperandMemory:
		return addressCalculationToString(o.Address, o.Displacement), nil
	}

	return "", fmt.Errorf("unsupported operand: %T", operand)
}

func immediateToString(data int, wide bool, destIsAddr bool) string {
	if destIsAddr {
		if wide {
			return fmt.Sprintf("word %d", data)
		} else {
			return fmt.Sprintf("byte %d", data)
		}
	}
	return fmt.Sprintf("%d", data)

}

func addressCalculationToString(calc AddressCalculation, displacement int) string {
	if calc == ADDRESS_CALCULATION_DIRECT_ADDRESS {
		return fmt.Sprintf("[%d]", displacement)
	}

	var s string
	switch calc {
	case ADDRESS_CALCULATION_BX_SI:
		s = "bx + si"
	case ADDRESS_CALCULATION_BX_DI:
		s = "bx + di"
	case ADDRESS_CALCULATION_BP_SI:
		s = "bp + si"
	case ADDRESS_CALCULATION_BP_DI:
		s = "bp + di"
	case ADDRESS_CALCULATION_SI:
		s = "si"
	case ADDRESS_CALCULATION_DI:
		s = "di"
	case ADDRESS_CALCULATION_BP:
		s = "bp"
	case ADDRESS_CALCULATION_BX:
		s = "bx"
	default:
		_assert(false, "unreachable codepath triggered") // Unreachable
	}

	if displacement == 0 {
		return fmt.Sprintf("[%s]", s)
	}

	if displacement < 0 {
		return fmt.Sprintf("[%s - %d]", s, displacement*-1)
	}

	return fmt.Sprintf("[%s + %d]", s, displacement)
}

func registerToString(r Reg) string {
	switch r {
	case REG_AL:
		return "al"
	case REG_CL:
		return "cl"
	case REG_BL:
		return "bl"
	case REG_DL:
		return "dl"
	case REG_AH:
		return "ah"
	case REG_CH:
		return "ch"
	case REG_DH:
		return "dh"
	case REG_BH:
		return "bh"
	case REG_AX:
		return "ax"
	case REG_CX:
		return "cx"
	case REG_DX:
		return "dx"
	case REG_BX:
		return "bx"
	case REG_SP:
		return "sp"
	case REG_BP:
		return "bp"
	case REG_SI:
		return "si"
	case REG_DI:
		return "di"
	}

	// Unreachable
	_assert(false, "unreachable codepath triggered") // Unreachable
	return ""
}
