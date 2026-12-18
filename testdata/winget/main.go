// A native stand-in for winget. Never contact a package source.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	if os.Getenv("ZLIB_TEST_NESTED") != "" {
		panic("second update started")
	}
	fmt.Println("args=" + strings.Join(os.Args[1:], " "))
	target := os.Getenv("ZLIB_TEST_WINGET_TARGET")
	f, err := os.OpenFile(target, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	f.Close()
	fmt.Println("executable unlocked")
	second := exec.Command(target, "update")
	second.Env = append(os.Environ(), "ZLIB_TEST_NESTED=1")
	output, err := second.CombinedOutput()
	fmt.Print(string(output))
	if err == nil {
		panic("concurrent update accepted")
	}
	code, err := strconv.Atoi(os.Getenv("ZLIB_TEST_EXIT"))
	if err != nil {
		panic(err)
	}
	os.Exit(code)
}
