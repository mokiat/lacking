package lsl_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/lacking/game/graphics/lsl"
)

var _ = Describe("Token", func() {
	token := func(kind lsl.TokenType, value string) lsl.Token {
		return lsl.Token{
			Type:  kind,
			Value: value,
			Pos:   lsl.At(1, 1),
		}
	}

	DescribeTable("TokenType.String", func(kind lsl.TokenType, expected string) {
		Expect(kind.String()).To(Equal(expected))
	},
		Entry("EOF", lsl.TokenTypeEOF, "EOF"),
		Entry("Error", lsl.TokenTypeError, "Error"),
		Entry("NewLine", lsl.TokenTypeNewLine, "NewLine"),
		Entry("Comment", lsl.TokenTypeComment, "Comment"),
		Entry("Identifier", lsl.TokenTypeIdentifier, "Identifier"),
		Entry("Operator", lsl.TokenTypeOperator, "Operator"),
		Entry("Number", lsl.TokenTypeNumber, "Number"),
		Entry("unknown type", lsl.TokenType(255), "Unknown"),
	)

	It("String includes the type and value", func() {
		Expect(token(lsl.TokenTypeError, "boom").String()).To(Equal("Error(boom)"))
		Expect(token(lsl.TokenTypeIdentifier, "color").String()).To(Equal("Identifier(color)"))
	})

	DescribeTable("type predicates", func(kind lsl.TokenType, isEOF, isError, isNewLine, isComment, isIdentifier, isOperator, isNumber, isTerminal bool) {
		tok := token(kind, "x")
		Expect(tok.IsEOF()).To(Equal(isEOF))
		Expect(tok.IsError()).To(Equal(isError))
		Expect(tok.IsNewLine()).To(Equal(isNewLine))
		Expect(tok.IsComment()).To(Equal(isComment))
		Expect(tok.IsIdentifier()).To(Equal(isIdentifier))
		Expect(tok.IsOperator()).To(Equal(isOperator))
		Expect(tok.IsNumber()).To(Equal(isNumber))
		Expect(tok.IsTerminal()).To(Equal(isTerminal))
	},
		Entry("EOF", lsl.TokenTypeEOF, true, false, false, false, false, false, false, true),
		Entry("Error", lsl.TokenTypeError, false, true, false, false, false, false, false, true),
		Entry("NewLine", lsl.TokenTypeNewLine, false, false, true, false, false, false, false, false),
		Entry("Comment", lsl.TokenTypeComment, false, false, false, true, false, false, false, false),
		Entry("Identifier", lsl.TokenTypeIdentifier, false, false, false, false, true, false, false, false),
		Entry("Operator", lsl.TokenTypeOperator, false, false, false, false, false, true, false, false),
		Entry("Number", lsl.TokenTypeNumber, false, false, false, false, false, false, true, false),
	)

	DescribeTable("IsSpecificIdentifier", func(tok lsl.Token, expected bool) {
		Expect(tok.IsSpecificIdentifier("var")).To(Equal(expected))
	},
		Entry("matching identifier", token(lsl.TokenTypeIdentifier, "var"), true),
		Entry("different identifier", token(lsl.TokenTypeIdentifier, "func"), false),
		Entry("same value but not an identifier", token(lsl.TokenTypeComment, "var"), false),
	)

	DescribeTable("IsSpecificOperator", func(tok lsl.Token, expected bool) {
		Expect(tok.IsSpecificOperator("{")).To(Equal(expected))
	},
		Entry("matching operator", token(lsl.TokenTypeOperator, "{"), true),
		Entry("different operator", token(lsl.TokenTypeOperator, "}"), false),
		Entry("same value but not an operator", token(lsl.TokenTypeIdentifier, "{"), false),
	)

	DescribeTable("operator classification", func(tok lsl.Token, isAssignment, isUnary, isBinary bool) {
		Expect(tok.IsAssignmentOperator()).To(Equal(isAssignment))
		Expect(tok.IsUnaryOperator()).To(Equal(isUnary))
		Expect(tok.IsBinaryOperator()).To(Equal(isBinary))
	},
		Entry("=", token(lsl.TokenTypeOperator, "="), true, false, false),
		Entry(":=", token(lsl.TokenTypeOperator, ":="), true, false, false),
		Entry("+=", token(lsl.TokenTypeOperator, "+="), true, false, false),
		Entry(">>=", token(lsl.TokenTypeOperator, ">>="), true, false, false),
		Entry("!", token(lsl.TokenTypeOperator, "!"), false, true, false),
		Entry("-", token(lsl.TokenTypeOperator, "-"), false, true, true),
		Entry("+", token(lsl.TokenTypeOperator, "+"), false, true, true),
		Entry("^", token(lsl.TokenTypeOperator, "^"), false, true, true),
		Entry("*", token(lsl.TokenTypeOperator, "*"), false, false, true),
		Entry("==", token(lsl.TokenTypeOperator, "=="), false, false, true),
		Entry("&&", token(lsl.TokenTypeOperator, "&&"), false, false, true),
		Entry("<=", token(lsl.TokenTypeOperator, "<="), false, false, true),
		Entry("(", token(lsl.TokenTypeOperator, "("), false, false, false),
		Entry("operator value on a non-operator token", token(lsl.TokenTypeIdentifier, "+"), false, false, false),
	)
})
