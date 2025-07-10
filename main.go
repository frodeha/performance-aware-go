package main

import (
	"fmt"
	"os"
)

type Instr struct {
	OpCode   OpCode
	Operands [2]any

	Size int
	Wide bool
}

type OpCode int

const (
	OP_MOV = iota
	OP_ADD
	OP_SUB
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

type OperandMemory struct {
	Address      AddressCalculation
	Displacement int
}

type AddressCalculation int

const (
	ADDRESS_CALCULATION_BX_SI AddressCalculation = iota
	ADDRESS_CALCULATION_BX_DI
	ADDRESS_CALCULATION_BP_SI
	ADDRESS_CALCULATION_BP_DI
	ADDRESS_CALCULATION_SI
	ADDRESS_CALCULATION_DI
	ADDRESS_CALCULATION_BP
	ADDRESS_CALCULATION_BX

	ADDRESS_CALCULATION_DIRECT_ADDRESS
)

type OperandImmediate struct {
	Data int
}

var TestFiles = []string{
	"listings/part_1/listing_0037_single_register_mov",
	"listings/part_1/listing_0038_many_register_mov",
	"listings/part_1/listing_0039_more_movs",
	"listings/part_1/listing_0040_challenge_movs",
	"listings/part_1/listing_0041_add_sub_cmp_jnz",
	"listings/part_1/listing_0042_completionist_decode",
}

func main() {
	var file string
	if false {
		file = "debug/scratchpad"
	} else {
		file = TestFiles[4]
	}

	bytes, err := os.ReadFile(file)
	_fatal(err)
	_debug("All bytes: %08b\n", bytes)

	instructions, err := parseInstructions(bytes)
	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
	}

	printHeader(os.Stdout, file, instructions)
	printInstructions(os.Stdout, instructions)
}

func _fatal(err error) {
	if err != nil {
		panic(err)
	}
}

func _assert(b bool, msg string, args ...interface{}) {
	if !b {
		panic(fmt.Sprintf("[Assert failed]: %s", fmt.Sprintf(msg, args...)))
	}
}

func _debug(format string, args ...interface{}) {
	if debug := os.Getenv("DEBUG"); debug != "" {
		fmt.Print("[DEBUG] ")
		fmt.Printf(format, args...)
	}
}
