package server

import (
	"fmt"
	"syscall"
	"os"
	"tree-nity/internal/common"
)

func ReadFifo(ch chan string, fname string) {
	// creating SERVER FIFO for reading
	err := syscall.Mkfifo(fname + common.CS, 0600)
	if err != nil {
    		panic(err)
	}	
	defer os.Remove(fname)
	
	ch <- "CS fifo created"

	// opening SERVER FIFO for reading
	fifo, err := os.OpenFile(fname + common.CS, os.O_RDONLY, 0600,)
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
}

func WriteFifo(fname string) {
	fifo, err := os.OpenFile(fname + common.SC, os.O_WRONLY, 0600,)
	if err != nil {
		panic(err)
	}
	defer fifo.Close() //guarantie the file close

	msg := []byte("ZDAROVA, YA SERVER")
	n, err := fifo.Write(msg)
	if err != nil {
		fmt.Println("Write error:", err)
	}
	fmt.Printf("Sent %d bytes\n", n)
}

func CtlFifo(ch chan string, server_file string) {
	ctl_ch := make(chan string)

	// opening SERVER FIFO for reading
	fifo, err := os.OpenFile(server_file, os.O_RDONLY, 0600,)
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
			fname := string(buffer[:n])
			fmt.Printf("SERVER CTLFIFO received %d bytes: %s\n", n, fname)
			go ReadFifo(ctl_ch, fname)
			<- ctl_ch
			go WriteFifo(fname)
        	}
    	}

	ch <- "control fifo finished"
}

func StartServer() {
	fmt.Println("=====SERVER=====") // REMOVE IN THE END !!!
	server_file := common.GetPidFname("/tmp/.treenity.")
	fmt.Println(server_file)

	ch := make(chan string)

	// creating SERVER FIFO
	common.RM(server_file)	
	err := syscall.Mkfifo(server_file, 0600)
	if err != nil {
    		panic(err)
	}	
	defer os.Remove(server_file)

	go CtlFifo(ch ,server_file)
	<- ch
}
