package panichandle

import (
	"fmt"
	"io"
	"os"
)

func ReadFile(path string) error {
	file, errOpenFile := os.Open(path)
	defer func() {
		file.Close()
		catchedPanic := recover()
		if catchedPanic != nil {
			fmt.Printf("Error occured looks like the path is not a valid file, continue...")
		}
	}()

	if errOpenFile != nil {
		return fmt.Errorf("Error occured when open file %s, because %s", path, errOpenFile.Error())
	}

	res, errRead := io.ReadAll(file)
	if errRead != nil {
		panic(errRead)
	}
	fmt.Println(string(res))

	return nil
}
