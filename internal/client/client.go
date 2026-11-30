package client

import (
	"fmt"
	"syscall"
	"os"
	"tree-nity/internal/common"
)

func ReadFifo(ch chan string) {
	// creating CLIENT FIFO for reading
	fname := common.GetPidFname()
	err := syscall.Mkfifo(fname + common.SC, 0600)
	if err != nil {
    		panic(err)
	}	
	defer os.Remove(fname)
	
	ch <- "SC fifo created"

	// opening CLIENT FIFO for reading
	fifo, err := os.OpenFile(fname + common.SC, os.O_RDONLY, 0600,)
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
        	}
    	}

	ch <- "READ fifo finished"
}

func StartClient() {
	fmt.Println("=====CLIENT=====")
	fmt.Println(common.AHAHAH)

	ch := make(chan string)

	// opening SERVER FIFO for writing
	fifo, err := os.OpenFile(common.SERVER_FILE, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close

	go ReadFifo(ch)
	<- ch

	msg := []byte(common.GetPidFname())
	n, err1 := fifo.Write(msg)
	if err1 != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)

	<- ch
}
