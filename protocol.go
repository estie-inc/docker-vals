package dockervals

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

func EmitInfo(msg string)             { emit("info", msg) }
func EmitError(msg string)            { emit("error", msg) }
func EmitRawSetenv(key, value string) { emit("rawsetenv", key+"="+value) }
