package logs

import (
	"bufio"
	"fmt"
	"io"
)

func Stream(r io.Reader){
	scanner := bufio.NewScanner(r)

	for scanner.Scan(){
		fmt.Println(scanner.Text())
	}

	if err := scanner.Err();err!=nil{
		fmt.Println(err)
	}
}
