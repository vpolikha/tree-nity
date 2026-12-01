package client

import (
	"fmt"
	// "syscall"
	"os"
	"tree-nity/internal/common"
)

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

	return 
	// opening SERVER FIFO for writing
	fifo, err := os.OpenFile(common.SERVER_FILE, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close
}
