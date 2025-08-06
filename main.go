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
	OP_CMP
	OP_JE
	OP_JL
	OP_JLE
	OP_JB
	OP_JBE
	OP_JP
	OP_JO
	OP_JS
	OP_JNE
	OP_JNL
	OP_JG
	OP_JNB
	OP_JA
	OP_JNP
	OP_JNO
	OP_JNS
	OP_JCXZ
	OP_LOOP
	OP_LOOPZ
	OP_LOOPNZ
	OP_PUSH
	OP_POP
	OP_XCHG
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

	REG_SEGMENT_CS
	REG_SEGMENT_DS
	REG_SEGMENT_SS
	REG_SEGMENT_ES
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
	ADDRESS_CALCULATION_IP_DISP
)

type OperandImmediate struct {
	Data int
}

type OperandNone struct {
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Incorrect usage: Missing <filename>\n")
		return
	}
	file := os.Args[1]

	bytes, err := os.ReadFile(file)
	_fatal(err)
	_debug("All bytes: %08b\n", bytes)

	instructions, err := parseInstructions(bytes)
	if err != nil {
		fmt.Printf("[ERROR]: %s\n", err)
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
