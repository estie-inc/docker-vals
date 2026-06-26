package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type protocolMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func emit(msgType, msg string) {
	data, _ := json.Marshal(protocolMessage{Type: msgType, Message: msg})
	fmt.Fprintln(os.Stdout, string(data))
}

func emitInfo(msg string)          { emit("info", msg) }
func emitError(msg string)         { emit("error", msg) }
func emitSetenv(key, value string) { emit("rawsetenv", key+"="+value) }
