package server

import (
	"fmt"
	"os"

	"github.com/Kuntal6002/mc/internal/process"
	"syscall"
)


func Stop(name string) error {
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

	//Looks for Running Process by it's ID
	proc,err := os.FindProcess(pid)
	if err != nil {
    	return err
	}

	//Send SIGTERM
	if err := proc.Signal(syscall.SIGTERM);err!=nil{
		return err
	}
		//Delete PID
	if err := process.Delete(srv.Path); err != nil {
		return err
	}

		fmt.Printf(
    	"Server : %s\nPID    : %d\nStatus : Stopping Server...\n",
    	srv.Manifest.Name,
    	pid,
	)
	
	return nil
}
