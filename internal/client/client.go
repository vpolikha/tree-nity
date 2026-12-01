package client

import (
	"fmt"
	"syscall"
	"os"
	"tree-nity/internal/common"
)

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

func StartClient() {
	fmt.Println("=====CLIENT=====")
	fmt.Println(common.AHAHAH)

	ch_read := make(chan string)
	// ch_write := make(chan string)

	fname := common.GetPidFname()
	common.RM(fname + common.SC)	
	common.RM(fname + common.CS)	

	// opening SERVER FIFO for writing
	fifo, err := os.OpenFile(common.SERVER_FILE, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close
	go ReadFifo(ch_read, fname + common.SC)
	<- ch_read

	msg := []byte(common.GetPidFname())
	n, err1 := fifo.Write(msg)
	if err1 != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)

	<- ch_read
	go WriteFifo(fname + common.CS)

	<- ch_read
	// <- ch_write
}
