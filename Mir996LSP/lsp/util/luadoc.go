package util

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type LuaParamInfo struct {
	Name     string
	TypeName string
}

type LuaFuncInfo struct {
	Name     string
	Params   []LuaParamInfo
	Returns  []string
	DocLines []string
}

type LuaDefInfo struct {
	Name      string
	Kind      string
	DocLines  []string
	Params    []LuaParamInfo
	Returns   []string
	Signature string
}

type exeLuaFuncCache struct {
	funcInfos map[string]LuaFuncInfo
}

type exeLuaDefCache struct {
	defInfos []LuaDefInfo
}

var (
	exeLuaCacheMu  sync.RWMutex
	exeLuaCache    exeLuaFuncCache
	exeLuaDefMu    sync.RWMutex
	exeLuaDefInfos exeLuaDefCache
)

func LoadExeLuaFuncInfos() (map[string]LuaFuncInfo, error) {
	exeLuaCacheMu.RLock()
	cached := exeLuaCache.funcInfos
	exeLuaCacheMu.RUnlock()
	return cached, nil
}

func InitExeLuaFuncInfos() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	exeDir := filepath.Dir(exePath)
	luaFiles, err := collectLuaFilesUnder996Lua(exeDir)
	if err != nil {
		return err
	}

	parsed := make(map[string]LuaFuncInfo)
	for _, luaPath := range luaFiles {
		data, readErr := os.ReadFile(luaPath)
		if readErr != nil {
			return readErr
		}
		fileInfos := parseExeLuaFuncInfos(data)
		for name, info := range fileInfos {
			parsed[name] = info
		}
	}
	exeLuaCacheMu.Lock()
	exeLuaCache.funcInfos = parsed
	exeLuaCacheMu.Unlock()

	return nil
}

func parseExeLuaFuncInfos(content []byte) map[string]LuaFuncInfo {
	funcInfos := make(map[string]LuaFuncInfo)
	lines := strings.Split(string(content), "\n")
	currentParams := []LuaParamInfo{}
	currentReturns := []string{}
	currentDocs := []string{}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "---@param ") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				paramName := fields[1]
				paramType := fields[2]
				currentParams = append(currentParams, LuaParamInfo{Name: paramName, TypeName: paramType})
			}
			continue
		}
		if strings.HasPrefix(line, "---@return ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				currentReturns = append(currentReturns, fields[1])
			}
			continue
		}
		if strings.HasPrefix(line, "---") {
			doc := strings.TrimSpace(strings.TrimPrefix(line, "---"))
			if doc != "" {
				currentDocs = append(currentDocs, doc)
			}
			continue
		}

		if strings.HasPrefix(line, "function ") {
			namePart := strings.TrimSpace(strings.TrimPrefix(line, "function "))
			openParen := strings.Index(namePart, "(")
			if openParen > 0 {
				namePart = strings.TrimSpace(namePart[:openParen])
			}
			if namePart != "" && (len(currentParams) > 0 || len(currentDocs) > 0 || len(currentReturns) > 0) {
				info := LuaFuncInfo{
					Name:     namePart,
					Params:   append([]LuaParamInfo{}, currentParams...),
					Returns:  append([]string{}, currentReturns...),
					DocLines: append([]string{}, currentDocs...),
				}
				funcInfos[namePart] = info
				shortName := namePart
				if idx := strings.LastIndexAny(namePart, ".:"); idx >= 0 && idx+1 < len(namePart) {
					shortName = namePart[idx+1:]
				}
				funcInfos[shortName] = info
			}
			currentParams = nil
			currentReturns = nil
			currentDocs = nil
			continue
		}

		if line == "" {
			currentParams = nil
			currentReturns = nil
			currentDocs = nil
		}
	}

	return funcInfos
}

func parseExeLuaDefInfos(content []byte) []LuaDefInfo {
	defInfos := []LuaDefInfo{}
	lines := strings.Split(string(content), "\n")
	currentDocs := []string{}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)

		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "--") {
			doc := strings.TrimLeft(line, "-")
			doc = strings.TrimSpace(doc)
			if doc != "" {
				currentDocs = append(currentDocs, doc)
			}
			continue
		}

		if strings.HasPrefix(line, "function ") {
			namePart := strings.TrimSpace(strings.TrimPrefix(line, "function "))
			openParen := strings.Index(namePart, "(")
			if openParen > 0 {
				namePart = strings.TrimSpace(namePart[:openParen])
			}
			closeParen := strings.Index(namePart, ")")
			params := []LuaParamInfo{}
			if closeParen > openParen {
				paramStr := strings.TrimSpace(namePart[openParen+1 : closeParen])
				if paramStr != "" {
					paramList := strings.Split(paramStr, ",")
					for _, p := range paramList {
						p = strings.TrimSpace(p)
						if p != "" {
							params = append(params, LuaParamInfo{Name: p})
						}
					}
				}
			}

			signature := "function " + namePart + "("
			for i, p := range params {
				if i > 0 {
					signature += ", "
				}
				signature += p.Name
			}
			signature += ")"

			if namePart != "" {
				defInfos = append(defInfos, LuaDefInfo{
					Name:      namePart,
					Kind:      "function",
					DocLines:  append([]string{}, currentDocs...),
					Params:    params,
					Signature: signature,
				})
			}
			currentDocs = nil
			continue
		}

		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				leftPart := strings.TrimSpace(parts[0])
				rightPart := strings.TrimSpace(parts[1])
				inlineDoc := ""
				if idx := strings.Index(rightPart, "--"); idx >= 0 {
					inlineDoc = strings.TrimSpace(rightPart[idx+2:])
					rightPart = strings.TrimSpace(rightPart[:idx])
				}

				if shouldCollectLuaDefLeftPart(leftPart) {
					if rightPart == "{}" || rightPart == "function()" || rightPart == "nil" || rightPart == "" ||
						strings.HasPrefix(rightPart, "{") || strings.HasPrefix(rightPart, "function") ||
						isSimpleLiteral(rightPart) {

						signature := leftPart + " = " + rightPart
						if len(signature) > 80 {
							signature = leftPart + " = ..."
						}

						docs := append([]string{}, currentDocs...)
						if inlineDoc != "" {
							docs = append(docs, inlineDoc)
						}

						defInfos = append(defInfos, LuaDefInfo{
							Name:      leftPart,
							Kind:      "variable",
							DocLines:  docs,
							Signature: signature,
						})
						currentDocs = nil
					}
				}
			}
		}

		if line == "" {
			currentDocs = nil
		}
	}

	return defInfos
}

func isSimpleLiteral(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if value == "true" || value == "false" {
		return true
	}
	if strings.HasPrefix(value, "\"") || strings.HasPrefix(value, "'") {
		return true
	}
	if value[0] == '-' {
		value = value[1:]
	}
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if (ch < '0' || ch > '9') && ch != '.' {
			return false
		}
	}
	return true
}

func shouldCollectLuaDefLeftPart(leftPart string) bool {
	if strings.Contains(leftPart, ".") || strings.Contains(leftPart, ":") {
		return true
	}

	return isUpperSnakeConstName(leftPart)
}

func isUpperSnakeConstName(name string) bool {
	if name == "" {
		return false
	}

	first := name[0]
	if first != '_' && (first < 'A' || first > 'Z') {
		return false
	}

	hasUnderscore := false
	for i := 0; i < len(name); i++ {
		ch := name[i]
		if ch == '_' {
			hasUnderscore = true
			continue
		}
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			continue
		}
		return false
	}

	return hasUnderscore
}

func InitExeLuaDefInfos() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	exeDir := filepath.Dir(exePath)
	luaFiles, err := collectLuaFilesUnder996Lua(exeDir)
	if err != nil {
		return err
	}

	allDefs := []LuaDefInfo{}
	for _, luaPath := range luaFiles {
		data, readErr := os.ReadFile(luaPath)
		if readErr != nil {
			continue
		}
		fileDefs := parseExeLuaDefInfos(data)
		allDefs = append(allDefs, fileDefs...)
	}
	exeLuaDefMu.Lock()
	exeLuaDefInfos.defInfos = allDefs
	exeLuaDefMu.Unlock()

	return nil
}

func FindDefInfosByPrefix(prefix string) []LuaDefInfo {
	exeLuaDefMu.RLock()
	cached := exeLuaDefInfos.defInfos
	exeLuaDefMu.RUnlock()

	if len(cached) == 0 {
		InitExeLuaDefInfos()
		exeLuaDefMu.RLock()
		cached = exeLuaDefInfos.defInfos
		exeLuaDefMu.RUnlock()
	}

	result := []LuaDefInfo{}
	for _, def := range cached {
		if strings.HasPrefix(def.Name, prefix+".") || strings.HasPrefix(def.Name, prefix+":") {
			result = append(result, def)
		}
	}
	return result
}

func FindDefInfoByName(name string) (LuaDefInfo, bool) {
	if name == "" {
		return LuaDefInfo{}, false
	}

	exeLuaDefMu.RLock()
	cached := exeLuaDefInfos.defInfos
	exeLuaDefMu.RUnlock()

	if len(cached) == 0 {
		InitExeLuaDefInfos()
		exeLuaDefMu.RLock()
		cached = exeLuaDefInfos.defInfos
		exeLuaDefMu.RUnlock()
	}

	for _, def := range cached {
		if def.Name == name {
			return def, true
		}
	}

	return LuaDefInfo{}, false
}

func FindDefInfosBySuffix(suffix string) []LuaDefInfo {
	if suffix == "" {
		return nil
	}

	exeLuaDefMu.RLock()
	cached := exeLuaDefInfos.defInfos
	exeLuaDefMu.RUnlock()

	if len(cached) == 0 {
		InitExeLuaDefInfos()
		exeLuaDefMu.RLock()
		cached = exeLuaDefInfos.defInfos
		exeLuaDefMu.RUnlock()
	}

	dotSuffix := "." + suffix
	colonSuffix := ":" + suffix
	result := []LuaDefInfo{}
	for _, def := range cached {
		if strings.HasSuffix(def.Name, dotSuffix) || strings.HasSuffix(def.Name, colonSuffix) {
			result = append(result, def)
		}
	}

	return result
}

func collectLuaFilesUnder996Lua(startDir string) ([]string, error) {
	lua996Dir, err := find996LuaDir(startDir)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(lua996Dir)
	if err != nil {
		return nil, err
	}

	luaFiles := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".lua") {
			luaFiles = append(luaFiles, filepath.Join(lua996Dir, name))
		}
	}

	return luaFiles, nil
}

func find996LuaDir(startDir string) (string, error) {
	candidate := filepath.Join(startDir, "..", "996lua")
	info, err := os.Stat(candidate)
	if err == nil && info.IsDir() {
		return candidate, nil
	}

	return "", os.ErrNotExist
}
