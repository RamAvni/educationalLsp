package main

import (
	"bufio"
	"educationalLsp/rpc"
	"log"
	"os"
)

func main() {
	logger := getLogger("/home/ramavni/personal/z/learning/lsp/educationalLsp/log.txt")
	logger.Println("I HAVE RISEN YET AGAIN!")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	for scanner.Scan() {
		msg := scanner.Text()
		handleMessage(logger, msg)
	}

}

func handleMessage(logger *log.Logger, msg any) {
	logger.Println(msg)
}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic("Hey! BAD file!")
	}

	return log.New(logfile, "[educationalLsp]", log.Ldate|log.Ltime|log.Lshortfile)

}
