package server

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/Kuntal6002/mc/internal/process"
)

func Start(serverName string) error {
	srvName,err:=Get(serverName)
	if err!=nil{
		return err
	}

	jarPath := filepath.Join(srvName.Path, "server.jar")

	//Verify the Jar Exists or not
	_,err = os.Stat(jarPath)
	if err!=nil{
		return err
	}

	//Find Java Exists in Path or not
	_,err = exec.LookPath("java")
	if err!=nil{
		return fmt.Errorf("java not found in PATH: %w", err)
	}

	//Set Command to Run the Jar
	cmd := exec.Command("java","-jar","server.jar")

	//Set command director to Server's actual path
	cmd.Dir = srvName.Path

	//Check Pid is there or not
	pid,err:= process.Read(srvName.Path)
	if os.IsNotExist(err){
		fmt.Println("No Pid file found")
	}else if err!=nil{
		return err
	}

	if pid!=0{
		proc,err := os.FindProcess(pid)
		if err!=nil{
			return err
		}
		if err:= proc.Signal(syscall.Signal(0));err==nil{
			return fmt.Errorf("Server is already Running")
		}else{
			fmt.Printf("Found stale PID. Removing...")
			if err := process.Delete(srvName.Path); err != nil {
    			return err
			}
		}

	}

	if err := cmd.Start(); err != nil {
		return err
	}

	if err := process.Write(srvName.Path,cmd.Process.Pid); err != nil {
		return err
	}

	return nil
}

