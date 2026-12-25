package template

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"strings"
	"testing"

	. "github.com/essentialkaos/check"

	"github.com/essentialkaos/shdoc/script"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

// ////////////////////////////////////////////////////////////////////////////////// //

type TemplateSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&TemplateSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *TemplateSuite) TestHTMLRendering(c *C) {
	dir := c.MkDir()
	output := dir + "/out.html"

	doc := &script.Document{
		Title: "Title <b>&</b>",
		About: []string{"About <script>alert(1)</script> &"},
		Constants: []*script.Variable{
			{
				Name:  "X",
				Desc:  []string{"Desc <tag> &"},
				Type:  script.VAR_TYPE_STRING,
				Value: `"<script>alert(1)</script>"`,
				Line:  1,
			},
		},
	}

	err := Render(doc, "html", output)
	c.Assert(err, IsNil)

	data, err := os.ReadFile(output)
	c.Assert(err, IsNil)

	html := string(data)

	c.Assert(strings.Contains(html, "Title &lt;b&gt;&amp;&lt;/b&gt;"), Equals, true)
	c.Assert(strings.Contains(html, "About &lt;script&gt;alert(1)&lt;/script&gt; &amp;"), Equals, true)
	c.Assert(strings.Contains(html, "&lt;script&gt;alert(1)&lt;/script&gt;"), Equals, true)
	c.Assert(strings.Contains(html, "<script>alert(1)</script>"), Equals, false)
}

func (s *TemplateSuite) TestMarkdownRendering(c *C) {
	dir := c.MkDir()
	output := dir + "/out.md"

	doc := &script.Document{
		Title: "Title <b>&</b>",
		About: []string{"About <script>alert(1)</script> &"},
	}

	err := Render(doc, "markdown", output)
	c.Assert(err, IsNil)

	data, err := os.ReadFile(output)
	c.Assert(err, IsNil)

	markdown := string(data)

	c.Assert(strings.Contains(markdown, "About <script>alert(1)</script> &"), Equals, true)
	c.Assert(strings.Contains(markdown, "&lt;script&gt;"), Equals, false)
}

func (s *TemplateSuite) TestCustomTemplates(c *C) {
	dir := c.MkDir()
	doc := &script.Document{Title: "Title <b>&</b>"}

	htmlTemplate := dir + "/custom.html"
	textTemplate := dir + "/custom.tpl"

	err := os.WriteFile(htmlTemplate, []byte("{{ .Title }}"), 0644)
	c.Assert(err, IsNil)

	err = os.WriteFile(textTemplate, []byte("{{ .Title }}"), 0644)
	c.Assert(err, IsNil)

	htmlOutput := dir + "/out.html"

	err = Render(doc, htmlTemplate, htmlOutput)
	c.Assert(err, IsNil)

	data, err := os.ReadFile(htmlOutput)
	c.Assert(err, IsNil)
	c.Assert(string(data), Equals, "Title &lt;b&gt;&amp;&lt;/b&gt;")

	textOutput := dir + "/out.txt"

	err = Render(doc, textTemplate, textOutput)
	c.Assert(err, IsNil)

	data, err = os.ReadFile(textOutput)
	c.Assert(err, IsNil)
	c.Assert(string(data), Equals, "Title <b>&</b>")

	htmlOutputByExt := dir + "/out2.html"

	err = Render(doc, textTemplate, htmlOutputByExt)
	c.Assert(err, IsNil)

	data, err = os.ReadFile(htmlOutputByExt)
	c.Assert(err, IsNil)
	c.Assert(string(data), Equals, "Title &lt;b&gt;&amp;&lt;/b&gt;")
}
