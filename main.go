package main

import (
	"fmt"
	"os"
)

type Instr struct {
	OpCode   OpCode
	Operands [2]any

	Size int
}

type OpCode int

const (
	OP_MOV = iota
)

type OperandRegister struct {
	Reg Reg
}

type Reg int

const (
	REG_AL = iota
	REG_CL
	REG_BL
	REG_DL
	REG_AH
	REG_CH
	REG_DH
	REG_BH
	REG_AX
	REG_CX
	REG_DX
	REG_BX
	REG_SP
	REG_BP
	REG_SI
	REG_DI
)

func main() {
	file := "listings/part_1/listing_0038_many_register_mov"

	bytes, err := os.ReadFile(file)
	fatal(err)

	instructions := parseInstructions(bytes)

	printHeader(os.Stdout, file, instructions)
	printInstructions(os.Stdout, instructions)
}

func fatal(err error) {
	if err != nil {
		panic(err)
	}
}

func _assert(b bool) {
	if !b {
		panic("assert tripped")
	}
}

func _debug(format string, args ...interface{}) {
	if debug := os.Getenv("DEBUG"); debug != "" {
		fmt.Print("[DEBUG] ")
		fmt.Printf(format, args...)
	}
}
