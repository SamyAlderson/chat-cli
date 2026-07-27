package main

import (
	"fmt"
	"os"
)

func main() {
	// check if file exists
	if _, err := os.Stat("data.txt"); err != nil {
		fmt.Println(err)
		return
	}

	// check if file is a directory
	if fi, err := os.Stat("data.txt"); err != nil {
		fmt.Println(err)
		return
	} else if fi.IsDir() {
		fmt.Println("data.txt is a directory")
		return
	}

	// check if file is readable
	if err := os.Open("data.txt"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("File is good")
}