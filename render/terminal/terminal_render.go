package terminal

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"regexp"
	"strings"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/fmtutil"

	"github.com/essentialkaos/shdoc/script"
)

// ////////////////////////////////////////////////////////////////////////////////// //

var varExtractRegex = regexp.MustCompile(`\$\{*[^\}\n\r]+\}*`)

// ////////////////////////////////////////////////////////////////////////////////// //

// Render prints script info into terminal
func Render(doc *script.Document, pattern string) error {
	if doc == nil {
		return nil
	}

	if pattern != "" {
		renderPart(doc, pattern)
	} else {
		renderAll(doc)
	}

	return nil
}

// ////////////////////////////////////////////////////////////////////////////////// //

// renderAll renders all document info
func renderAll(doc *script.Document) {
	if doc.HasAbout() {
		fmtutil.Separator(false, "ABOUT")

		for _, l := range doc.About {
			fmtc.Printfn("  %s", l)
		}
	}

	if doc.HasConstants() {
		fmtutil.Separator(false, "CONSTANTS")

		totalConstants := len(doc.Constants)

		for i, c := range doc.Constants {
			if c == nil {
				continue
			}

			renderConstant(c)

			if i < totalConstants-1 {
				fmtc.NewLine()
			}
		}
	}

	if doc.HasVariables() {
		fmtutil.Separator(false, "GLOBAL VARIABLES")

		totalVariables := len(doc.Variables)

		for i, v := range doc.Variables {
			if v == nil {
				continue
			}

			renderVariable(v)

			if i < totalVariables-1 {
				fmtc.NewLine()
			}
		}
	}

	if doc.HasMethods() {
		fmtutil.Separator(false, "METHODS")

		totalMethods := len(doc.Methods)

		for i, m := range doc.Methods {
			if m == nil {
				continue
			}

			renderMethod(m, false)

			if i < totalMethods-1 {
				fmtc.Println("\n{s-}" + strings.Repeat("-", 88) + "{!}")
				fmtc.NewLine()
			}
		}
	}

	fmtutil.Separator(false)
}

// renderPart renders only part of document (method/variable/constant)
func renderPart(doc *script.Document, pattern string) {
	fmtc.NewLine()

	if doc.Constants != nil {
		for _, c := range doc.Constants {
			if c == nil {
				continue
			}

			if strings.Contains(c.Name, pattern) {
				renderConstant(c)
				fmtc.NewLine()
			}
		}
	}

	if doc.Variables != nil {
		for _, v := range doc.Variables {
			if v == nil {
				continue
			}

			if strings.Contains(v.Name, pattern) {
				renderVariable(v)
				fmtc.NewLine()
			}
		}
	}

	if doc.Methods != nil {
		for _, m := range doc.Methods {
			if m == nil {
				continue
			}

			if strings.Contains(m.Name, pattern) {
				renderMethod(m, true)
				fmtc.NewLine()
			}
		}
	}
}

// renderConstant prints constant info to console
func renderConstant(c *script.Variable) {
	if c == nil {
		return
	}

	valueFormat, valueArgs := colorizeValue(c.Value)
	args := append([]any{c.Line, c.Name}, valueArgs...)

	fmtc.Printfn("{s}%4d:{!} {m*}%s{!} {s}={!} "+valueFormat+" "+getVarTypeDesc(c.Type), args...)
	fmtc.Printfn("      %s", c.UnitedDesc())
}

// renderMethod prints variable info to console
func renderVariable(v *script.Variable) {
	if v == nil {
		return
	}

	valueFormat, valueArgs := colorizeValue(v.Value)
	args := append([]any{v.Line, v.Name}, valueArgs...)

	fmtc.Printfn("{s}%4d:{!} {c*}%s{!} {s}={!} "+valueFormat+" "+getVarTypeDesc(v.Type), args...)
	fmtc.Printfn("      %s", v.UnitedDesc())
}

// renderMethod prints method info to console
func renderMethod(m *script.Method, showExamples bool) {
	if m == nil {
		return
	}

	fmtc.Printfn("{s}%4d:{!} {b*}%s{!} {s}-{!} %s", m.Line, m.Name, m.UnitedDesc())

	if len(m.Arguments) != 0 {
		fmtc.NewLine()

		for _, a := range m.Arguments {
			if a == nil {
				continue
			}

			switch {
			case a.IsOptional:
				fmtc.Printfn("  {s-}%2s.{!} %s "+getVarTypeDesc(a.Type)+" {s-}[Optional]{!}", a.Index, a.Desc)
			case a.IsWildcard:
				fmtc.Printfn("  {s-}%2s.{!} %s", a.Index, a.Desc)
			default:
				fmtc.Printfn("  {s-}%2s.{!} %s "+getVarTypeDesc(a.Type), a.Index, a.Desc)
			}
		}
	}

	if m.ResultCode {
		fmtc.NewLine()
		fmtc.Printfn("    {*}Code:{!} 0 - ok, 1 - not ok")
	}

	if m.ResultEcho != nil {
		fmtc.NewLine()
		fmtc.Printfn("  {*}Echo:{!} %s "+getVarTypeDesc(m.ResultEcho.Type), strings.Join(m.ResultEcho.Desc, " "))
	}

	if m.Example != nil && showExamples {
		fmtc.NewLine()
		fmtc.Println("  {*}Example:{!}")
		fmtc.NewLine()

		for _, l := range m.Example {
			fmtc.Printfn("    {s}%s{!}", l)
		}
	}
}

// colorizeValue returns format fragment and arguments with colorized variable references
func colorizeValue(value string) (string, []any) {
	if !varExtractRegex.MatchString(value) {
		return "%s", []any{value}
	}

	var format strings.Builder
	var args []any
	var lastIndex int

	for _, loc := range varExtractRegex.FindAllStringIndex(value, -1) {
		if loc[0] > lastIndex {
			format.WriteString("%s")
			args = append(args, value[lastIndex:loc[0]])
		}

		format.WriteString("{g}%s{!}")
		args = append(args, value[loc[0]:loc[1]])

		lastIndex = loc[1]
	}

	if lastIndex < len(value) {
		format.WriteString("%s")
		args = append(args, value[lastIndex:])
	}

	return format.String(), args
}

// getVarTypeDesc returns type description
func getVarTypeDesc(t script.VariableType) string {
	switch t {
	case script.VAR_TYPE_STRING:
		return "{b}({&}String{!&}){!}"
	case script.VAR_TYPE_NUMBER:
		return "{y}({&}Number{!&}){!}"
	case script.VAR_TYPE_BOOLEAN:
		return "{g}({&}Boolean{!&}){!}"
	default:
		return ""
	}
}
