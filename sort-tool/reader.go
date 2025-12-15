package main

import(
	"os"
	"fmt"
	"bufio"
)

type SimpleReader struct {

}

func (s *SimpleReader) simpleReadFile(algo SortAlgos, file_name string) {
	myfile, err := os.Open(file_name)
	if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }

	defer myfile.Close()
	scanner := bufio.NewScanner(myfile)

	for scanner.Scan() {
        line := scanner.Text()
		algo.Input(line)
    }

	if err := scanner.Err(); err != nil {
        fmt.Println("Error reading from file:", err)
    }
}