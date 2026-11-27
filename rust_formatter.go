package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func runFormatter(inputCode string) ([]byte, error) {
	return runFormatterWithContext(context.Background(), inputCode)
}

func runFormatterWithContext(ctx context.Context, inputCode string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "rustfmt")
	cmd.Stdin = strings.NewReader(inputCode)
	var stdOut bytes.Buffer
	var stdErr bytes.Buffer
	cmd.Stdout = &stdOut
	cmd.Stderr = &stdErr

	if err := cmd.Run(); err != nil {
		if stdErr.Len() > 0 {
			return nil, fmt.Errorf("rustfmt failed: %s", strings.TrimSpace(stdErr.String()))
		}
		return nil, fmt.Errorf("rustfmt failed: %w", err)
	}

	return stdOut.Bytes(), nil
}
