package main

import (
    "fmt"
    "path/filepath"
    "strings"
    "sync"
    "time"
)

var (
    verbose = true
    logMu   sync.Mutex
)

func setVerbose(v bool) { verbose = v }

func ts() string { return time.Now().Format("2006-01-02T15:04:05.000Z07:00") }

func logf(format string, args ...interface{}) {
    if !verbose { return }
    logMu.Lock()
    defer logMu.Unlock()
    fmt.Printf("[%s] "+format+"\n", append([]interface{}{ts()}, args...)...)
}

func logKV(msg string, kv ...interface{}) {
    if !verbose { return }
    var b strings.Builder
    b.WriteString(msg)
    for i := 0; i+1 < len(kv); i += 2 {
        b.WriteString(" ")
        b.WriteString(fmt.Sprint(kv[i]))
        b.WriteString("=")
        b.WriteString(fmt.Sprint(kv[i+1]))
    }
    logf(b.String())
}

// sanitizeArgs masks sensitive values (e.g., mnemonics for `rly keys restore`).
func sanitizeArgs(args []string) []string {
    out := make([]string, len(args))
    copy(out, args)
    for i := 0; i < len(out)-1; i++ {
        if out[i] == "keys" && i+1 < len(out) && out[i+1] == "restore" {
            // mnemonic is the last arg in our usage
            out[len(out)-1] = "********"
            break
        }
    }
    return out
}

func shortCmd(name string) string { return filepath.Base(name) }

