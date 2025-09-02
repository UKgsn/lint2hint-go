package main

import (
    "os/exec"
    "testing"
)

func TestRun(t *testing.T) {
    cmd := exec.Command("go", "run", "cmd/lint2hint/main.go", "--input", "sample.json", "--format", "json")
    out, err := cmd.CombinedOutput()
    if err != nil {
        t.Fatal(err)
    }
    if len(out) == 0 {
        t.Fatal("no output")
    }
}
