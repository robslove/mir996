package lsp

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"robslove.com/mir996/lsp/protocol"
)

func _luaCheck(content []byte, diagnostics *protocol.PublishDiagnosticsParams) (fixjjsdkheads map[string]string, unusedjjsdkheads map[string]string) {
	fixjjsdkheads = map[string]string{}
	unusedjjsdkheads = map[string]string{}

	executablePath, _ := os.Executable()
	binaryPath := filepath.Join(filepath.Dir(executablePath), "..", "codescan", "luacheck.exe")
	configPath := filepath.Join(filepath.Dir(executablePath), "..", "codescan", ".luacheckrc")

	args := []string{"-", "--config", configPath, "--codes", "--no-self", "--no-unused-args",
		"--ignore", "111", "112", "113", // global var
		"311", "421"}
	cmd := exec.Command(binaryPath, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	_, err = stdin.Write(content)
	if err != nil {
		return
	}
	stdin.Close()

	var buf bytes.Buffer
	_, err = buf.ReadFrom(stdout)
	if err != nil {
		return
	}

	_luaCheckParse(buf, diagnostics, fixjjsdkheads, unusedjjsdkheads)
	return
}

func _luaCheckParse(buf bytes.Buffer, diagnostics *protocol.PublishDiagnosticsParams, fixjjsdkheads map[string]string, unusedjjsdkheads map[string]string) {
	diagnosticStr := buf.String()
	diagnosticStr = strings.TrimRight(diagnosticStr, "\n")
	if len(diagnosticStr) > 0 {
		diagnosticInfos := strings.Split(diagnosticStr, "\r\n")
		if len(diagnosticInfos) > 3 {
			diagnosticInfos = diagnosticInfos[2 : len(diagnosticInfos)-2]

			pattern := regexp.MustCompile(`(?:\S+:\s*)?(\d+):(\d+):\s*(.+)`)
			for _, info := range diagnosticInfos {
				match := pattern.FindStringSubmatch(info)
				if len(match) == 4 {
					lineNumber, _ := strconv.Atoi(match[1])
					byteNumber, _ := strconv.Atoi(match[2])
					description := match[3]

					pos1 := protocol.Position{
						Line:      uint32(lineNumber) - 1,
						Character: uint32(byteNumber) - 1,
					}
					pos2 := protocol.Position{
						Line:      uint32(lineNumber) - 1,
						Character: uint32(byteNumber) - 1,
					}
					ra := protocol.Range{
						Start: pos1,
						End:   pos2,
					}
					var diagnostic protocol.Diagnostic
					diagnostic.Range = ra
					diagnostic.Message = description
					diagnostic.Severity = protocol.SeverityWarning
					diagnostics.Diagnostics = append(diagnostics.Diagnostics, diagnostic)
				}
			}
		}
	}
}
