package main

import (
	"os"
	"upbin/ufs"
	"upbin/ulog"
)

func main() {

	paths := os.Args[1:]

	for _, path := range paths {

		err := ufs.Mkall(path)

		if err != nil {
			ulog.LogError(err.Error())
			os.Exit(1)
		}
	}
}
