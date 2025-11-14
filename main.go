package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/atotto/clipboard"
)

type RequestPayload struct {
	Secret string `json:"secret"`
	Text   string `json:"text"`
}

func pasteHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	var data RequestPayload
	json.Unmarshal(body, &data)

	// Shared secret check
	if data.Secret != "12345" {
		w.Write([]byte(`{"success":false,"msg":"Unauthorized"}`))
		return
	}

	// Write to clipboard inside VM
	clipboard.WriteAll(data.Text)

	w.Write([]byte(`{"success":true,"msg":"Pasted"}`))
}

func main() {
	http.HandleFunc("/paste", pasteHandler)

	fmt.Println("VM Agent running on :5001...")
	http.ListenAndServe(":5001", nil)
}
