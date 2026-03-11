package util

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unsafe"
)

// 是否是数字
func IsDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// 是否为英文字符
func IsLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// 是否为关键字
var keyWords = []string{
	"and", "break", "do", "else", "elseif",
	"end", "false", "for", "function",
	"if", "in", "local", "nil", "not", "or",
	"return", "repeat", "then", "true",
	"until", "while", "goto",
	"require", "import", "dofile",
}

func IsKeyWords(word string) bool {
	for _, keyword := range keyWords {
		if keyword == word {
			return true
		}
	}
	return false
}

// 切分
func GetBeforeIndex(contents []byte, offset int) (beforeIndex int) {
	beforeIndex = offset
	roundBracketsBalance := 0
	squareBracketsBalance := 0
	for index := offset; index >= 0; index-- {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}

		if ch == '_' || ch == '.' ||
			ch == ':' || IsDigit(ch) ||
			IsLetter(ch) || ch == ')' ||
			ch == '(' || ch == '[' ||
			ch == ']' {

			if ch == ')' {
				roundBracketsBalance++
			} else if ch == ']' {
				squareBracketsBalance++
			} else if ch == '(' {
				roundBracketsBalance--
				if roundBracketsBalance < 0 {
					break
				}
			} else if ch == '[' {
				squareBracketsBalance--
				if squareBracketsBalance < 0 {
					break
				}
			}

			beforeIndex = index
			continue
		}

		if roundBracketsBalance > 0 || squareBracketsBalance > 0 {
			continue
		}

		break
	}

	if beforeIndex < 0 {
		beforeIndex = 0
	}

	return beforeIndex
}

// // SplitVec 将vec里的字符串再切分 传入切分符号 返回一个新的vec
// func SplitVec(srcVec []string, sep string) (retVec []string) {
// 	for _, oneStr := range srcVec {
// 		tmpVec := strings.Split(oneStr, sep)
// 		retVec = append(retVec, tmpVec...)
// 	}

// 	return retVec
// }

// // 获取当前输入点这行的起始offset
// func GetLineOffset(offset int, contents []byte) int {
// 	lineIndex := offset - 1
// 	for ; lineIndex >= 0; lineIndex-- {
// 		ch := contents[lineIndex]
// 		if ch == '\r' || ch == '\n' {
// 			break
// 		}
// 	}

// 	if lineIndex+1 >= offset {
// 		return -1
// 	}

// 	return lineIndex + 1
// }

// // 获取截止到当前输入点的这行内容
// func GetPreLineStr(offset int, contents []byte) (strLine string) {
// 	lineIndex := offset - 1
// 	for ; lineIndex >= 0; lineIndex-- {
// 		ch := contents[lineIndex]
// 		if ch == '\r' || ch == '\n' {
// 			break
// 		}
// 	}

// 	if lineIndex+1 >= offset {
// 		return ""
// 	}

// 	strLine = string(contents[lineIndex+1 : offset])
// 	return strLine
// }

// 如果输入的为 b["c"]，当对c查找定义时候，offset移动到]后面，再统一处理
func matchSpecialBracketsStr(contents []byte, offset int) (flag bool, beforeIndex int, endIndex int) {
	rightI := -1
	rightFlag := 0
	for index := offset; index < len(contents); index++ {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}

		if rightFlag == 0 && (ch == '"' || ch == '\'') {
			rightFlag = 1
		}

		if rightFlag == 1 && ch == ']' {
			rightI = index
			break
		}
	}

	if rightI == -1 {
		return
	}

	leftI := -1
	leftFlag := 0
	for index := offset; index >= 0; index-- {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}

		if leftFlag == 0 && (ch == '"' || ch == '\'') {
			leftFlag = 1
		}

		if leftFlag == 1 && ch == '[' {
			leftI = index
			break
		}
	}

	if leftI == -1 {
		return
	}

	flag = true
	beforeIndex = leftI
	endIndex = rightI
	return
}

// 判断是否有括号
func GetContentBracketsFlag(contents []byte, offset int) (beforeIndex int, endIndex int, bracketsFlag bool) {
	// 判断光标是否在特殊的[""]里面
	flag, _, rightI := matchSpecialBracketsStr(contents, offset)
	if flag {
		offset = rightI
	}

	beforeIndex = GetBeforeIndex(contents, offset)
	leftBracketsFlag := strings.Contains(string(contents[beforeIndex:offset]), "[")

	endIndex = offset
	rightBracketsFlag := false

	for index := offset; index < len(contents); index++ {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}

		if ch == '_' || IsDigit(ch) || IsLetter(ch) {
			endIndex = index
			continue
		}

		if ch == ']' {
			rightBracketsFlag = true
		}

		break
	}
	bracketsFlag = false
	if leftBracketsFlag && rightBracketsFlag {
		bracketsFlag = true
	}

	return beforeIndex, endIndex, bracketsFlag
}

// 获取一行完整的内容
func GetCompeleteLineStr(contents []byte, offset int) (lineStr string) {
	conLen := len(contents)
	if offset == conLen {
		offset = offset - 1
	}
	beforeLinePos := offset
	for index := offset - 1; index >= 0; index-- {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}
		beforeLinePos = index
	}
	endLinePos := offset
	for index := offset; index < conLen; index++ {
		ch := contents[index]
		if ch == '\r' || ch == '\n' {
			break
		}
		endLinePos = index
	}
	lineStr = string(contents[beforeLinePos : endLinePos+1])
	return lineStr
}

func GetFileStr(contents []byte, offset int, character int) string {
	lineContent := GetCompeleteLineStr(contents, offset)

	regDofile := regexp.MustCompile(`dofile *?\( *?\"[0-9a-zA-Z_/\-]+.lua\" *?\)`)
	importVec := regDofile.FindAllString(lineContent, -1)
	if len(importVec) == 0 {
		regRequire := regexp.MustCompile(`require *?(\()? *?[\"|\'][0-9a-zA-Z_/\-|.]+[\"|\'] *?(\))?`)
		importVec = regRequire.FindAllString(lineContent, -1)
		if len(importVec) == 0 {
			regRequire := regexp.MustCompile(`import *?(\()? *?[\"|\'][0-9a-zA-Z_/\-|.]+[\"|\'] *?(\))?`)
			importVec = regRequire.FindAllString(lineContent, -1)
		}
	}

	strOpenFile := ""
	for _, importStr := range importVec {
		findIndex := strings.Index(lineContent, importStr)
		if findIndex == -1 {
			continue
		}

		// ""内的内容
		regFen := regexp.MustCompile(`[\"|\'][0-9a-zA-Z_/\.\-]+[\"|\']`)
		regStrFen := regFen.FindAllString(importStr, -1)
		if len(regStrFen) == 0 {
			continue
		}

		strFileTemp := regStrFen[0]
		if len(strFileTemp) < 2 {
			continue
		}

		strFileTemp = strFileTemp[1 : len(strFileTemp)-1]
		findTempIndex := strings.Index(importStr, strFileTemp)
		if findTempIndex == -1 {
			continue
		}

		importBeginIndex := findIndex + findTempIndex
		importEndIndex := findIndex + findTempIndex + len(strFileTemp)

		if character >= importBeginIndex && character <= importEndIndex {
			strFileTemp = strings.TrimSuffix(strFileTemp, ".lua")
			strFileTemp = strings.Replace(strFileTemp, "/", ".", -1)
			strFileTemp = strings.Replace(strFileTemp, "\\", ".", -1)
			strOpenFile = strFileTemp
			break
		}
	}

	return strOpenFile
}

func GetVarStr(contents []byte, offset int) (varstr string) {
	conLen := len(contents)
	if offset == conLen {
		offset = offset - 1
	}

	posCh := contents[offset]
	if offset > 0 && posCh != '_' && !IsDigit(posCh) && !IsLetter(posCh) {
		// 如果offset为非有效的字符，offset向前找一个字符
		offset--
	}

	curCh := contents[offset]
	if curCh != '_' && !IsDigit(curCh) && !IsLetter(curCh) {
		return
	}

	beforeIndex, endIndex, bracketsFlag := GetContentBracketsFlag(contents, offset)
	rangeConents := contents[beforeIndex : endIndex+1]
	str := string(rangeConents)

	if IsKeyWords(str) {
		return
	}

	if bracketsFlag {
		// a["b"]
		varstr = ""
		return
	}

	varstr = str
	return
}

// Previously used bytes converted to rune.
// Now use the high bit to determine how many bits the character occupies.
// posLine (zero-based, from 0)
func OffsetForPosition(contents []byte, posLine, posCh int) (int, error) {
	line := 0
	col := 0
	offset := 0

	getCharBytes := func(b byte) int {
		num := 0
		for b&(1<<uint32(7-num)) != 0 {
			num++
		}
		return num
	}

	for index := 0; index < len(contents); index++ {
		if line == posLine && col == posCh {
			return offset, nil
		}

		if (line == posLine && col > posCh) || line > posLine {
			return 0, fmt.Errorf("character %d (zero-based) is beyond line %d boundary (zero-based)", posCh, posLine)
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
	if line == posLine && col == posCh {
		return offset, nil
	}
	if line == 0 {
		return 0, fmt.Errorf("character %d (zero-based) is beyond first line boundary", posCh)
	}
	return 0, fmt.Errorf("file only has %d lines", line+1)
}

// 实现string 转换成 []byte, 不用额外的内存分配
func StringToBytes(str string) (bytes []byte) {
	ss := *(*reflect.StringHeader)(unsafe.Pointer(&str))
	bs := (*reflect.SliceHeader)(unsafe.Pointer(&bytes))
	bs.Data = ss.Data
	bs.Len = ss.Len
	bs.Cap = ss.Len
	return bytes
}

// 实现 []byte 转换成 string, 不需要额外的内存分配
func BytesToString(bytes []byte) string {
	return *(*string)(unsafe.Pointer(&bytes))
}

func IsLuaFile(file string) bool {
	return strings.HasSuffix(file, ".lua")
}
