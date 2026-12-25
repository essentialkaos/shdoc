package parser

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/essentialkaos/ek/v14/errors"
	"github.com/essentialkaos/ek/v14/strutil"

	"github.com/essentialkaos/shdoc/script"
)

// ////////////////////////////////////////////////////////////////////////////////// //

type EntityType uint8

const (
	ENT_TYPE_UNKNOWN  EntityType = 0
	ENT_TYPE_METHOD   EntityType = 1
	ENT_TYPE_VARIABLE EntityType = 2
	ENT_TYPE_CONSTANT EntityType = 3
)

// MAX_LINE_SIZE is maximum script line size supported by parser
const MAX_LINE_SIZE = 1024 * 1024

// ////////////////////////////////////////////////////////////////////////////////// //

var (
	methodRegExp      = regexp.MustCompile(`^(?:function[ \t]+)?([a-zA-Z0-9._]{1,})[ \t]*\(\)`)
	variableRegExp    = regexp.MustCompile(`^(?:export[ \t]+|readonly[ \t]+|local[ \t]+)?([a-zA-Z0-9_.\[\]]{1,})=(.*)$`)
	constantRegExp    = regexp.MustCompile(`^[A-Z0-9_]{1,}$`)
	numberRegExp      = regexp.MustCompile(`^[0-9]{1,}$`)
	typeCommentRegExp = regexp.MustCompile(`^(.*) \((Boolean|String|Number)\)[ ]*$`)
	methodArgRegExp   = regexp.MustCompile(`^([0-9]{1,}|\*):[ ]{0,}(.*)`)
	negativeValRegexp = regexp.MustCompile(`(?i)^(none|no(?:t)?|false)[ ]*$`)

	shellcheckRegexp = regexp.MustCompile(`\# +shellcheck +disable\=`)
)

var ignoreTags = []string{"private", "PRIVATE", "-"}

// ////////////////////////////////////////////////////////////////////////////////// //

// Parse method parse given file and return document struct and slice with errors
func Parse(file string) (*script.Document, errors.Errors) {
	fd, err := os.OpenFile(file, os.O_RDONLY, 0)

	if err != nil {
		return nil, errors.Errors{fmt.Errorf("Can't open script file: %w", err)}
	}

	defer fd.Close()

	return readData(file, bufio.NewReader(fd))
}

// ////////////////////////////////////////////////////////////////////////////////// //

// readData reads file data
func readData(file string, reader io.Reader) (*script.Document, errors.Errors) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), MAX_LINE_SIZE)

	var buffer []string
	var methodsSection bool
	var lineNum int

	doc := &script.Document{Title: filepath.Base(file)}
	canParseAbout := true

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimLeft(line, " \t")

		lineNum++

		if (lineNum == 1 && strings.HasPrefix(line, "#!")) || shellcheckRegexp.MatchString(line) {
			continue
		}

		if line == "" {
			if buffer != nil && canParseAbout && doc.About == nil {
				doc.About = getCleanData(buffer)
			}

			buffer = nil
			continue
		}

		if strings.Trim(line, "#") == "" {
			if buffer != nil {
				buffer = append(buffer, "")
			}

			continue
		}

		if line[0] == '#' {
			text := strings.TrimPrefix(line, "#")
			text = strings.TrimPrefix(text, " ")
			text = strings.TrimPrefix(text, "\t")
			buffer = append(buffer, text)
			continue
		}

		canParseAbout = false

		t, name, value := parseEntity(line)

		if t == ENT_TYPE_UNKNOWN || len(buffer) == 0 {
			buffer = nil
			continue
		}

		// Ignore all var definitions after first method
		if t != ENT_TYPE_METHOD && methodsSection {
			buffer = nil
			continue
		}

		switch t {
		case ENT_TYPE_METHOD:
			m := parseMethodComment(name, buffer)

			if m == nil {
				buffer = nil
				continue
			}

			m.Line = lineNum

			// Methods MUST have description
			if len(m.Desc) != 0 {
				doc.Methods = append(doc.Methods, m)
			}

			if !methodsSection {
				methodsSection = true
			}

			buffer = nil

		case ENT_TYPE_VARIABLE, ENT_TYPE_CONSTANT:
			v := parseVariableComment(name, value, buffer)

			if v == nil {
				buffer = nil
				continue
			}

			v.Line = lineNum

			// Append multiline parts to value
			if isMultilineValue(value) {
				for scanner.Scan() {
					valuePart := scanner.Text()

					v.Value += valuePart
					lineNum++

					if hasClosingQuote(valuePart) {
						break
					}
				}
			}

			// Variables MUST have description
			if len(v.Desc) != 0 {
				if t == ENT_TYPE_VARIABLE {
					doc.Variables = append(doc.Variables, v)
				} else {
					doc.Constants = append(doc.Constants, v)
				}
			}

			buffer = nil
		}
	}

	err := scanner.Err()
	if err != nil {
		return nil, errors.Errors{fmt.Errorf("Can't read script file: %w", err)}
	}

	if buffer != nil && canParseAbout && doc.About == nil {
		doc.About = getCleanData(buffer)
	}

	return doc, nil
}

// parseEntity method parse entity and return type, name and value of
// entity
func parseEntity(data string) (EntityType, string, string) {
	if methodRegExp.MatchString(data) {
		md := methodRegExp.FindStringSubmatch(data)
		return ENT_TYPE_METHOD, md[1], ""
	}

	if variableRegExp.MatchString(data) {
		vd := variableRegExp.FindStringSubmatch(data)

		if constantRegExp.MatchString(vd[1]) {
			return ENT_TYPE_CONSTANT, vd[1], vd[2]
		}

		return ENT_TYPE_VARIABLE, vd[1], vd[2]
	}

	return ENT_TYPE_UNKNOWN, "", ""
}

// parseVariableComment method parse variable comment data and return
// variable struct
func parseVariableComment(name, value string, data []string) *script.Variable {
	if len(data) == 0 || slices.Contains(ignoreTags, strings.TrimRight(data[0], " ")) {
		return nil
	}

	variable := &script.Variable{
		Name:  name,
		Value: value,
	}

	data, t := getVariableType(data)

	if t == script.VAR_TYPE_UNKNOWN {
		t = guessVariableType(value)
	}

	variable.Type = t
	variable.Desc = data

	return variable
}

// parseMethodComment method parse method comment data and return
// method struct
func parseMethodComment(name string, data []string) *script.Method {
	if len(data) == 0 || slices.Contains(ignoreTags, strings.TrimRight(data[0], " ")) {
		return nil
	}

	method := &script.Method{Name: name}

	for index, line := range data {
		if methodArgRegExp.MatchString(line) {
			if method.Desc == nil {
				method.Desc = extractMethodDesc(data, index)
			}

			method.Arguments = append(method.Arguments, parseArgumentComment(line))

			continue
		}

		if strings.HasPrefix(line, "Code:") {
			if method.Desc == nil {
				method.Desc = extractMethodDesc(data, index)
			}

			retValue := strutil.Substr(line, 6, 99999)

			if strings.TrimSpace(retValue) == "" || negativeValRegexp.MatchString(retValue) {
				continue
			}

			method.ResultCode = true
		}

		if strings.HasPrefix(line, "Echo:") {
			if method.Desc == nil {
				method.Desc = extractMethodDesc(data, index)
			}

			echoValue := strutil.Substr(line, 6, 99999)

			if strings.TrimSpace(echoValue) == "" || negativeValRegexp.MatchString(echoValue) {
				continue
			}

			method.ResultEcho = parseVariableComment("", "", []string{echoValue})
		}

		if strings.HasPrefix(line, "Example:") {
			if method.Desc == nil {
				method.Desc = extractMethodDesc(data, index)
			}

			example := getCleanData(data[index+1:])

			if len(example) != 0 {
				method.Example = example
			}

			break // Example is last part of comment
		}
	}

	if method.Desc == nil {
		method.Desc = extractMethodDesc(data, len(data))
	}

	return method
}

// extractMethodDesc return description from all comment data
func extractMethodDesc(data []string, index int) []string {
	if len(data) <= index {
		return getCleanData(data)
	}

	return getCleanData(data[:index])
}

// parseArgumentComment method parse given comment data and return
// argument struct
func parseArgumentComment(data string) *script.Argument {
	argument := &script.Argument{}

	ar := methodArgRegExp.FindStringSubmatch(data)

	argument.Index = ar[1]

	if argument.Index == "*" {
		argument.IsWildcard = true
	}

	ds := strings.Split(ar[2], " ")

	var desc []string

	for _, word := range ds {
		switch word {
		case "(Boolean)":
			argument.Type = script.VAR_TYPE_BOOLEAN
		case "(Number)":
			argument.Type = script.VAR_TYPE_NUMBER
		case "(String)":
			argument.Type = script.VAR_TYPE_STRING
		case "[Optional]":
			argument.IsOptional = true
		default:
			desc = append(desc, word)
		}
	}

	argument.Desc = strings.Join(desc, " ")

	return argument
}

// guessVariableType try to guess variable type by value
func guessVariableType(data string) script.VariableType {
	if data == "" {
		return script.VAR_TYPE_UNKNOWN
	}

	if data == "true" {
		return script.VAR_TYPE_BOOLEAN
	}

	if numberRegExp.MatchString(data) {
		return script.VAR_TYPE_NUMBER
	}

	return script.VAR_TYPE_STRING
}

// getVariableType search in comment info about variable type and
// return data without comment and varuable type
func getVariableType(data []string) ([]string, script.VariableType) {
	var result []string
	var resultType script.VariableType

	for _, line := range data {
		if resultType == script.VAR_TYPE_UNKNOWN {
			if typeCommentRegExp.MatchString(line) {
				cd := typeCommentRegExp.FindStringSubmatch(line)

				// Append to result first regexp group contains
				// description without type marker
				result = append(result, cd[1])

				switch cd[2] {
				case "Boolean":
					resultType = script.VAR_TYPE_BOOLEAN

				case "Number":
					resultType = script.VAR_TYPE_NUMBER

				default:
					resultType = script.VAR_TYPE_STRING
				}

				continue
			}
		}

		result = append(result, line)
	}

	return getCleanData(result), resultType
}

// getCleanData return removes empty lines and whitespaces at the
// end of the line
func getCleanData(data []string) []string {
	if len(data) == 0 {
		return data
	}

	var result []string

	lastNonEmptyIndex := 0

	// Search index of last non empty line
	for index, line := range data {
		if line != "" {
			lastNonEmptyIndex = index
		}
	}

	// Make result slice with non empty lines without whitespaces
	// at end of the line
	for i := 0; i <= lastNonEmptyIndex; i++ {
		result = append(result, strings.TrimRight(data[i], " "))
	}

	return result
}

// isMultilineValue return true if value is multiline string
func isMultilineValue(value string) bool {
	if strutil.Head(value, 1) != "\"" {
		return false
	}

	return !hasClosingQuote(value[1:])
}

// hasClosingQuote returns true if data contains unescaped double quote
func hasClosingQuote(data string) bool {
	escaped := false

	for _, r := range data {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			return true
		}
	}

	return false
}
