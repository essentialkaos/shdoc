package terminal

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"testing"

	. "github.com/essentialkaos/check"

	"github.com/essentialkaos/shdoc/script"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

// ////////////////////////////////////////////////////////////////////////////////// //

type TerminalSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&TerminalSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *TerminalSuite) TestNilDocument(c *C) {
	c.Assert(Render(nil, ""), IsNil)
	c.Assert(Render(nil, "foo"), IsNil)

	doc := &script.Document{
		Constants: []*script.Variable{nil},
		Variables: []*script.Variable{nil},
		Methods: []*script.Method{
			nil,
			{
				Name:      "method",
				Arguments: []*script.Argument{nil},
			},
		},
	}

	c.Assert(Render(doc, ""), IsNil)
	c.Assert(Render(doc, "foo"), IsNil)

	renderConstant(nil)
	renderVariable(nil)
	renderMethod(nil, false)
}
