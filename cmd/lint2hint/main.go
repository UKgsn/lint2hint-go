package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "os"
)

type Issue struct {
    File    string `json:"file"`
    Line    int    `json:"line"`
    Code    string `json:"code"`
    Message string `json:"message"`
}

func main() {
    input := flag.String("input", "", "Path to JSON input")
    format := flag.String("format", "md", "Output format: md or json")
    flag.Parse()

    data, err := os.ReadFile(*input)
    if err != nil {
        panic(err)
    }

    var issues []Issue
    if err := json.Unmarshal(data, &issues); err != nil {
        panic(err)
    }

    if *format == "json" {
        out, _ := json.MarshalIndent(issues, "", "  ")
        fmt.Println(string(out))
    } else {
        fmt.Println("# Lint2Hint Report")
        for _, i := range issues {
            fmt.Printf("- %s:%d [%s] %s\n", i.File, i.Line, i.Code, i.Message)
        }
    }
}
