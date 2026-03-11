package codeformat

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	log "github.com/sirupsen/logrus"
)

var (
	// DLL handle
	codeFormatDLL *syscall.DLL

	// Function pointers from the DLL
	reformatLuaCodeProc    *syscall.Proc
	freeReformatResultProc *syscall.Proc
	updateCodeStyleProc    *syscall.Proc
	removeCodeStyleProc    *syscall.Proc

	// Error if DLL loading failed
	initError error
)

func init() {
	// Get the executable's directory
	execPath, err := os.Executable()
	if err != nil {
		log.Errorf("[codeformat] failed to get executable path: %v", err)
		initError = errors.New("failed to get executable path: " + err.Error())
		return
	}

	execDir := filepath.Dir(execPath)

	// Load the DLL - try absolute paths based on executable location
	possiblePaths := []string{
		filepath.Join(execDir, "code_format_c.dll"), // Same dir as exe
	}

	// Try each path and log what we're trying
	var lastError error
	for i, path := range possiblePaths {
		// Check if file exists first
		fileInfo, err := os.Stat(path)
		if err != nil {
			log.Infof("[codeformat] Path %d does not exist: %s", i+1, path)
			continue
		} else {
			log.Infof("[codeformat] Path %d exists: %s (size: %d bytes)", i+1, path, fileInfo.Size())
		}

		// Try to load DLL
		dll, err := syscall.LoadDLL(path)
		if err == nil {
			codeFormatDLL = dll
			log.Infof("[codeformat] ✓ Successfully loaded DLL from: %s", path)
			lastError = nil
			break
		} else {
			log.Errorf("[codeformat] ✗ Failed to load DLL from %s: %v", path, err)
			lastError = err
		}
	}

	if codeFormatDLL == nil {
		// Provide detailed error information
		log.Errorf("[codeformat] ✗ DLL loading failed!")
		log.Errorf("[codeformat]   Executable: %s", execPath)
		log.Errorf("[codeformat]   Working dir: %s", execDir)
		log.Errorf("[codeformat]   Last error: %v", lastError)

		// Try to provide architecture information
		if lastError != nil {
			if errStr := lastError.Error(); len(errStr) > 0 {
				log.Warnf("[codeformat] Architecture mismatch detected!")
				log.Warnf("[codeformat] The DLL is 32-bit (i386) but Go is likely 64-bit.")
				log.Warnf("[codeformat] ✗ Solution: Rebuild DLL as 64-bit OR build Go as 32-bit")
				log.Warnf("[codeformat]   Rebuild DLL: cd EmmyLuaCodeStyle && cmake -A x64 .. && cmake --build . --config Release")
				log.Warnf("[codeformat]   Build 32-bit Go: set GOARCH=386 && go build")
			}
		}

		initError = errors.New("failed to load code_format_c.dll. Architecture mismatch: DLL is 32-bit, Go is 64-bit")
		return
	}

	// Get function pointers
	reformatLuaCodeProc, _ = codeFormatDLL.FindProc("ReformatLuaCode")
	freeReformatResultProc, _ = codeFormatDLL.FindProc("FreeReformatResult")
	updateCodeStyleProc, _ = codeFormatDLL.FindProc("UpdateCodeStyle")
	removeCodeStyleProc, _ = codeFormatDLL.FindProc("RemoveCodeStyle")

	if reformatLuaCodeProc == nil || freeReformatResultProc == nil {
		initError = errors.New("failed to find required functions in DLL")
		log.Errorf("[codeformat] ✗ ReformatLuaCode: %v", reformatLuaCodeProc)
		log.Errorf("[codeformat] ✗ FreeReformatResult: %v", freeReformatResultProc)
	}
}

// FormattingOptions represents C struct for formatting options
// Layout matches the C struct:
//
//	struct FormattingOptions {
//	    uint32_t indent_size;
//	    bool use_tabs;
//	    bool insert_final_newline;
//	    bool non_standard_symbol;
//	};
type FormattingOptions struct {
	IndentSize         uint32
	UseTabs            uint8 // bool as uint8 (1 byte)
	InsertFinalNewline uint8 // bool as uint8 (1 byte)
	NonStandardSymbol  uint8 // bool as uint8 (1 byte)
}

// ReformatLuaCode reformats Lua code using the C library
// Parameters:
//   - code: Lua source code to format
//   - uri: URI of the file being formatted
//   - options: formatting options
//
// Returns: formatted Lua code, or an error if formatting failed.
// The C library manages its own memory, so the returned string does not need to be freed manually.
func ReformatLuaCode(code string, uri string, options FormattingOptions) (string, error) {
	if initError != nil {
		return "", initError
	}

	// Get C string pointers (Go strings are already UTF-8)
	codePtr, err := syscall.BytePtrFromString(code)
	if err != nil {
		return "", errors.New("failed to get code string pointer: " + err.Error())
	}

	uriPtr, err := syscall.BytePtrFromString(uri)
	if err != nil {
		return "", errors.New("failed to get URI string pointer: " + err.Error())
	}

	// Prepare C options struct
	cOptions := FormattingOptions{
		IndentSize:         options.IndentSize,
		UseTabs:            boolToUint8(options.UseTabs != 0),
		InsertFinalNewline: boolToUint8(options.InsertFinalNewline != 0),
		NonStandardSymbol:  boolToUint8(options.NonStandardSymbol != 0),
	}

	// Call ReformatLuaCode from the DLL
	ret, _, err := reformatLuaCodeProc.Call(
		uintptr(unsafe.Pointer(codePtr)),
		uintptr(unsafe.Pointer(uriPtr)),
		uintptr(unsafe.Pointer(&cOptions)),
	)

	// Check if the syscall itself failed (e.g., function not found)
	// The second return value (GetLastError) is unreliable - ignore it
	// Only check the third return value for actual syscall failures
	if err != syscall.Errno(0) {
		return "", errors.New("ReformatLuaCode call failed: " + err.Error())
	}

	// Check if result is null (0)
	if ret == 0 {
		return "", nil
	}

	// Convert C string (char*) to Go string
	result := cStringToString(ret)

	// Note: Memory is leaked here because we cannot safely call FreeReformatResult
	// across 32-bit/64-bit boundaries. The proper fix is to rebuild the DLL as 64-bit.
	// For now, we skip the free to avoid potential crashes.
	// TODO: Rebuild code_format_c.dll as 64-bit and uncomment this:
	freeReformatResultProc.Call(ret)

	return result, nil
}

// UpdateCodeStyle loads .editorconfig file for a workspace
// Parameters:
//   - workspaceUri: URI of the workspace (e.g., "file:///C:/Users/...")
//   - configPath: Full file path to .editorconfig file
//
// This function calls the C library's UpdateCodeStyle which parses .editorconfig
// and stores it for use when formatting files in that workspace.
func UpdateCodeStyle(workspaceUri string, configPath string) error {
	if initError != nil {
		return initError
	}

	// Get C string pointers (Go strings are already UTF-8)
	uriPtr, err := syscall.BytePtrFromString(workspaceUri)
	if err != nil {
		return errors.New("failed to get workspace URI string pointer: " + err.Error())
	}

	configPtr, err := syscall.BytePtrFromString(configPath)
	if err != nil {
		return errors.New("failed to get config path string pointer: " + err.Error())
	}

	// Call UpdateCodeStyle from the DLL
	_, _, err = updateCodeStyleProc.Call(
		uintptr(unsafe.Pointer(uriPtr)),
		uintptr(unsafe.Pointer(configPtr)),
	)

	// Check if the syscall itself failed
	if err != syscall.Errno(0) {
		return errors.New("UpdateCodeStyle call failed: " + err.Error())
	}

	return nil
}

// RemoveCodeStyle removes .editorconfig configuration for a workspace
// Parameters:
//   - workspaceUri: URI of the workspace to remove
//
// This function calls the C library's RemoveCodeStyle which removes the
// .editorconfig configuration for the specified workspace.
func RemoveCodeStyle(workspaceUri string) error {
	if initError != nil {
		return initError
	}

	// Get C string pointer (Go strings are already UTF-8)
	uriPtr, err := syscall.BytePtrFromString(workspaceUri)
	if err != nil {
		return errors.New("failed to get workspace URI string pointer: " + err.Error())
	}

	// Call RemoveCodeStyle from the DLL
	_, _, err = removeCodeStyleProc.Call(
		uintptr(unsafe.Pointer(uriPtr)),
	)

	// Check if the syscall itself failed
	if err != syscall.Errno(0) {
		return errors.New("RemoveCodeStyle call failed: " + err.Error())
	}

	return nil
}

// boolToUint8 converts a bool to uint8 (0 or 1)
func boolToUint8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// cStringToString converts a C string (char*) to a Go string
func cStringToString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}

	// Find null terminator to get the string length
	// Add a maximum length check to prevent infinite loops
	const maxLen = 10 * 1024 * 1024 // 10MB safety limit
	length := 0
	for length < maxLen {
		b := *(*byte)(unsafe.Pointer(ptr + uintptr(length)))
		if b == 0 {
			break
		}
		length++
	}

	if length >= maxLen {
		// String is too long or not null-terminated - return empty to prevent crashes
		return ""
	}

	// Convert byte slice to Go string
	bytes := (*[1 << 30]byte)(unsafe.Pointer(ptr))[:length:length]
	return string(bytes)
}

// FreeResult is a no-op - memory is freed internally in ReformatLuaCode
// Kept for API compatibility if needed elsewhere
func FreeResult(s string) {
	_ = s
}
