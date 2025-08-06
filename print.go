package main

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"
)

type context struct {
	// Program context with information relating to the entire assembly program
	//
	// The instruction pointer counting counting in bytes
	ip int
	// All labels to be used by all instructions
	labels map[int]string

	// Instruction context with information relating to the instruction being printed
	//
	// The size of the instruction in bytes
	size int
	// The instruction is wide (e.g 16 bit data / displacement)
	wide bool
}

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
	ctx := context{
		ip:     0,
		labels: generateLabels(instructions),
	}

	fmt.Fprintf(out, "bits 16\n")
	fmt.Fprintf(out, "\n")

	for _, i := range instructions {
		// Print a label if the program expects to reference
		// this instruction at some point
		if label, ok := ctx.labels[ctx.ip]; ok {
			fmt.Fprintf(out, "%s:\n", label)
		}

		// Update the printing context with information from current instruction
		ctx.size = i.Size
		ctx.wide = i.Wide

		code, err := opCodeToString(ctx, i.OpCode)
		_fatal(err)

		size, err := instructionToSizeSpecifier(ctx, i)
		_fatal(err)

		op1, err := operandToString(ctx, i.Operands[0])
		_fatal(err)

		op2, err := operandToString(ctx, i.Operands[1])
		_fatal(err)

		write(out, code, size, op1, op2)
		ctx.ip += i.Size // Advance the instruction pointer
	}

	fmt.Fprintf(out, "\n")
}

func write(out io.Writer, code, size, op1, op2 string) {
	fmt.Fprintf(out, "%s", code)
	if size != "" {
		fmt.Fprintf(out, " %s", size)
	}

	fmt.Fprintf(out, " %s", op1)
	if op2 != "" {
		fmt.Fprintf(out, ", %s", op2)
	}
	fmt.Fprintf(out, "\n")
}

func opCodeToString(_ context, code OpCode) (string, error) {
	switch code {
	case OP_MOV:
		return "mov", nil
	case OP_ADD:
		return "add", nil
	case OP_SUB:
		return "sub", nil
	case OP_CMP:
		return "cmp", nil
	case OP_JE:
		return "je", nil
	case OP_JL:
		return "jl", nil
	case OP_JLE:
		return "jle", nil
	case OP_JB:
		return "jb", nil
	case OP_JBE:
		return "jbe", nil
	case OP_JP:
		return "jp", nil
	case OP_JO:
		return "jo", nil
	case OP_JS:
		return "js", nil
	case OP_JNE:
		return "jne", nil
	case OP_JNL:
		return "jnl", nil
	case OP_JG:
		return "jg", nil
	case OP_JNB:
		return "jnb", nil
	case OP_JA:
		return "ja", nil
	case OP_JNP:
		return "jnp", nil
	case OP_JNO:
		return "jno", nil
	case OP_JNS:
		return "jns", nil
	case OP_LOOP:
		return "loop", nil
	case OP_LOOPZ:
		return "loopz", nil
	case OP_LOOPNZ:
		return "loopnz", nil
	case OP_JCXZ:
		return "jcxz", nil
	case OP_PUSH:
		return "push", nil
	case OP_POP:
		return "pop", nil
	case OP_XCHG:
		return "xchg", nil
	}

	return "", fmt.Errorf("unsupported op code: OpCode(%d)", code)
}

func operandToString(ctx context, operand interface{}) (string, error) {
	switch o := operand.(type) {
	case OperandRegister:
		return registerToString(ctx, o.Reg), nil
	case OperandImmediate:
		return immediateToString(ctx, o.Data), nil
	case OperandMemory:
		return addressCalculationToString(ctx, o.Address, o.Displacement), nil
	case OperandNone:
		return "", nil
	}

	return "", fmt.Errorf("unsupported operand: %T", operand)
}

func immediateToString(_ context, data int) string {
	return strconv.Itoa(data)
}

func addressCalculationToString(ctx context, calc AddressCalculation, displacement int) string {
	if calc == ADDRESS_CALCULATION_DIRECT_ADDRESS {
		return fmt.Sprintf("[%d]", displacement)
	}

	if calc == ADDRESS_CALCULATION_IP_DISP {
		label, ok := ctx.labels[ctx.ip+ctx.size+displacement]
		_assert(ok, "missing label at ip displacement")
		return label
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

func registerToString(_ context, r Reg) string {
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

	case REG_SEGMENT_CS:
		return "cs"
	case REG_SEGMENT_DS:
		return "ds"
	case REG_SEGMENT_SS:
		return "ss"
	case REG_SEGMENT_ES:
		return "es"
	}

	// Unreachable
	_assert(false, "unreachable codepath triggered") // Unreachable
	return ""
}

func instructionToSizeSpecifier(ctx context, i Instr) (string, error) {
	op1, op1IsMemory := i.Operands[0].(OperandMemory)
	_, op2IsMemory := i.Operands[1].(OperandMemory)
	_, op2IsImmediate := i.Operands[1].(OperandImmediate)
	_, op2IsNone := i.Operands[1].(OperandNone)

	if !op1IsMemory || op1.Address == ADDRESS_CALCULATION_IP_DISP {
		return "", nil
	}

	if !op2IsMemory && !op2IsImmediate && !op2IsNone {
		return "", nil
	}

	if ctx.wide {
		return "word", nil
	} else {
		return "byte", nil
	}
}

func generateLabels(instructions []Instr) map[int]string {
	var (
		labelsAt []int
		ip       int
	)

	for _, i := range instructions {
		op, ok := i.Operands[0].(OperandMemory)
		if !ok || op.Address != ADDRESS_CALCULATION_IP_DISP {
			ip += i.Size
			continue
		}

		labelAt := ip + i.Size + op.Displacement
		_assert(labelAt >= 0, "attempted to create label with a negative ip value %d", labelAt)

		if !slices.Contains(labelsAt, labelAt) {
			labelsAt = append(labelsAt, labelAt)
		}
		ip += i.Size
	}
	slices.Sort(labelsAt)

	labels := make(map[int]string, len(labelsAt))
	for idx, labelAt := range labelsAt {
		labels[labelAt] = fmt.Sprintf("label_%d", idx)
	}

	return labels
}
