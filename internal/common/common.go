package common

import (
	"encoding/binary"
	"syscall"
	"strconv"
	"os"
	"fmt"
)

var Exit = struct {
	General int
	Topic   int
	IPC     int
}{
	General: 1,
	Topic:   2,
	IPC:     3,
}

var OpCodes = struct {
	Info	byte
	List	byte
	Create	byte
	Produce byte
	Consume byte
}{
	Info:		0,
	List:		1,
	Create:		2,
	Produce:	3,
	Consume:	4,
}

var Names = struct {
	Info	string
	List	string
	Create	string
	Produce string
	Consume string
}{
	Info: "info",
	List: "list",
	Create: "create",
	Produce: "produce",
	Consume: "consume",
}

const (
	CTL_BUFF = 128
	SC = "_sc"
	CS = "_cs"
)

func HandleError(err error, ecode int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(ecode)
}

func GetPidFname(base string) string {
	pid := strconv.Itoa(os.Getpid())

	return base + pid
}

func RM(fname string) {
	err := os.Remove(fname)
	if err != nil && !os.IsNotExist(err) {
		HandleError(err, Exit.IPC)
	}
}

func CreateFifo(fname string) {
	// creating CLIENT FIFO for reading
	RM(fname)
	err := syscall.Mkfifo(fname, 0600)
	if err != nil {
		HandleError(err, Exit.IPC)
	}	
}

func Uint32ToBytes(n uint32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(n))
	return buf
}

func BytesToUint32(bytes []byte) uint32 {
	return binary.BigEndian.Uint32(bytes)
}
