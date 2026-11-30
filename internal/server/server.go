package server

import (
	"fmt"
	"syscall"
	"os"
	"tree-nity/internal/common"
)

func WriteFifo(fname string) {
	fifo, err := os.OpenFile(fname + common.SC, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close

	msg := []byte("PRIVET PARIKMAHERU")
	n, err := fifo.Write(msg)
	if err != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)
}

func CtlFifo(ch chan string) {
	// opening SERVER FIFO for reading
	fifo, err := os.OpenFile(common.SERVER_FILE, os.O_RDONLY, 0600,)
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
			fmt.Printf("SERVER CTLFIFO received %d bytes: %q\n", n, buffer[:n])
			go WriteFifo(string(buffer[:n]))
        	}
    	}

	ch <- "control fifo finished"
}

func StartServer() {
	fmt.Println("=====SERVER=====")
	fmt.Println(common.AHAHAH)

	ch := make(chan string)

	// creating SERVER FIFO
	err := syscall.Mkfifo(common.SERVER_FILE, 0600)
	if err != nil {
    		panic(err)
	}	
	defer os.Remove(common.SERVER_FILE)

	go CtlFifo(ch)
	<- ch
}
