package client

import (
	"fmt"
	"syscall"
	"os"
	"tree-nity/internal/common"
)

func CreateTunnel(base string) {
	cs_fname := common.GetPidFname(base) + common.CS
	sc_fname := common.GetPidFname(base) + common.SC
	common.CreateFifo(cs_fname)
	common.CreateFifo(sc_fname)
}

func ReadFifo(ch chan string, fname string) {
	// creating CLIENT FIFO for reading
	err := syscall.Mkfifo(fname, 0600)
	if err != nil {
    		panic(err)
	}	
	defer os.Remove(fname)
	
	ch <- "SC fifo created"

	// opening CLIENT FIFO for reading
	fifo, err := os.OpenFile(fname, os.O_RDONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close

	buffer := make([]byte, common.CTL_BUFF)
	for {
	        n, err := fifo.Read(buffer)
		if n == 0 {
			continue
		}
        	if err != nil {
	            fmt.Println("Read error:", err)
	            break
        	}

	        if n > 0 {
			fmt.Printf("CLIENT received %d bytes: %q\n", n, buffer[:n])
			ch <- "Message recieved, ready to open WRITE CS file"
        	}
    	}

	ch <- "READ fifo finished"
}

func WriteFifo(fname string) {
	fifo, err := os.OpenFile(fname, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close

	msg := []byte("ZDAROVA, YA CLIENT")
	n, err := fifo.Write(msg)
	if err != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)
}

func Consumer(fifo *os.File) {
	ch_read := make(chan string)
	fname := common.GetPidFname("")
	common.RM(fname + common.SC)	
	common.RM(fname + common.CS)	

	go ReadFifo(ch_read, fname + common.SC)
	<- ch_read

	msg := []byte(common.GetPidFname(""))
	n, err := fifo.Write(msg)
	if err != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)

	<- ch_read
	go WriteFifo(fname + common.CS)

	<- ch_read
}
