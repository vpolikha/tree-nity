package client

import (
	"fmt"
	"strconv"
)

type Command struct {
	IPC     string
	Name    string
	Topic   string
	Client  string
	Prefix  string
	Offset  uint32
	Raw     bool
	HasOffset bool
}

func ParseArgs(argc int, args []string) (*Command, error) {
	if argc < 3 {
		return nil, fmt.Errorf("invalid arguments")
	}

	cmd := &Command{
		IPC:  args[1],
		Name: args[2],
	}

	switch cmd.Name {
	case "create":
		if argc != 4 {
			return nil, fmt.Errorf("usage: client <ipc> create <topic>")
		}
		cmd.Topic = args[3]
	case "list":
		if argc != 3 {
			return nil, fmt.Errorf("usage: client <ipc> list")
		}
	case "produce":
		if argc < 4 || argc > 5 {
			return nil, fmt.Errorf("usage: client <ipc> produce <topic> [--raw]")
		}
		if argc == 5 {
			if args[4] != "--raw" {
				return nil, fmt.Errorf("unknown argument: %s", args[4])
			}
			cmd.Raw = true
		}
	case "subscribe":
		if argc < 5 {
			return nil, fmt.Errorf("usage: client <ipc> subscribe <topic> <client> [options]")
		}
		cmd.Topic = args[3]
		cmd.Client = args[4]
		for i := 5; i < argc; i++ {
			switch args[i] {
			case "--raw":
				cmd.Raw = true
			case "--prefix":
				if i+1 >= argc {
					return nil, fmt.Errorf("--prefix requires a value")
				}
				i++
				cmd.Prefix = args[i]
			case "--offset":
				if i+1 >= argc {
					return nil, fmt.Errorf("--offset requires a value")
				}
				i++
				offset, err := strconv.ParseUint(args[i], 10, 32)
				if err != nil || offset < 0 {
					return nil, fmt.Errorf("invalid offset")
				}
				cmd.Offset = uint32(offset)
				cmd.HasOffset = true
			default:
				return nil, fmt.Errorf("unknown option: %s", args[i])
			}
		}
	case "info":
		if argc != 4 {
			return nil, fmt.Errorf("usage: client <ipc> info <client>")
		}
		cmd.Client = args[3]
	default:
		return nil, fmt.Errorf("unknown command: %s", cmd.Name)
	}

	return cmd, nil
}
