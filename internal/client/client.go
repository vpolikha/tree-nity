package client

import (
	"fmt"
	// "syscall"
	"os"
	"tree-nity/internal/common"
	"errors"
)

func CtlMessage(cmd *Command) {
	// opening SERVER FIFO for writing
	fifo, err := os.OpenFile(cmd.IPC, os.O_WRONLY, 0600,)
	if err != nil {
		common.HandleError(err, common.Exit.IPC)
	}
	defer fifo.Close() //guarantie the file close	

	cs_fname := cmd.IPC
	sc_fname :=

	switch cmd.Name {
	case common.Names.Info:
		// Handle info
	case common.Names.List:
		// Handle list
	case common.Names.Create:
		// Handle create
	case common.Names.Produce:
		// Handle produce
	case common.Names.Consume:
		// Handle consume
	default:
		// Unknown operation
		common.HandleError(errors.New("UNKNOWN CMD.NAME"), common.Exit.General)
	}
}

func StartClient() {
	fmt.Println("=====CLIENT=====")

	argc := len(os.Args)
	argv := os.Args

	fmt.Printf("Argc: %d", argc)
	fmt.Printf("Argv: %s", argv)

	cmd, err := ParseArgs(argc, argv)
	if err != nil {
		common.HandleError(err, 1)
	}

	fmt.Printf("%+v\n", *cmd)

	// return 
	CtlMessage(cmd)
}
