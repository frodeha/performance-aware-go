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

var TestFiles = []string{
	"listings/part_1/listing_0037_single_register_mov",
	"listings/part_1/listing_0038_many_register_mov",
	"listings/part_1/listing_0039_more_movs",
	"listings/part_1/listing_0040_challenge_movs",
	"listings/part_1/listing_0041_add_sub_cmp_jnz",
	"listings/part_1/listing_0042_completionist_decode",
}

func main() {
	file := TestFiles[2]

	bytes, err := os.ReadFile(file)
	_fatal(err)

	instructions := parseInstructions(bytes)

	printHeader(os.Stdout, file, instructions)
	printInstructions(os.Stdout, instructions)
}

func _fatal(err error) {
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
