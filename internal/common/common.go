package common

/*
#include <sys/msg.h>

#define BUF_SIZE 100
#define SERVER_KEY 1

typedef struct msg{
	long type;
	char data[BUF_SIZE];
} msg;

*/
import "C"

import (
	"strconv"
	"os"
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

const (
	AHAHAH = 1488
	SERVER_FILE = "/tmp/server_fifo"
	CTL_BUFF = 128
	SC = "_SC"
	CS = "_CS"
)

func HandleError (err string, ecode int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(ecode)
}

func GetPidFname() string {
	pid := strconv.Itoa(os.Getpid())

	return "/tmp/" + pid
}

func RM(fname string) {
	err := os.Remove(fname)
	if err != nil && !os.IsNotExist(err) {
		panic(err)
	}
}
