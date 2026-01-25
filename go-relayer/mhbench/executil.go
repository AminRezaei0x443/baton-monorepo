package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

type CmdResult struct {
	Stdout string
	Stderr string
	Code   int
}

func runCmd(ctx context.Context, name string, args ...string) (CmdResult, error) {
	sArgs := sanitizeArgs(args)
	logKV("RUN", "cmd", shortCmd(name), "args", strings.Join(sArgs, " "))
	cmd := exec.CommandContext(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	start := time.Now()
	err := cmd.Start()
	if err != nil {
		logKV("RUN-ERR", "cmd", shortCmd(name), "err", err)
		return CmdResult{}, err
	}
	wait := make(chan error, 1)
	go func() { wait <- cmd.Wait() }()
	select {
	case e := <-wait:
		code := 0
		if e != nil {
			if exit, ok := e.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				code = -1
			}
		}
		dur := time.Since(start)
		logKV("EXIT", "cmd", shortCmd(name), "code", code, "dur", dur, "stdout", trimLines(out.String()), "stderr", trimLines(errb.String()))
		return CmdResult{Stdout: out.String(), Stderr: errb.String(), Code: code}, e
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		logKV("CANCELED", "cmd", shortCmd(name))
		return CmdResult{}, ctx.Err()
	}
}

func rlyCmd(ctx context.Context, rly string, home string, args ...string) (CmdResult, error) {
	argv := append([]string{"--home=" + home}, args...)
	return runCmd(ctx, rly, argv...)
}

func now() time.Time { return time.Now() }

func trimLines(s string) string {
	return strings.TrimSpace(s)
}
