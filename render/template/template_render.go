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
	"io/fs"
	"os"
	"text/template"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/fmtutil"
	"github.com/essentialkaos/ek/v14/fsutil"

	"github.com/essentialkaos/shdoc/script"
	"github.com/essentialkaos/shdoc/templates"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Render renders script documentation to output file using given template
func Render(doc *script.Document, tmpl, output string) error {
	t, err := readTemplate(tmpl)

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
func readTemplate(tmpl string) (*template.Template, error) {
	if fsutil.IsExist(tmpl) {
		err := fsutil.ValidatePerms("FRS", tmpl)

		if err != nil {
			return nil, err
		}

		templateData, err := os.ReadFile(tmpl)

		if err != nil {
			return nil, err
		}

		return parseTemplate(templateData)
	}

	templateData, err := templates.FS.ReadFile(tmpl + ".tpl")

	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid) {
			return nil, fmt.Errorf("Can't find template %q", tmpl)
		}

		return nil, err
	}

	return parseTemplate(templateData)
}

// parseTemplate parses template data
func parseTemplate(data []byte) (*template.Template, error) {
	tmpl := template.New("Template")

	return tmpl.Parse(string(data))
}

// printDocumentStats prints information about document
func printDocumentStats(doc *script.Document, output string) {
	fmtutil.Separator(false, doc.Title)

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
