package process

import (
	"os"
	"path/filepath"
	"strconv"
)

func Write(serverPath string, pid int) error {

	//find the Path for Pid
	pidPath := filepath.Join(serverPath,".pid")

	//Convert pid to bytes
	pidbs := []byte(strconv.Itoa(pid))

	if err := os.WriteFile(pidPath,pidbs,0644);err!=nil{
		return err
	}
	return nil
}

func Read(serverPath string) (int, error) {

	//find the Path for Pid
	pidPath := filepath.Join(serverPath,".pid")

	//Read from file
	pidbs,err := os.ReadFile(pidPath)
	if err!=nil{
		return 0,err
	}
	pid,err := strconv.Atoi(string(pidbs))
	if err!=nil{
		return 0,err
	}

	return pid,nil

}

func Delete(serverPath string) error {

	//find the Path for Pid
	pidPath := filepath.Join(serverPath,".pid")

	if err := os.Remove(pidPath);err!=nil{
		return err
	}
	return nil
}
