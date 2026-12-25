package template

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"errors"
	"fmt"
	htmltemplate "html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	texttemplate "text/template"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/fmtutil"
	"github.com/essentialkaos/ek/v14/fsutil"

	"github.com/essentialkaos/shdoc/script"
	"github.com/essentialkaos/shdoc/templates"
)

// ////////////////////////////////////////////////////////////////////////////////// //

type templateExecutor interface {
	Execute(w io.Writer, data any) error
}

// ////////////////////////////////////////////////////////////////////////////////// //

// Render renders script documentation to output file using given template
func Render(doc *script.Document, tmpl, output string) error {
	if doc == nil {
		return fmt.Errorf("document is nil")
	}

	t, err := readTemplate(tmpl, output)

	if err != nil {
		return err
	}

	fd, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)

	if err != nil {
		return err
	}

	defer fd.Close()

	err = t.Execute(fd, doc)

	if err != nil {
		return err
	}

	printDocumentStats(doc, output)

	return nil
}

// ////////////////////////////////////////////////////////////////////////////////// //

// readTemplate reads template from file or embedded templates
func readTemplate(tmpl, output string) (templateExecutor, error) {
	if fsutil.IsExist(tmpl) {
		err := fsutil.ValidatePerms("FRS", tmpl)

		if err != nil {
			return nil, err
		}

		templateData, err := os.ReadFile(tmpl)

		if err != nil {
			return nil, err
		}

		return parseTemplate(templateData, isHTMLFile(tmpl) || isHTMLFile(output))
	}

	templateData, err := templates.FS.ReadFile(tmpl + ".tpl")

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
			return nil, fmt.Errorf("can't find template %q", tmpl)
		}

		return nil, err
	}

	return parseTemplate(templateData, tmpl == "html")
}

// parseTemplate parses template data
func parseTemplate(data []byte, html bool) (templateExecutor, error) {
	if html {
		return htmltemplate.New("Template").Parse(string(data))
	}

	tmpl := texttemplate.New("Template").Funcs(texttemplate.FuncMap{
		"mdCode": markdownCode,
	})

	return tmpl.Parse(string(data))
}

// markdownCode wraps value into Markdown inline code span
func markdownCode(value string) string {
	maxRun := 0
	run := 0

	for _, r := range value {
		if r == '`' {
			run++

			if run > maxRun {
				maxRun = run
			}

			continue
		}

		run = 0
	}

	fence := strings.Repeat("`", maxRun+1)

	if strings.HasPrefix(value, "`") || strings.HasSuffix(value, "`") {
		return fence + " " + value + " " + fence
	}

	return fence + value + fence
}

// isHTMLFile returns true if path has HTML file extension
func isHTMLFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))

	return ext == ".html" || ext == ".htm"
}

// printDocumentStats prints information about document
func printDocumentStats(doc *script.Document, output string) {
	fmtutil.Separator(false, fmtc.Clean(doc.Title))

	fmtc.Printfn("  {*}Constants:{!} %d", len(doc.Constants))
	fmtc.Printfn("  {*}Variables:{!} %d", len(doc.Variables))
	fmtc.Printfn("  {*}Methods:{!}   %d", len(doc.Methods))

	fmtc.NewLine()

	fmtc.Printfn(
		"  {*}Output:{!} %s {s-}(%s){!}", output,
		fmtutil.PrettySize(fsutil.GetSize(output)),
	)

	fmtutil.Separator(false)
}
