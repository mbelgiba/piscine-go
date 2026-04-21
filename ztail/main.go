package main

import (
	"os"
)

func main() {
	args := os.Args
	if len(args) < 4 || args[1] != "-c" {
		return
	}

	byteCount := 0
	for _, r := range args[2] {
		if r < '0' || r > '9' {
			return
		}
		byteCount = byteCount*10 + int(r-'0')
	}

	files := args[3:]
	exitCode := 0
	multi := len(files) > 1

	for i, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			os.Stderr.Write([]byte(err.Error() + "\n"))
			exitCode = 1
			continue
		}

		if multi {
			if i > 0 {
				os.Stdout.Write([]byte("\n"))
			}
			os.Stdout.Write([]byte("==> " + file + " <==\n"))
		}

		start := len(data) - byteCount
		if start < 0 {
			start = 0
		}
		os.Stdout.Write(data[start:])
	}

	os.Exit(exitCode)
}
