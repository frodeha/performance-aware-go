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

		op1, err := operandToString(i.Operands[0])
		_fatal(err)

		op2, err := operandToString(i.Operands[1])
		_fatal(err)

		fmt.Fprintf(out, "%s %s, %s\n", code, op1, op2)
	}
	fmt.Fprintf(out, "\n")
}

func opCodeToString(code OpCode) (string, error) {
	switch code {
	case OP_MOV:
		return "mov", nil
	}

	return "", fmt.Errorf("unsupported op code: %T", code)
}

func operandToString(operand interface{}) (string, error) {
	switch o := operand.(type) {
	case OperandRegister:
		return registerToString(o.Reg), nil
	}

	return "", fmt.Errorf("unsupported operand: %T", operand)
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
	_assert(false)
	return ""
}
