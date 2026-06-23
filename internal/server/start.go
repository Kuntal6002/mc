package server

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Kuntal6002/mc/internal/logs"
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

stdout, err := cmd.StdoutPipe()
if err != nil {
	return err
}

stderr, err := cmd.StderrPipe()
if err != nil {
	return err
}


if err := cmd.Start(); err != nil {
	return err
}

if err := process.Write(srvName.Path, cmd.Process.Pid); err != nil {
	return err
}

// Start streaming logs.
go logs.Stream(stdout)
go logs.Stream(stderr)


// Channel to notify when Java exits.
exitCh := make(chan error)
//Channel to take input from Keyboard and notify main to kill Java Server
signalCh := make(chan os.Signal,1)

//Wait for Ctrl-C command
signal.Notify(signalCh,os.Interrupt,syscall.SIGTERM)


// Wait for the process in another goroutine.
go func() {
	exitCh <- cmd.Wait()
}()

defer signal.Stop(signalCh)

select {
	case <-signalCh:
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
        	return err
    	}

		err:= <-exitCh
		// Cleanup.
		if delErr := process.Delete(srvName.Path); delErr != nil {
			return delErr
		}
		return err

	case err := <-exitCh:
		if delErr := process.Delete(srvName.Path); delErr != nil {
			return delErr
		}
		// Block until Java exits.
		fmt.Printf("Server %q exited\n", serverName)
		return err
	}
}
//TODO
// Milestone 9 TODO

// - [ ] Stream stderr
// - [ ] Event-based log channel
// - [ ] Timeout before SIGKILL
// - [ ] Refactor supervisor package
// - [ ] Better cleanup
// - [ ] Structured logging
