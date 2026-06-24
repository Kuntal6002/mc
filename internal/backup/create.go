package backup

import (
	"fmt"
	"io/fs"

	"path/filepath"
)




func Create(srcPath string) (string, error) {

    err := filepath.WalkDir(srcPath, func(path string, d fs.DirEntry, err error) error {
        fmt.Println(path)
        return nil
    })

    if err != nil {
        return "", err
    }

    return "", nil
}
