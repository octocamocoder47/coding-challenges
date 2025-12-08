package main

import (
	"fmt"
	"os"
	"strings"
	"io"
	"unicode/utf8"
	"slices"
)

// this doesn't give expected output because of multibyte characters.
// In UTF-8, characters can be multiple bytes (e.g., BOM = 3 bytes, emojis = 4 bytes).
// func count_chars(arr []string) int {
// 	char_count := 0
// 	for _, line := range arr {
// 		for _, word := range strings.Fields(line) {
// 			char_count += len(word) + 1
// 		}
// 		// char_count -= 1
// 	}

// 	return char_count
// }

func count_lines(file_content string) (int) {
	// arr := strings.Split(file_content, "\n") // this doen't work because if line has only newline character it will count it as a line which is wrong.
	arr := slices.Collect(strings.Lines(file_content))
	return len(arr)
}

func count_words(file_content string) (int) {
	// arr := strings.Split(file_content, "\n")
	arr := slices.Collect(strings.Lines(file_content))
	var words_count = 0
	for _, line := range arr {
		words_count += len(strings.Fields(line))
		// words_count += len(strings.Split(line, " ")) // doesn't work becaus when there are consecutive spaces it shows more number
	}
	return words_count
}

func readFileInput(file_name string) ([]byte, string, error) {
	var data, err = os.ReadFile(file_name)
	if err != nil {
		return nil, "", err
	}

	var File_content = string(data)
	return data, File_content, nil
}

func readStdInput() ([]byte, string, error) {
	var data, err = io.ReadAll(os.Stdin)
    if err != nil {
        return nil, "", err
    }

	var File_content = string(data)
	return data, File_content, nil
}

func temp(args []string) {
	fmt.Println(args)

	if args[0] == "-c" {
		var file_info, err = os.Stat(args[1])
		// if file_info, err := os.Stat(args[1]); err != nil {
		// 	fmt.Print(err)
		// 	return
		// }
		if err != nil {
			fmt.Print(err)
			return
		}
		fmt.Printf("%d %v\n", file_info.Size(), args[1])
	}
}

func main() {
	var args = os.Args[1:]

	switch args[0] {
	case "-c":
		if len(args) < 2{
			data, _, err := readStdInput()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Printf("%v\n", len(data))
		} else {
			data, _, err := readFileInput(args[1])
			if err != nil {
				fmt.Print(err)
				return
			}
			fmt.Printf("%v %v\n", len(data), args[1])
		}
	
	case "-l":
		if len(args) < 2{
			_, file_content, err := readStdInput()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Printf("%v\n", count_lines(file_content))
		} else {
			_, file_content, err := readFileInput(args[1])
			if err != nil {
				fmt.Print(err)
				return
			}
			fmt.Printf("%v %v\n", count_lines(file_content), args[1])
		}
	
	case "-w":
		if len(args) < 2{
			_, file_content, err := readStdInput()
			if err != nil {
				fmt.Println(err)
				return
			}
			words_count := count_words(file_content)
			fmt.Printf("%v\n", words_count)
		} else {
			_, file_content, err := readFileInput(args[1])
			if err != nil {
				fmt.Print(err)
				return
			}
			words_count := count_words(file_content)
			fmt.Printf("%v %v\n", words_count, args[1])
		}
	
	case "-m":
		if len(args) < 2{
			_, file_content, err := readStdInput()
			if err != nil {
				fmt.Println(err)
				return
			}
			char_count := utf8.RuneCountInString(file_content)
			fmt.Printf("%v\n", char_count)
		} else {
			_, file_content, err := readFileInput(args[1])
			if err != nil {
				fmt.Print(err)
				return
			}
			char_count := utf8.RuneCountInString(file_content)
			fmt.Printf("%v %v\n", char_count, args[1])
		}
	
	case "-h":
		println("wc [<option>] <filename>")
		println("Options:")
		println("-c   this outputs the number of bytes in a file")
		println("-l   this outputs the number of lines in a file")
		println("-w   this outputs the number of words in a file")
		println("-m   this outputs the number of characters in a file")

		println("Examples: ")
		println("wc file_name")
		println("Output: l w c file_name")
		println("")
		println("cat file_name | wc -l")
		println("Outputs the number of lines taking text from standard input.")

	default:
		data, file_content, err := readFileInput(args[0])
		if err != nil {
			fmt.Print(err)
			return
		}
		words_count := count_words(file_content)
		fmt.Printf("%v %v %v %v\n", count_lines(file_content), words_count, len(data), args[0])
	}

	return
}
