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
		About: []string{"First <script>alert(1)</script> &", "Second line."},
		Constants: []*script.Variable{
			{
				Name:  "X",
				Desc:  []string{"Desc <tag> &"},
				Type:  script.VAR_TYPE_UNKNOWN,
				Value: "`quoted`",
				Line:  1,
			},
		},
		Variables: []*script.Variable{
			{
				Name:  "var1",
				Desc:  []string{"Var desc"},
				Type:  script.VAR_TYPE_NUMBER,
				Value: "1",
				Line:  2,
			},
		},
		Methods: []*script.Method{
			{
				Name: "foo",
				Desc: []string{"Method desc"},
				Arguments: []*script.Argument{
					{Index: "1", Desc: "First", Type: script.VAR_TYPE_STRING},
					{Index: "2", Desc: "Second", Type: script.VAR_TYPE_UNKNOWN, IsOptional: true},
				},
				ResultCode: true,
				ResultEcho: &script.Variable{Desc: []string{"Echo value"}, Type: script.VAR_TYPE_NUMBER},
				Example:    []string{"foo 1", "foo 2"},
				Line:       3,
			},
		},
	}

	err := Render(doc, "markdown", output)
	c.Assert(err, IsNil)

	data, err := os.ReadFile(output)
	c.Assert(err, IsNil)

	markdown := string(data)

	c.Assert(strings.Contains(markdown, "First <script>alert(1)</script> &\nSecond line."), Equals, true)
	c.Assert(strings.Contains(markdown, "First <script>alert(1)</script> &Second line."), Equals, false)
	c.Assert(strings.Contains(markdown, "&lt;script&gt;"), Equals, false)

	c.Assert(strings.Contains(markdown, "* `` X = `quoted` `` Desc <tag> &"), Equals, true)
	c.Assert(strings.Contains(markdown, "(__)"), Equals, false)
	c.Assert(strings.Contains(markdown, "* `var1 = 1` Var desc (_Number_)"), Equals, true)

	c.Assert(strings.Contains(markdown, "`foo` - Method desc"), Equals, true)
	c.Assert(strings.Contains(markdown, "* 1: First (_String_)"), Equals, true)
	c.Assert(strings.Contains(markdown, "* 2: Second [Optional]"), Equals, true)
	c.Assert(strings.Contains(markdown, "* **Code:** 0 - ok, 1 - not ok"), Equals, true)
	c.Assert(strings.Contains(markdown, "* **Echo:** Echo value (_Number_)"), Equals, true)
	c.Assert(strings.Contains(markdown, "* **Example:**\n  ```\n  foo 1\n  foo 2\n  ```"), Equals, true)
}

func (s *TemplateSuite) TestNilDocument(c *C) {
	dir := c.MkDir()
	output := dir + "/out.html"

	err := Render(nil, "html", output)
	c.Assert(err, NotNil)
	c.Assert(strings.Contains(err.Error(), "document is nil"), Equals, true)

	_, statErr := os.Stat(output)
	c.Assert(os.IsNotExist(statErr), Equals, true)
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
