package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func BuildWasmFromMainRS(cargoToml string, mainRSContent string) RedisObject {
	result := RedisObject{Success: false}

	tmpDir, err := os.MkdirTemp("", "rust-project")
	if err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to create temporary directory: %v", err))
		return result
	}
	defer os.RemoveAll(tmpDir)

	projectDir := filepath.Join(tmpDir, "project")
	if err := exec.Command("cargo", "new", "--lib", projectDir).Run(); err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to create rust project: %v", err))
		return result
	}

	if err := os.WriteFile(filepath.Join(projectDir, "Cargo.toml"), []byte(cargoToml), 0644); err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to write Cargo.toml: %v", err))
		return result
	}
	if err := os.WriteFile(filepath.Join(projectDir, "src", "lib.rs"), []byte(mainRSContent), 0644); err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to write lib.rs: %v", err))
		return result
	}

	ctx, cancel := context.WithTimeout(context.Background(), compileTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cargo", "build", "--target", "wasm32-unknown-unknown", "--release")
	cmd.Dir = projectDir
	combinedOutput, err := cmd.CombinedOutput()
	if err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to compile rust project: %s", strings.TrimSpace(string(combinedOutput))))
		return result
	}

	wasmFiles, err := filepath.Glob(filepath.Join(projectDir, "target", "wasm32-unknown-unknown", "release", "*.wasm"))
	if err != nil || len(wasmFiles) == 0 {
		result.Message = base64Encoder("wasm file does not exist")
		return result
	}

	wasmData, err := os.ReadFile(wasmFiles[0])
	if err != nil {
		result.Message = base64Encoder(fmt.Sprintf("failed to read wasm file: %v", err))
		return result
	}

	result.Success = true
	result.Message = base64Encoder("Compilation successful!")
	result.Wasm = base64Encoder(string(wasmData))
	return result
}
