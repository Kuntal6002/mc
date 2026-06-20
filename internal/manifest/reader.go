package manifest

import (
	"os"
	"gopkg.in/yaml.v3"
)

func Read(path string) (Manifest,error) {
	var m Manifest
	data,err := os.ReadFile(path)
	if err!=nil{
		return m,err
	}
	err = yaml.Unmarshal(data,&m)
	return m,err

}
