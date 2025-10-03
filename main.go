package main

import (
	"encoding/json"
	"fmt"

	"github.com/tidwall/pretty"
)

func main() {
	result := map[string]interface{}{
		"url":    "https://golang.org",
		"status": 200,
		"time":   "123ms",
	}

	raw, _ := json.Marshal(result)
	fmt.Println(string(pretty.Pretty(raw)))
}
