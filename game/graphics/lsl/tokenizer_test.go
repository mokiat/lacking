package lsl_test

import (
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/mokiat/lacking/game/graphics/lsl"
)

var _ = Describe("Tokenizer", func() {
	token := func(kind lsl.TokenType, value string, pos lsl.Position) lsl.Token {
		return lsl.Token{
			Type:  kind,
			Value: value,
			Pos:   pos,
		}
	}

	DescribeTable("Next", func(inSource string, expectedTokens []lsl.Token) {
		outTokens := slices.Collect(lsl.Tokenize(inSource))
		Expect(outTokens).To(Equal(expectedTokens))
	},
		Entry("blank source",
			openTestFile("tokenizer", "blank.lsl"),
			nil,
		),
		Entry("empty source",
			openTestFile("tokenizer", "empty.lsl"),
			nil,
		),
		Entry("comment",
			openTestFile("tokenizer", "comment.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),
				token(lsl.TokenTypeComment, "This is a comment", lsl.At(2, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 21)),
				token(lsl.TokenTypeComment, "This is another comment", lsl.At(3, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 26)),
			},
		),
		Entry("block declaration",
			openTestFile("tokenizer", "block-declaration.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),
				token(lsl.TokenTypeIdentifier, "uniforms", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "{", lsl.At(2, 10)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 11)),
				token(lsl.TokenTypeOperator, "}", lsl.At(3, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 2)),
				token(lsl.TokenTypeIdentifier, "uniforms", lsl.At(4, 1)),
				token(lsl.TokenTypeOperator, "{", lsl.At(4, 9)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 10)),
				token(lsl.TokenTypeOperator, "}", lsl.At(5, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 2)),
			},
		),
		Entry("block content declaration",
			openTestFile("tokenizer", "block-content-declaration.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),
				token(lsl.TokenTypeIdentifier, "color", lsl.At(2, 1)),
				token(lsl.TokenTypeIdentifier, "vec3", lsl.At(2, 7)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 11)),
				token(lsl.TokenTypeIdentifier, "intensity", lsl.At(3, 1)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(3, 13)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 18)),
			},
		),
		Entry("function declaration",
			openTestFile("tokenizer", "function-declaration.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "func", lsl.At(2, 1)),
				token(lsl.TokenTypeIdentifier, "hello", lsl.At(2, 6)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 11)),
				token(lsl.TokenTypeIdentifier, "a", lsl.At(2, 12)),
				token(lsl.TokenTypeIdentifier, "vec3", lsl.At(2, 14)),
				token(lsl.TokenTypeOperator, ",", lsl.At(2, 18)),
				token(lsl.TokenTypeIdentifier, "b", lsl.At(2, 20)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(2, 22)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 27)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 29)),
				token(lsl.TokenTypeIdentifier, "vec4", lsl.At(2, 30)),
				token(lsl.TokenTypeOperator, ",", lsl.At(2, 34)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(2, 36)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 41)),
				token(lsl.TokenTypeOperator, "{", lsl.At(2, 43)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 44)),
				token(lsl.TokenTypeOperator, "}", lsl.At(3, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 2)),

				token(lsl.TokenTypeIdentifier, "func", lsl.At(4, 1)),
				token(lsl.TokenTypeIdentifier, "world", lsl.At(4, 6)),
				token(lsl.TokenTypeOperator, "(", lsl.At(4, 11)),
				token(lsl.TokenTypeOperator, ")", lsl.At(4, 12)),
				token(lsl.TokenTypeIdentifier, "vec3", lsl.At(4, 14)),
				token(lsl.TokenTypeOperator, "{", lsl.At(4, 19)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 20)),
				token(lsl.TokenTypeOperator, "}", lsl.At(5, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 2)),

				token(lsl.TokenTypeIdentifier, "func", lsl.At(6, 1)),
				token(lsl.TokenTypeIdentifier, "test", lsl.At(6, 6)),
				token(lsl.TokenTypeOperator, "(", lsl.At(6, 10)),
				token(lsl.TokenTypeOperator, ")", lsl.At(6, 11)),
				token(lsl.TokenTypeOperator, "{", lsl.At(6, 13)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(6, 14)),
				token(lsl.TokenTypeOperator, "}", lsl.At(7, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(7, 2)),
			},
		),
		Entry("var declaration",
			openTestFile("tokenizer", "var-declaration.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "var", lsl.At(2, 1)),
				token(lsl.TokenTypeIdentifier, "a", lsl.At(2, 5)),
				token(lsl.TokenTypeIdentifier, "vec3", lsl.At(2, 7)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 11)),

				token(lsl.TokenTypeIdentifier, "var", lsl.At(3, 1)),
				token(lsl.TokenTypeIdentifier, "b", lsl.At(3, 5)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(3, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 13)),
				token(lsl.TokenTypeNumber, "1.0", lsl.At(3, 15)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 18)),

				token(lsl.TokenTypeIdentifier, "var", lsl.At(4, 1)),
				token(lsl.TokenTypeIdentifier, "c", lsl.At(4, 5)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(4, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(4, 13)),
				token(lsl.TokenTypeOperator, "-", lsl.At(4, 15)),
				token(lsl.TokenTypeNumber, "1.0", lsl.At(4, 16)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 19)),

				token(lsl.TokenTypeIdentifier, "d", lsl.At(5, 1)),
				token(lsl.TokenTypeOperator, ":=", lsl.At(5, 3)),
				token(lsl.TokenTypeNumber, "13", lsl.At(5, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 8)),
			},
		),
		Entry("field access",
			openTestFile("tokenizer", "field-access.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "color", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, ".", lsl.At(2, 6)),
				token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 8)),
				token(lsl.TokenTypeNumber, "1.0", lsl.At(2, 9)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 12)),

				token(lsl.TokenTypeIdentifier, "color", lsl.At(3, 1)),
				token(lsl.TokenTypeOperator, ".", lsl.At(3, 6)),
				token(lsl.TokenTypeIdentifier, "y", lsl.At(3, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 8)),
				token(lsl.TokenTypeOperator, "-", lsl.At(3, 9)),
				token(lsl.TokenTypeIdentifier, "color", lsl.At(3, 10)),
				token(lsl.TokenTypeOperator, ".", lsl.At(3, 15)),
				token(lsl.TokenTypeIdentifier, "x", lsl.At(3, 16)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 17)),
			},
		),
		Entry("index access",
			openTestFile("tokenizer", "index-access.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "a", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "[", lsl.At(2, 2)),
				token(lsl.TokenTypeNumber, "7", lsl.At(2, 3)),
				token(lsl.TokenTypeOperator, "]", lsl.At(2, 4)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 6)),
				token(lsl.TokenTypeNumber, "15", lsl.At(2, 8)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 10)),

				token(lsl.TokenTypeIdentifier, "user", lsl.At(3, 1)),
				token(lsl.TokenTypeOperator, ".", lsl.At(3, 5)),
				token(lsl.TokenTypeIdentifier, "scores", lsl.At(3, 6)),
				token(lsl.TokenTypeOperator, "[", lsl.At(3, 12)),
				token(lsl.TokenTypeNumber, "99", lsl.At(3, 13)),
				token(lsl.TokenTypeOperator, "]", lsl.At(3, 15)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 17)),
				token(lsl.TokenTypeNumber, "88", lsl.At(3, 19)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 21)),
			},
		),
		Entry("numeric expression",
			openTestFile("tokenizer", "numeric-expression.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 3)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 5)),
				token(lsl.TokenTypeNumber, "7.1", lsl.At(2, 6)),
				token(lsl.TokenTypeOperator, "*", lsl.At(2, 10)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 12)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 13)),
				token(lsl.TokenTypeNumber, "13", lsl.At(2, 14)),
				token(lsl.TokenTypeOperator, "/", lsl.At(2, 17)),
				token(lsl.TokenTypeNumber, "2", lsl.At(2, 19)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 20)),
				token(lsl.TokenTypeOperator, "%", lsl.At(2, 21)),
				token(lsl.TokenTypeNumber, "5.5", lsl.At(2, 22)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 25)),
				token(lsl.TokenTypeOperator, "+", lsl.At(2, 26)),
				token(lsl.TokenTypeNumber, "3.0", lsl.At(2, 27)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 30)),
				token(lsl.TokenTypeOperator, "-", lsl.At(2, 32)),
				token(lsl.TokenTypeNumber, "5", lsl.At(2, 34)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 35)),
			},
		),
		Entry("bit-wise expression",
			openTestFile("tokenizer", "bit-wise-expression.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 3)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 5)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 6)),
				token(lsl.TokenTypeNumber, "6", lsl.At(2, 7)),
				token(lsl.TokenTypeOperator, "<<", lsl.At(2, 9)),
				token(lsl.TokenTypeNumber, "1", lsl.At(2, 12)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 13)),
				token(lsl.TokenTypeOperator, "^", lsl.At(2, 15)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 17)),
				token(lsl.TokenTypeNumber, "8", lsl.At(2, 18)),
				token(lsl.TokenTypeOperator, ">>", lsl.At(2, 20)),
				token(lsl.TokenTypeNumber, "2", lsl.At(2, 23)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 24)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 25)),
				token(lsl.TokenTypeOperator, "|", lsl.At(2, 27)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 29)),
				token(lsl.TokenTypeNumber, "3", lsl.At(2, 30)),
				token(lsl.TokenTypeOperator, "&", lsl.At(2, 32)),
				token(lsl.TokenTypeNumber, "5", lsl.At(2, 34)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 35)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 36)),
			},
		),
		Entry("boolean expression",
			openTestFile("tokenizer", "boolean-expression.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 3)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 5)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 6)),
				token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 7)),
				token(lsl.TokenTypeOperator, ".", lsl.At(2, 8)),
				token(lsl.TokenTypeIdentifier, "z", lsl.At(2, 9)),
				token(lsl.TokenTypeOperator, "==", lsl.At(2, 11)),
				token(lsl.TokenTypeIdentifier, "z", lsl.At(2, 14)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 15)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 17)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 20)),
				token(lsl.TokenTypeNumber, "5", lsl.At(2, 21)),
				token(lsl.TokenTypeOperator, "!=", lsl.At(2, 23)),
				token(lsl.TokenTypeNumber, "4", lsl.At(2, 26)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 27)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 29)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 32)),
				token(lsl.TokenTypeNumber, "1", lsl.At(2, 33)),
				token(lsl.TokenTypeOperator, "<", lsl.At(2, 35)),
				token(lsl.TokenTypeNumber, "2", lsl.At(2, 37)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 38)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 40)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 43)),
				token(lsl.TokenTypeNumber, "1.1", lsl.At(2, 44)),
				token(lsl.TokenTypeOperator, ">", lsl.At(2, 47)),
				token(lsl.TokenTypeNumber, "3", lsl.At(2, 48)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 49)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 51)),
				token(lsl.TokenTypeIdentifier, "true", lsl.At(2, 54)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 58)),
				token(lsl.TokenTypeOperator, "||", lsl.At(2, 60)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 63)),
				token(lsl.TokenTypeIdentifier, "false", lsl.At(2, 64)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 69)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 71)),
				token(lsl.TokenTypeNumber, "5", lsl.At(2, 72)),
				token(lsl.TokenTypeOperator, ">=", lsl.At(2, 74)),
				token(lsl.TokenTypeNumber, "9", lsl.At(2, 77)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 78)),
				token(lsl.TokenTypeOperator, "&&", lsl.At(2, 79)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 82)),
				token(lsl.TokenTypeNumber, "2", lsl.At(2, 83)),
				token(lsl.TokenTypeOperator, "<=", lsl.At(2, 85)),
				token(lsl.TokenTypeNumber, "1", lsl.At(2, 88)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 89)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 90)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 91)),

				token(lsl.TokenTypeIdentifier, "y", lsl.At(3, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 3)),
				token(lsl.TokenTypeOperator, "!", lsl.At(3, 5)),
				token(lsl.TokenTypeIdentifier, "true", lsl.At(3, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 10)),
			},
		),
		Entry("assignments",
			openTestFile("tokenizer", "assignments.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "a", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(2, 2)),
				token(lsl.TokenTypeNumber, "13", lsl.At(2, 3)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 5)),

				token(lsl.TokenTypeIdentifier, "b", lsl.At(3, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 3)),
				token(lsl.TokenTypeNumber, "55.3", lsl.At(3, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 9)),

				token(lsl.TokenTypeIdentifier, "c", lsl.At(4, 1)),
				token(lsl.TokenTypeOperator, "+=", lsl.At(4, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(4, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 7)),

				token(lsl.TokenTypeIdentifier, "d", lsl.At(5, 1)),
				token(lsl.TokenTypeOperator, "+=", lsl.At(5, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(5, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(5, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 6)),

				token(lsl.TokenTypeIdentifier, "e", lsl.At(6, 1)),
				token(lsl.TokenTypeOperator, "-=", lsl.At(6, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(6, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(6, 7)),

				token(lsl.TokenTypeIdentifier, "f", lsl.At(7, 1)),
				token(lsl.TokenTypeOperator, "-=", lsl.At(7, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(7, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(7, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(7, 6)),

				token(lsl.TokenTypeIdentifier, "g", lsl.At(8, 1)),
				token(lsl.TokenTypeOperator, "*=", lsl.At(8, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(8, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(8, 7)),

				token(lsl.TokenTypeIdentifier, "h", lsl.At(9, 1)),
				token(lsl.TokenTypeOperator, "*=", lsl.At(9, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(9, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(9, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(9, 6)),

				token(lsl.TokenTypeIdentifier, "i", lsl.At(10, 1)),
				token(lsl.TokenTypeOperator, "/=", lsl.At(10, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(10, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(10, 7)),

				token(lsl.TokenTypeIdentifier, "j", lsl.At(11, 1)),
				token(lsl.TokenTypeOperator, "/=", lsl.At(11, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(11, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(11, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(11, 6)),

				token(lsl.TokenTypeIdentifier, "k", lsl.At(12, 1)),
				token(lsl.TokenTypeOperator, "%=", lsl.At(12, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(12, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(12, 7)),

				token(lsl.TokenTypeIdentifier, "l", lsl.At(13, 1)),
				token(lsl.TokenTypeOperator, "%=", lsl.At(13, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(13, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(13, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(13, 6)),

				token(lsl.TokenTypeIdentifier, "m", lsl.At(14, 1)),
				token(lsl.TokenTypeOperator, ">>=", lsl.At(14, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(14, 7)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(14, 8)),

				token(lsl.TokenTypeIdentifier, "n", lsl.At(15, 1)),
				token(lsl.TokenTypeOperator, ">>=", lsl.At(15, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(15, 5)),
				token(lsl.TokenTypeNumber, "5", lsl.At(15, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(15, 7)),

				token(lsl.TokenTypeIdentifier, "o", lsl.At(16, 1)),
				token(lsl.TokenTypeOperator, "<<=", lsl.At(16, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(16, 7)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(16, 8)),

				token(lsl.TokenTypeIdentifier, "p", lsl.At(17, 1)),
				token(lsl.TokenTypeOperator, "<<=", lsl.At(17, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(17, 5)),
				token(lsl.TokenTypeNumber, "5", lsl.At(17, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(17, 7)),

				token(lsl.TokenTypeIdentifier, "q", lsl.At(18, 1)),
				token(lsl.TokenTypeOperator, "&=", lsl.At(18, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(18, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(18, 7)),

				token(lsl.TokenTypeIdentifier, "r", lsl.At(19, 1)),
				token(lsl.TokenTypeOperator, "&=", lsl.At(19, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(19, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(19, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(19, 6)),

				token(lsl.TokenTypeIdentifier, "s", lsl.At(20, 1)),
				token(lsl.TokenTypeOperator, "^=", lsl.At(20, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(20, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(20, 7)),

				token(lsl.TokenTypeIdentifier, "t", lsl.At(21, 1)),
				token(lsl.TokenTypeOperator, "^=", lsl.At(21, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(21, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(21, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(21, 6)),

				token(lsl.TokenTypeIdentifier, "u", lsl.At(22, 1)),
				token(lsl.TokenTypeOperator, "|=", lsl.At(22, 3)),
				token(lsl.TokenTypeNumber, "5", lsl.At(22, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(22, 7)),

				token(lsl.TokenTypeIdentifier, "v", lsl.At(23, 1)),
				token(lsl.TokenTypeOperator, "|=", lsl.At(23, 2)),
				token(lsl.TokenTypeOperator, "-", lsl.At(23, 4)),
				token(lsl.TokenTypeNumber, "5", lsl.At(23, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(23, 6)),

				token(lsl.TokenTypeIdentifier, "w", lsl.At(24, 1)),
				token(lsl.TokenTypeOperator, ":=", lsl.At(24, 3)),
				token(lsl.TokenTypeNumber, "8", lsl.At(24, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(24, 7)),

				token(lsl.TokenTypeIdentifier, "x", lsl.At(25, 1)),
				token(lsl.TokenTypeOperator, ":=", lsl.At(25, 2)),
				token(lsl.TokenTypeNumber, "8", lsl.At(25, 4)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(25, 5)),
			},
		),
		Entry("func invocation",
			openTestFile("tokenizer", "func-invocation.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),

				token(lsl.TokenTypeIdentifier, "doSomething", lsl.At(2, 1)),
				token(lsl.TokenTypeOperator, "(", lsl.At(2, 12)),
				token(lsl.TokenTypeNumber, "15.55", lsl.At(2, 13)),
				token(lsl.TokenTypeOperator, ",", lsl.At(2, 18)),
				token(lsl.TokenTypeNumber, "10", lsl.At(2, 20)),
				token(lsl.TokenTypeOperator, ",", lsl.At(2, 22)),
				token(lsl.TokenTypeIdentifier, "someVar", lsl.At(2, 24)),
				token(lsl.TokenTypeOperator, ")", lsl.At(2, 31)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 32)),

				token(lsl.TokenTypeIdentifier, "var", lsl.At(3, 1)),
				token(lsl.TokenTypeIdentifier, "a", lsl.At(3, 5)),
				token(lsl.TokenTypeIdentifier, "vec4", lsl.At(3, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(3, 12)),
				token(lsl.TokenTypeIdentifier, "calculate", lsl.At(3, 14)),
				token(lsl.TokenTypeOperator, "(", lsl.At(3, 23)),
				token(lsl.TokenTypeOperator, ")", lsl.At(3, 24)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 25)),

				token(lsl.TokenTypeIdentifier, "var", lsl.At(4, 1)),
				token(lsl.TokenTypeIdentifier, "b", lsl.At(4, 5)),
				token(lsl.TokenTypeIdentifier, "float", lsl.At(4, 7)),
				token(lsl.TokenTypeOperator, "=", lsl.At(4, 13)),
				token(lsl.TokenTypeIdentifier, "sum", lsl.At(4, 15)),
				token(lsl.TokenTypeOperator, "(", lsl.At(4, 18)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 19)),
				token(lsl.TokenTypeNumber, "115.3", lsl.At(5, 3)),
				token(lsl.TokenTypeOperator, ",", lsl.At(5, 8)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 9)),
				token(lsl.TokenTypeIdentifier, "abs", lsl.At(6, 3)),
				token(lsl.TokenTypeOperator, "(", lsl.At(6, 6)),
				token(lsl.TokenTypeOperator, "-", lsl.At(6, 7)),
				token(lsl.TokenTypeNumber, "15", lsl.At(6, 8)),
				token(lsl.TokenTypeOperator, ")", lsl.At(6, 10)),
				token(lsl.TokenTypeOperator, ",", lsl.At(6, 11)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(6, 12)),
				token(lsl.TokenTypeOperator, ")", lsl.At(7, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(7, 2)),
			},
		),
		Entry("identifiers",
			openTestFile("tokenizer", "identifiers.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),
				token(lsl.TokenTypeIdentifier, "_", lsl.At(2, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 2)),
				token(lsl.TokenTypeIdentifier, "_a", lsl.At(3, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 3)),
				token(lsl.TokenTypeIdentifier, "a_b", lsl.At(4, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 4)),
				token(lsl.TokenTypeIdentifier, "__x__", lsl.At(5, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 6)),
				token(lsl.TokenTypeIdentifier, "a_1", lsl.At(6, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(6, 4)),
				token(lsl.TokenTypeIdentifier, "_1", lsl.At(7, 1)),
				token(lsl.TokenTypeOperator, "=", lsl.At(7, 4)),
				token(lsl.TokenTypeNumber, "2", lsl.At(7, 6)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(7, 7)),
			},
		),
		Entry("numbers",
			openTestFile("tokenizer", "numbers.lsl"),
			[]lsl.Token{
				token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 1)),
				token(lsl.TokenTypeNumber, "0", lsl.At(2, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(2, 2)),
				token(lsl.TokenTypeNumber, "42", lsl.At(3, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(3, 3)),
				token(lsl.TokenTypeNumber, "1.", lsl.At(4, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(4, 3)),
				token(lsl.TokenTypeNumber, "3.25", lsl.At(5, 1)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(5, 5)),
				token(lsl.TokenTypeNumber, "1.5", lsl.At(6, 1)),
				token(lsl.TokenTypeOperator, "+", lsl.At(6, 4)),
				token(lsl.TokenTypeNumber, "2", lsl.At(6, 5)),
				token(lsl.TokenTypeNewLine, "\n", lsl.At(6, 6)),
			},
		),
	)

	DescribeTable("Next with invalid numbers", func(inSource string, expectedTokens []lsl.Token) {
		outTokens := slices.Collect(lsl.Tokenize(inSource))
		Expect(outTokens).To(Equal(expectedTokens))
	},
		Entry("multiple dots", "1.2.3", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("consecutive dots", "1..2", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("letter suffix", "5abc", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("exponent", "1e5", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("letter after dot", "1.x", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("underscore", "5_000", []lsl.Token{
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 1)),
		}),
		Entry("after other tokens", "x = 12ab", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "x", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 3)),
			token(lsl.TokenTypeError, "invalid number literal", lsl.At(1, 5)),
		}),
		Entry("non-ASCII digit", "x = \xd9\xa3", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "x", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 3)),
			token(lsl.TokenTypeError, "unknown code sequence", lsl.At(1, 5)),
		}),
	)

	DescribeTable("Next with invalid UTF-8", func(inSource string, expectedTokens []lsl.Token) {
		outTokens := slices.Collect(lsl.Tokenize(inSource))
		Expect(outTokens).To(Equal(expectedTokens))
	},
		Entry("at start", "\xff", []lsl.Token{
			token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(1, 1)),
		}),
		Entry("after other tokens", "a = \xff", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 3)),
			token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(1, 5)),
		}),
		Entry("on a later line", "a\n  b\xff", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 2)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(2, 3)),
			token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(2, 4)),
		}),
		Entry("truncated multi-byte sequence", "x \xc3", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "x", lsl.At(1, 1)),
			token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(1, 3)),
		}),
		Entry("inside a comment", "// ab\xffc", []lsl.Token{
			token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(1, 6)),
		}),
		Entry("encoded replacement character in a comment is valid", "// \xef\xbf\xbd", []lsl.Token{
			token(lsl.TokenTypeComment, "\xef\xbf\xbd", lsl.At(1, 1)),
		}),
	)

	DescribeTable("Next with a byte order mark", func(inSource string, expectedTokens []lsl.Token) {
		outTokens := slices.Collect(lsl.Tokenize(inSource))
		Expect(outTokens).To(Equal(expectedTokens))
	},
		Entry("only a leading mark", "\xef\xbb\xbf", nil),
		Entry("leading mark is skipped", "\xef\xbb\xbfa = 1", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 4)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 6)),
			token(lsl.TokenTypeNumber, "1", lsl.At(1, 8)),
		}),
		Entry("leading mark affects only the first line", "\xef\xbb\xbf\nb", []lsl.Token{
			token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 4)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(2, 1)),
		}),
		Entry("second leading mark", "\xef\xbb\xbf\xef\xbb\xbfa", []lsl.Token{
			token(lsl.TokenTypeError, "illegal byte order mark", lsl.At(1, 4)),
		}),
		Entry("mark in the middle", "a \xef\xbb\xbfb", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeError, "illegal byte order mark", lsl.At(1, 3)),
		}),
		Entry("mark inside a comment", "// a\xef\xbb\xbfb", []lsl.Token{
			token(lsl.TokenTypeError, "illegal byte order mark", lsl.At(1, 5)),
		}),
	)

	Describe("Next after an error", func() {
		It("keeps returning the same error for invalid UTF-8 inside a comment", func() {
			tokenizer := lsl.NewTokenizer("// ab\xffc")
			firstErr := tokenizer.Next()
			Expect(firstErr).To(Equal(token(lsl.TokenTypeError, "invalid UTF-8 encoding", lsl.At(1, 6))))

			for range 3 {
				Expect(tokenizer.Next()).To(Equal(firstErr))
			}
		})

		It("keeps returning the same error for a lone carriage return", func() {
			tokenizer := lsl.NewTokenizer("a\rb")
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1))))

			firstErr := tokenizer.Next()
			Expect(firstErr.Type).To(Equal(lsl.TokenTypeError))
			Expect(firstErr.Pos).To(Equal(lsl.At(1, 2)))

			for range 3 {
				Expect(tokenizer.Next()).To(Equal(firstErr))
			}
		})
	})

	expectTokens := func(inSource string, expectedTokens []lsl.Token) {
		outTokens := slices.Collect(lsl.Tokenize(inSource))
		Expect(outTokens).To(Equal(expectedTokens))
	}

	DescribeTable("Next with unknown characters", expectTokens,
		Entry("at start", "$", []lsl.Token{
			token(lsl.TokenTypeError, "unknown code sequence", lsl.At(1, 1)),
		}),
		Entry("after other tokens", "a @ b", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeError, "unknown code sequence", lsl.At(1, 3)),
		}),
		Entry("on a later line", "a\n?", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 2)),
			token(lsl.TokenTypeError, "unknown code sequence", lsl.At(2, 1)),
		}),
	)

	DescribeTable("Next with CRLF line endings", expectTokens,
		Entry("statements", "a\r\nb = 1\r\n", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\r\n", lsl.At(1, 2)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(2, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(2, 3)),
			token(lsl.TokenTypeNumber, "1", lsl.At(2, 5)),
			token(lsl.TokenTypeNewLine, "\r\n", lsl.At(2, 6)),
		}),
		Entry("consecutive line endings", "\r\n\r\n", []lsl.Token{
			token(lsl.TokenTypeNewLine, "\r\n", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\r\n", lsl.At(2, 1)),
		}),
		Entry("comment", "// hi\r\nx", []lsl.Token{
			token(lsl.TokenTypeComment, "hi", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\r\n", lsl.At(1, 6)),
			token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 1)),
		}),
	)

	DescribeTable("Next without a trailing newline", expectTokens,
		Entry("statement", "a = 1", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 3)),
			token(lsl.TokenTypeNumber, "1", lsl.At(1, 5)),
		}),
		Entry("comment", "// hi", []lsl.Token{
			token(lsl.TokenTypeComment, "hi", lsl.At(1, 1)),
		}),
		Entry("comment after code", "a // hi", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeComment, "hi", lsl.At(1, 3)),
		}),
	)

	DescribeTable("Next with comments", expectTokens,
		Entry("after code", "a = 1 // set a\n", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 3)),
			token(lsl.TokenTypeNumber, "1", lsl.At(1, 5)),
			token(lsl.TokenTypeComment, "set a", lsl.At(1, 7)),
			token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 15)),
		}),
		Entry("empty", "//", []lsl.Token{
			token(lsl.TokenTypeComment, "", lsl.At(1, 1)),
		}),
		Entry("triple slash", "///x", []lsl.Token{
			token(lsl.TokenTypeComment, "/x", lsl.At(1, 1)),
		}),
		Entry("division assignment is not a comment", "a /= b // c", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "/=", lsl.At(1, 3)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(1, 6)),
			token(lsl.TokenTypeComment, "c", lsl.At(1, 8)),
		}),
		Entry("division is not a comment", "a / b", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "/", lsl.At(1, 3)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(1, 5)),
		}),
		Entry("surrounding whitespace is trimmed", "//  padded \t \nx", []lsl.Token{
			token(lsl.TokenTypeComment, "padded", lsl.At(1, 1)),
			token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 14)),
			token(lsl.TokenTypeIdentifier, "x", lsl.At(2, 1)),
		}),
	)

	DescribeTable("Next columns", expectTokens,
		Entry("tabs count as one byte", "\ta\tb", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 2)),
			token(lsl.TokenTypeIdentifier, "b", lsl.At(1, 4)),
		}),
		Entry("multi-byte characters count all their bytes", "h\xc3\xa9llo = 1", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "h\xc3\xa9llo", lsl.At(1, 1)),
			token(lsl.TokenTypeOperator, "=", lsl.At(1, 8)),
			token(lsl.TokenTypeNumber, "1", lsl.At(1, 10)),
		}),
	)

	DescribeTable("Next with reserved identifiers", expectTokens,
		Entry("vertex", "#vertex", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "#vertex", lsl.At(1, 1)),
		}),
		Entry("fragment function", "func #fragment()", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "func", lsl.At(1, 1)),
			token(lsl.TokenTypeIdentifier, "#fragment", lsl.At(1, 6)),
			token(lsl.TokenTypeOperator, "(", lsl.At(1, 15)),
			token(lsl.TokenTypeOperator, ")", lsl.At(1, 16)),
		}),
		// The tokenizer accepts any '#' identifier. Rejecting unknown ones is
		// left to the validator.
		Entry("lone hash", "#", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "#", lsl.At(1, 1)),
		}),
		Entry("hash followed by digit", "#5", []lsl.Token{
			token(lsl.TokenTypeIdentifier, "#5", lsl.At(1, 1)),
		}),
	)

	Describe("Next at the end of the source", func() {
		It("returns EOF for empty source", func() {
			tokenizer := lsl.NewTokenizer("")
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeEOF, "", lsl.At(1, 1))))
		})

		It("returns EOF positioned after the last token", func() {
			tokenizer := lsl.NewTokenizer("ab")
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeIdentifier, "ab", lsl.At(1, 1))))
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeEOF, "", lsl.At(1, 3))))
		})

		It("returns EOF on the line after a trailing newline", func() {
			tokenizer := lsl.NewTokenizer("a\n")
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1))))
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeNewLine, "\n", lsl.At(1, 2))))
			Expect(tokenizer.Next()).To(Equal(token(lsl.TokenTypeEOF, "", lsl.At(2, 1))))
		})

		It("keeps returning EOF", func() {
			tokenizer := lsl.NewTokenizer("a ")
			tokenizer.Next()
			eof := tokenizer.Next()
			Expect(eof.IsEOF()).To(BeTrue())
			for range 3 {
				Expect(tokenizer.Next()).To(Equal(eof))
			}
		})
	})

	Describe("Tokenize", func() {
		It("supports stopping early", func() {
			var outTokens []lsl.Token
			for tok := range lsl.Tokenize("a b c") {
				outTokens = append(outTokens, tok)
				if len(outTokens) == 2 {
					break
				}
			}
			Expect(outTokens).To(Equal([]lsl.Token{
				token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
				token(lsl.TokenTypeIdentifier, "b", lsl.At(1, 3)),
			}))
		})

		It("does not yield the EOF token", func() {
			outTokens := slices.Collect(lsl.Tokenize("a"))
			Expect(outTokens).To(Equal([]lsl.Token{
				token(lsl.TokenTypeIdentifier, "a", lsl.At(1, 1)),
			}))
		})
	})
})
