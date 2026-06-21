package server

import (
	"fmt"
	"os"

	"github.com/Kuntal6002/mc/internal/process"
	"syscall"
)


func Status(name string) error {
	//Get a Server by it's name
	srv,err := Get(name)
	if err!=nil{
		return err
	}

	//Find the current Pid from the File
	pid,err := process.Read(srv.Path)
	if err!=nil{
		return err
	}


	proc,err := os.FindProcess(pid)
	if err != nil {
    	return err
	}
	if err := proc.Signal(syscall.Signal(0));err!=nil{
		fmt.Printf(
    	"Server : %s\nPID    : %d\nStatus : Running\n",
    	srv.Manifest.Name,
    	pid,
	)
	}else{
		fmt.Printf(
    	"Server : %s\nPID    : %d\nStatus : Running\n",
    	srv.Manifest.Name,
    	pid,
	)
	}
	return nil
}
