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

	// CreateTunnael(cmd.IPC + ".")
	cs_fname := common.GetPidFname(cmd.IPC + ".") + common.CS
	sc_fname := common.GetPidFname(cmd.IPC + ".") + common.SC
	common.CreateFifo(cs_fname)
	common.CreateFifo(sc_fname)

	op_code := byte(0)
	data := [][]byte{
		{op_code},
		[]byte(cs_fname),
		[]byte(sc_fname),
	}
	fmt.Printf("% x\n", data)
	fmt.Printf("%+v\n", data)
	switch cmd.Name {
	case common.Names.Info:
		// Handle info
		op_code = common.OpCodes.Info
		data = append(data, []byte(cmd.Client))
	case common.Names.List:
		// Handle list
		op_code = common.OpCodes.List
	case common.Names.Create:
		// Handle create
		op_code = common.OpCodes.Create
		data = append(data, []byte(cmd.Topic))
	case common.Names.Produce:
		// Handle produce
		op_code = common.OpCodes.Produce
		data = append(data, []byte(cmd.Topic))
	case common.Names.Consume:
		// Handle consume
		op_code = common.OpCodes.Consume
		data = append(data, []byte(cmd.Topic))
		data = append(data, []byte(cmd.Client))
		if cmd.Prefix != "" {
			data = append(data, []byte(cmd.Prefix))
		}		
		if cmd.HasOffset {
			data = append(data, common.Uint32ToBytes(cmd.Offset))
		}
	default:
		// Unknown operation
		common.HandleError(errors.New("UNKNOWN CMD NAME"), common.Exit.General)
	}
	data[0] = []byte{op_code}

	fmt.Printf("% x\n", data)
	fmt.Printf("%+v\n", data)

	msg := common.GetByteMsg(data)

	fmt.Printf("% x\n", msg)
	fmt.Printf("%+v\n", msg)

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
