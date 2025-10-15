package main

import (
	"bufio"
	"educationalLsp/lsp"
	"educationalLsp/rpc"
	"encoding/json"
	"log"
	"os"
)

func main() {
	logger := getLogger("/home/ramavni/personal/z/learning/lsp/educationalLsp/log.txt")
	logger.Println("I HAVE RISEN YET AGAIN!")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(rpc.Split)

	for scanner.Scan() {
		msg := scanner.Bytes()
		method, contents, err := rpc.DecodeMessage(msg)
		if err != nil {
			logger.Printf("Got an Error: %s", err)
			continue
		}

		handleMessage(logger, method, contents)
	}

}

func handleMessage(logger *log.Logger, method string, contnents []byte) {
	logger.Printf("Recieved message with method: %s", method)

	switch method {
	case "initialize":
		var request lsp.InitializeRequest
		if err := json.Unmarshal(contnents, &request); err != nil {
			logger.Printf("Hey, we couldn't parse this: %s", err)
		}

		logger.Printf("Connected to: %s %s",
			request.Params.ClientInfo.Name,
			request.Params.ClientInfo.Version)

		msg := lsp.NewInitializeResponse(request.ID)
		reply := rpc.EncodeMessage(msg)
		logger.Printf("Sending Reply.. : %v", reply)
		os.Stdout.Write([]byte(reply))

		logger.Print("Sent the reply")

	case "textDocument/didOpen":
		var request lsp.DidOpenTextDocumentNotification
		if err := json.Unmarshal(contnents, &request); err != nil {
			logger.Printf("Hey, we couldn't parse this: %s", err)
		}

		logger.Printf("Opened: %s %s",
			request.Params.TextDocument.URI, request.Params.TextDocument.Text)
	}
}

func getLogger(filename string) *log.Logger {
	logfile, err := os.OpenFile(filename, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if err != nil {
		panic("Hey! BAD file!")
	}

	return log.New(logfile, "[educationalLsp]", log.Ldate|log.Ltime|log.Lshortfile)

}
