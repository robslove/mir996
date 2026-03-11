package lsp

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"

	"robslove.com/mir996/lsp/codeformat"
	"robslove.com/mir996/lsp/protocol"
	"robslove.com/mir996/lsp/util"

	log "github.com/sirupsen/logrus"
)

type FileStruct struct {
	path        string
	chunk       []ast.Stmt
	modulenames []string          // 自创建模块
	submodules  map[string]string // 引用模块
	cnn         [][]string        // 代码复杂度
}

func (fs *FileStruct) findModuleName(name string) bool {
	for _, modulename := range fs.modulenames {
		if modulename == name {
			return true
		}
	}
	return false
}

func (fs *FileStruct) findSubModule(name string) (string, bool) {
	module, ok := fs.submodules[name]
	return module, ok
}

type Folder struct {
	path string
	name string
}

var (
	__folders []Folder

	__fileStructs = make(map[string]FileStruct)
	__fileCaches  = make(map[string][]byte)
)

// 工程项目的前缀
// windows平台的前缀是 file:///
// mac平台的前缀是file://
var PreFixStr string = "file:///"

func _initWorkspaceFolders(workspaceFolders []protocol.WorkspaceFolder) []Folder {
	var folders = []Folder{}
	if len(workspaceFolders) == 0 {
		return folders
	}

	for _, folder := range workspaceFolders {
		folders = append(folders, Folder{path: VscodeURIToPath(folder.URI), name: folder.Name})
	}
	for _, folder := range folders {
		if folder.name == "module" {
			return folders
		}
	}

	// 有mahjong开头的文件夹，添加mahjongunion和mahpubcd文件夹
	foundMatchingFolder := false
	for _, folder := range folders {
		if strings.HasPrefix(folder.name, "mahjong") && folder.name != "mahjongtp" {
			foundMatchingFolder = true
			break
		}
	}
	if foundMatchingFolder {
		attachFolderNames := []string{"mahjongunion", "mahpubcd"}
		existingFolders := make(map[string]bool)
		for _, folder := range workspaceFolders {
			existingFolders[folder.Name] = true
		}
		for _, foldername := range attachFolderNames {
			if !existingFolders[foldername] {
				folders = append(folders, Folder{
					path: strings.TrimSuffix(folders[0].path, folders[0].name) + foldername,
					name: foldername,
				})
			}
		}
	}

	return folders
}

func _handleFiles(filePaths []string) {
	log.Debug("HandleFiles ...")

	for _, filePath := range filePaths {
		_handleFile(filePath, false)
	}
}

func _handleFile(path string, withcnn bool) {
	modulenames := []string{}
	submodules := map[string]string{}

	var _parseModules func([]ast.Stmt)
	_parseModules = func(stmts []ast.Stmt) {
		for _, stmt := range stmts {
			switch st := stmt.(type) {
			case *ast.LocalAssignStmt:
				for idx, expr := range st.Exprs {
					if idx < len(st.Names) {
						name := st.Names[idx]
						switch ex := expr.(type) {
						case *ast.FuncCallExpr:
							if ex.Func != nil {
								if identExpr, ok := ex.Func.(*ast.IdentExpr); ok {
									switch identExpr.Value {
									case "class":
										modulenames = append(modulenames, name)
									case "import":
										if len(ex.Args) > 0 {
											if stringExpr, ok := ex.Args[0].(*ast.StringExpr); ok {
												submodules[name] = _importModule(path, stringExpr.Value)
											}
										}
									case "require":
										if len(ex.Args) > 0 {
											if stringExpr, ok := ex.Args[0].(*ast.StringExpr); ok {
												submodules[name] = stringExpr.Value
											}
										}
									}
								}
							}
						}
					}
				}
			case *ast.FuncDefStmt:
				_parseModules(st.Func.Stmts)
			case *ast.FuncCallStmt:
				switch ex := st.Expr.(type) {
				case *ast.FuncCallExpr:
					for _, arg := range ex.Args {
						switch a := arg.(type) {
						case *ast.FunctionExpr:
							_parseModules(a.Stmts)
						}
					}
				}
			case *ast.IfStmt:
				_parseModules(st.Then)
				_parseModules(st.Else)
			}
		}
	}

	chunk := _parseChunk(path)
	_parseModules(chunk)

	// local XXX = {} 类型的模块
	chunklen := len(chunk)
	if chunklen > 0 {
		stmt := chunk[chunklen-1]
		if st, ok := stmt.(*ast.ReturnStmt); ok {
			if len(st.Exprs) > 0 {
				if ex, ok := st.Exprs[0].(*ast.IdentExpr); ok {
					found := false
					for _, name := range modulenames {
						if name == ex.Value {
							found = true
							break
						}
					}
					if !found {
						modulenames = append(modulenames, ex.Value)
					}
				}
			}
		}
	}

	if withcnn {
		cnn := _scanModuleCNN(path)
		module := _path2Moudle(path)
		__fileStructs[module] = FileStruct{
			path:        path,
			chunk:       chunk,
			modulenames: modulenames,
			submodules:  submodules,
			cnn:         cnn,
		}
	} else {
		module := _path2Moudle(path)
		__fileStructs[module] = FileStruct{
			path:        path,
			chunk:       chunk,
			modulenames: modulenames,
			submodules:  submodules,
		}
	}
}

func _module2Struct(module string) (FileStruct, bool) {
	fileStruct, ok := __fileStructs[module]
	return fileStruct, ok
}

func _parseChunk(path string) []ast.Stmt {
	file, err := os.Open(path)
	if err != nil {
		return []ast.Stmt{}
	}
	defer file.Close()

	buffer := make([]byte, 4)
	_, err = file.Read(buffer)
	if err != nil {
		return []ast.Stmt{}
	}
	if string(buffer) == "JJXX" {
		return []ast.Stmt{}
	}
	file.Seek(0, 0)

	// 语法错误、加密文件都会导致解析错误
	chunk, err := parse.Parse(file, path)
	if err != nil {
		log.Infof("parse.Parse err=%s", err.Error())
		return []ast.Stmt{}
	}
	return chunk
}

func _scanModuleCNN(path string) (cnn [][]string) {
	executablePath, _ := os.Executable()
	pythonPath := filepath.Join(filepath.Dir(executablePath), "..", "python", "python-3.9.9-embed-amd64", "python.exe")
	lizardPath := filepath.Join(filepath.Dir(executablePath), "..", "python", "lizard.py")
	cmd := exec.Command(pythonPath, lizardPath, path)
	output, _ := cmd.Output()

	splits := strings.Split(string(output), "\r\n")

	lines := []string{}
	for i, split := range splits {
		if i < 3 {
			continue
		}
		if strings.Contains(split, "file analyzed.") {
			break
		}
		lines = append(lines, split)
	}

	for _, line := range lines {
		linecnn := []string{}
		fields := strings.Fields(line)
		for _, field := range fields {
			subFields := strings.Split(field, "@")
			linecnn = append(linecnn, subFields...)
		}
		cnn = append(cnn, linecnn)
	}

	return
}

// Previously used bytes converted to rune.
// Now use the high bit to determine how many bits the character occupies.
func offsetForStartAndEnd(contents []byte, startPos protocol.Position, endPos protocol.Position) (startOffset int, endOffset int, err error) {
	line := uint32(0)
	col := uint32(0)
	offset := 0
	startFlag := false
	endFlag := false

	getCharBytes := func(b byte) int {
		num := 0
		for b&(1<<uint32(7-num)) != 0 {
			num++
		}
		return num
	}

	for index := 0; index < len(contents); index++ {
		if !startFlag {
			if line == startPos.Line && col == startPos.Character {
				startOffset = offset
				startFlag = true
			}
		}

		if !startFlag {
			if (line == startPos.Line && col > startPos.Character) || line > startPos.Line {
				return 0, 0, fmt.Errorf("character %d (zero-based) is beyond line %d boundary (zero-based)", startPos.Character, startPos.Line)
			}
		}

		if startFlag && !endFlag {
			if line == endPos.Line && col == endPos.Character {
				endOffset = offset
				endFlag = true

				// 两个都找到了
				return startOffset, endOffset, nil
			}

			if (line == endPos.Line && col > endPos.Character) || line > endPos.Line {
				return 0, 0, fmt.Errorf("character %d (zero-based) is beyond line %d boundary (zero-based)", endPos.Character, endPos.Line)
			}
		}
		curChar := contents[index]
		if curChar > 127 {
			curCharBytes := getCharBytes(curChar)
			index += curCharBytes - 1
			offset += curCharBytes - 1
		}
		offset++
		if curChar == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	if startFlag && line == endPos.Line && col == endPos.Character {
		return startOffset, offset, nil
	}
	if !startFlag && line == startPos.Line && col == startPos.Character &&
		line == endPos.Line && col == endPos.Character {
		return offset, offset, nil
	}
	if line == 0 {
		return 0, 0, fmt.Errorf("character %d (zero-based) is beyond first line boundary", startPos.Character)
	}
	return 0, 0, fmt.Errorf("file only has %d lines", line+1)
}

func _scanWorkspaceFolders(folders []Folder) []string {
	filePaths := []string{}

	for _, floder := range folders {
		filepath.Walk(floder.path, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				log.Error(err)
				return err
			}

			path = strings.Replace(path, "\\", "/", -1)

			filters := []string{".svn", ".git", ".vscode", "IgnoreDir"}
			for _, filter := range filters {
				if strings.HasSuffix(path, filter) {
					return filepath.SkipDir
				}
			}

			if !info.IsDir() &&
				!strings.Contains(path, "/module/_") &&
				!strings.Contains(path, "/res/") &&
				!strings.Contains(path, "/pb/proto/") &&
				util.IsLuaFile(path) {
				filePaths = append(filePaths, path)
			}

			return nil
		})
	}
	return filePaths
}

func _findFilePath(path string) (string, string) {
	for _, floder := range __folders {
		if strings.HasPrefix(path, floder.path) {
			return floder.path, floder.name
		}
	}
	return "", ""
}

func _path2Moudle(path string) string {
	folderPath, folderName := _findFilePath(path)
	if folderPath == "" {
		return ""
	}

	// fileURL := strings.TrimPrefix(folderPath, PreFixStr)
	// fileURL, _ = url.QueryUnescape(fileURL)
	//module := strings.TrimPrefix(path, fileURL+"/")
	module := strings.TrimPrefix(path, folderPath+"/")
	module = strings.Replace(module, "/", ".", -1)
	module = strings.TrimSuffix(module, ".lua")
	if folderName != "module" {
		module = folderName + "." + module
	}
	return module
}

func _importModule(path string, submodule string) string {
	// 获取前导.的数量
	count := 0
	for i := 0; i < len(submodule) && submodule[i] == '.'; i++ {
		count++
	}
	if count != 0 {
		pathDir := filepath.Dir(path)
		for i := 0; i < count-1; i++ {
			pathDir = filepath.Dir(pathDir)
		}
		modulepath := filepath.Join(pathDir, submodule[count:]+".lua")
		modulepath = strings.Replace(modulepath, "\\", "/", -1)
		submodule = _path2Moudle(modulepath)
	}
	return submodule
}

func PathToVscodeURI(path string) protocol.DocumentURI {
	path = strings.Replace(path, "\\", "/", -1)
	path = strings.Replace(path, ":", "%3A", -1)
	return protocol.DocumentURI(PreFixStr + path)
}

func VscodeURIToPath(strURL string) string {
	fileURL := strings.Replace(strURL, PreFixStr, "", 1)
	fileURL, _ = url.QueryUnescape(fileURL)
	fileURL = strings.Replace(string(fileURL), "\\", "/", -1)
	return fileURL
}

func loadEditorConfigForWorkspace(folder Folder) error {
	// Check if .editorconfig exists in the executable directory
	executablePath, err := os.Executable()
	if err != nil {
		return errors.New("failed to get executable path: " + err.Error())
	}
	exeDir := filepath.Dir(executablePath)
	editorconfigPath := filepath.Join(exeDir, ".editorconfig")
	_, err = os.Stat(editorconfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			// .editorconfig doesn't exist - log warning and continue
			log.Warnf("[editorconfig] No .editorconfig found in %s", exeDir)
			return nil
		}
		// Other error (permission, etc.)
		return errors.New("failed to check .editorconfig: " + err.Error())
	}

	// .editorconfig exists - convert workspace path to URI format
	workspaceUri := string(PathToVscodeURI(folder.path))

	// Call UpdateCodeStyle to load the .editorconfig
	err = codeformat.UpdateCodeStyle(folder.path, editorconfigPath)
	if err != nil {
		log.Errorf("[editorconfig] Failed to load .editorconfig: %v", err)
		return err
	}

	// Successfully loaded .editorconfig
	log.Infof("[editorconfig] Loaded .editorconfig from %s for workspace %s", editorconfigPath, workspaceUri)
	return nil
}

// DidChangeWorkspaceFolders handles dynamic workspace folder changes
// When workspaces are added or removed, this function updates the .editorconfig loading
func (l *LspServer) DidChangeWorkspaceFolders(ctx context.Context, params interface{}) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	log.Debug("[workspace] DidChangeWorkspaceFolders called")

	// Try to parse params - it should be a map with 'event' key
	paramsMap, ok := params.(map[string]interface{})
	if !ok {
		log.Warnf("[workspace] DidChangeWorkspaceFolders params unexpected format: %T", params)
		return nil
	}

	event, ok := paramsMap["event"].(map[string]interface{})
	if !ok {
		log.Warnf("[workspace] DidChangeWorkspaceFolders event unexpected format")
		return nil
	}

	// Handle removed workspaces
	if removed, ok := event["removed"].([]interface{}); ok {
		for _, item := range removed {
			if folderMap, ok := item.(map[string]interface{}); ok {
				if uri, ok := folderMap["uri"].(string); ok {
					workspacePath := VscodeURIToPath(uri)
					workspaceUri := string(PathToVscodeURI(workspacePath))

					// Remove .editorconfig for this workspace
					err := codeformat.RemoveCodeStyle(workspaceUri)
					if err != nil {
						log.Errorf("[editorconfig] Failed to remove .editorconfig for %s: %v", workspaceUri, err)
					} else {
						log.Infof("[editorconfig] Removed .editorconfig for workspace %s", workspaceUri)
					}

					// Remove from __folders
					for i, f := range __folders {
						if f.path == workspacePath {
							__folders = append(__folders[:i], __folders[i+1:]...)
							break
						}
					}
				}
			}
		}
	}

	// Handle added workspaces
	if added, ok := event["added"].([]interface{}); ok {
		for _, item := range added {
			if folderMap, ok := item.(map[string]interface{}); ok {
				if uri, ok := folderMap["uri"].(string); ok {
					if name, ok := folderMap["name"].(string); ok {
						workspacePath := VscodeURIToPath(uri)
						folder := Folder{path: workspacePath, name: name}

						// Load .editorconfig for this workspace
						err := loadEditorConfigForWorkspace(folder)
						if err == nil {
							// Add to __folders
							__folders = append(__folders, folder)
						}
					}
				}
			}
		}
	}

	return nil
}
