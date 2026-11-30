package lsl

import (
	"iter"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Tokenizer is a mechanism to split LSL source code into key pieces of
// information, called tokens. Each token represents a single element of the
// source code, such as an identifier, a number, an operator, etc.
//
// Spaces and tabs only separate tokens and are not returned. Line breaks and
// comments, on the other hand, are returned as tokens of type
// [TokenTypeNewLine] and [TokenTypeComment] respectively.
//
// A Tokenizer must be created with [NewTokenizer]; the zero value is not
// usable. One would normally use the [Parser] to process LSL source code,
// since the Tokenizer provides low-level information about the source code.
type Tokenizer struct {
	source string
	offset int
	line   uint32
	column uint32
}

// Tokenize returns an iterator over the tokens of the given source code, as
// produced by a [Tokenizer]. The iterator does not yield the
// [TokenTypeEOF] token. If an error is encountered, the [TokenTypeError]
// token is yielded and the iteration stops.
func Tokenize(source string) iter.Seq[Token] {
	return func(yield func(Token) bool) {
		tokenizer := NewTokenizer(source)
		for {
			token := tokenizer.Next()
			if token.IsEOF() {
				return
			}
			if !yield(token) {
				return
			}
			if token.IsError() {
				return
			}
		}
	}
}

// NewTokenizer creates a new [Tokenizer] for the given source code. The source
// code is expected to be a valid UTF-8 string. If it contains an invalid UTF-8
// byte sequence, the [Tokenizer] returns the tokens that precede it and then a
// [TokenTypeError] token positioned at the invalid byte.
//
// A UTF-8 byte order mark (U+FEFF) at the very start of the source is skipped.
// Since columns are measured in bytes, the skipped mark still counts towards
// the columns of the first line. A byte order mark anywhere else results in
// a [TokenTypeError] token.
func NewTokenizer(source string) *Tokenizer {
	tokenizer := &Tokenizer{
		source: source,
		offset: 0,
		line:   1,
		column: 1,
	}
	if strings.HasPrefix(source, byteOrderMark) {
		tokenizer.moveTo(len(byteOrderMark))
	}
	return tokenizer
}

// byteOrderMark is the UTF-8 encoding of U+FEFF.
const byteOrderMark = "\xef\xbb\xbf"

// Next returns the next token in the source code. If there are no more tokens
// to return, it returns a token with the type [TokenTypeEOF], and any
// subsequent call returns the same token.
//
// If a token with the type [TokenTypeError] is returned, the Tokenizer does
// not advance past the offending input and any subsequent call will return
// the same error.
func (t *Tokenizer) Next() Token {
	for t.offset < len(t.source) {
		if message := t.encodingErrorAt(t.offset); message != "" {
			return Token{
				Type:  TokenTypeError,
				Value: message,
				Pos:   t.currentPosition(),
			}
		}
		switch {
		case t.nextIsWhitespace():
			t.scanWhitespace()
		case t.nextIsNewLine():
			result := t.scanNewLine()
			if !result.IsError() {
				t.line++
				t.column = 1
			}
			return result
		case t.nextIsComment():
			return t.scanComment()
		case t.nextIsIdentifier():
			return t.scanIdentifier()
		case t.nextIsOperator():
			return t.scanOperator()
		case t.nextIsNumber():
			return t.scanNumber()
		default:
			return t.scanUnknown()
		}
	}
	return Token{
		Type: TokenTypeEOF,
		Pos:  At(t.line, t.column),
	}
}

func (t *Tokenizer) currentPosition() Position {
	return At(t.line, t.column)
}

func (t *Tokenizer) moveTo(offset int) {
	t.column += uint32(offset - t.offset)
	t.offset = offset
}

func (t *Tokenizer) nextIsWhitespace() bool {
	ch, _ := t.peekRune(t.offset)
	return isWhitespaceChar(ch)
}

func (t *Tokenizer) scanWhitespace() {
	for t.offset < len(t.source) {
		ch, newOffset := t.peekRune(t.offset)
		if !isWhitespaceChar(ch) {
			break
		}
		t.moveTo(newOffset)
	}
}

func (t *Tokenizer) nextIsNewLine() bool {
	ch, _ := t.peekRune(t.offset)
	return isNewLineChar(ch)
}

func (t *Tokenizer) scanNewLine() Token {
	position := t.currentPosition()
	start := t.offset

	ch1, _ := t.peekRune(t.offset)
	ch2, _ := t.peekRune(t.offset + 1)

	switch {
	case ch1 == '\r' && ch2 == '\n':
		t.moveTo(t.offset + 2)
		return Token{
			Type:  TokenTypeNewLine,
			Value: t.source[start:t.offset],
			Pos:   position,
		}
	case ch1 == '\n':
		t.moveTo(t.offset + 1)
		return Token{
			Type:  TokenTypeNewLine,
			Value: t.source[start:t.offset],
			Pos:   position,
		}
	default:
		return Token{
			Pos:   position,
			Type:  TokenTypeError,
			Value: "expected a newline sequence",
		}
	}
}

func (t *Tokenizer) nextIsComment() bool {
	ch1, _ := t.peekRune(t.offset)
	ch2, _ := t.peekRune(t.offset + 1)
	return ch1 == '/' && ch2 == '/'
}

func (t *Tokenizer) scanComment() Token {
	pos := t.currentPosition()
	_, newOffset := t.peekRune(t.offset) // Skip first '/'
	t.moveTo(newOffset)
	_, newOffset = t.peekRune(t.offset) // Skip second '/'
	t.moveTo(newOffset)
	start := t.offset
	for t.offset < len(t.source) {
		if message := t.encodingErrorAt(t.offset); message != "" {
			return Token{
				Type:  TokenTypeError,
				Value: message,
				Pos:   t.currentPosition(),
			}
		}
		ch, newOffset := t.peekRune(t.offset)
		if isNewLineChar(ch) {
			break
		}
		t.moveTo(newOffset)
	}
	return Token{
		Type:  TokenTypeComment,
		Value: strings.TrimSpace(t.source[start:t.offset]),
		Pos:   pos,
	}
}

func (t *Tokenizer) nextIsIdentifier() bool {
	ch, _ := t.peekRune(t.offset)
	return isIdentifierChar(ch, 0)
}

func (t *Tokenizer) scanIdentifier() Token {
	pos := t.currentPosition()
	start := t.offset
	charIndex := 0
	for t.offset < len(t.source) {
		ch, newOffset := t.peekRune(t.offset)
		if !isIdentifierChar(ch, charIndex) {
			break
		}
		t.moveTo(newOffset)
		charIndex++
	}
	return Token{
		Type:  TokenTypeIdentifier,
		Value: t.source[start:t.offset],
		Pos:   pos,
	}
}

func (t *Tokenizer) nextIsOperator() bool {
	ch, _ := t.peekRune(t.offset)
	return isOperatorChar(ch)
}

func (t *Tokenizer) scanOperator() Token {
	pos := t.currentPosition()
	ch1, ch1Offset := t.peekRune(t.offset)
	ch2, ch2Offset := t.peekRune(ch1Offset)
	ch3, ch3Offset := t.peekRune(ch2Offset)
	switch {
	case ch1 == '>' && ch2 == '>' && ch3 == '=':
		t.moveTo(ch3Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorShr,
			Pos:   pos,
		}
	case ch1 == '<' && ch2 == '<' && ch3 == '=':
		t.moveTo(ch3Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorShl,
			Pos:   pos,
		}
	case ch1 == ':' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorAuto,
			Pos:   pos,
		}
	case ch1 == '=' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorEq,
			Pos:   pos,
		}
	case ch1 == '+' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorAdd,
			Pos:   pos,
		}
	case ch1 == '-' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorSub,
			Pos:   pos,
		}
	case ch1 == '*' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorMul,
			Pos:   pos,
		}
	case ch1 == '/' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorDiv,
			Pos:   pos,
		}
	case ch1 == '%' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorMod,
			Pos:   pos,
		}
	case ch1 == '&' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorAnd,
			Pos:   pos,
		}
	case ch1 == '^' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorXor,
			Pos:   pos,
		}
	case ch1 == '|' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: AssignmentOperatorOr,
			Pos:   pos,
		}
	case ch1 == '<' && ch2 == '<':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorShl,
			Pos:   pos,
		}
	case ch1 == '>' && ch2 == '>':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorShr,
			Pos:   pos,
		}
	case ch1 == '!' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorNotEq,
			Pos:   pos,
		}
	case ch1 == '>' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorGreaterEq,
			Pos:   pos,
		}
	case ch1 == '<' && ch2 == '=':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorLessEq,
			Pos:   pos,
		}
	case ch1 == '&' && ch2 == '&':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorAnd,
			Pos:   pos,
		}
	case ch1 == '|' && ch2 == '|':
		t.moveTo(ch2Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: BinaryOperatorOr,
			Pos:   pos,
		}
	case ch1 == '(':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "(",
			Pos:   pos,
		}
	case ch1 == ')':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: ")",
			Pos:   pos,
		}
	case ch1 == ',':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: ",",
			Pos:   pos,
		}
	case ch1 == '{':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "{",
			Pos:   pos,
		}
	case ch1 == '}':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "}",
			Pos:   pos,
		}
	case ch1 == '=':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "=",
			Pos:   pos,
		}
	case ch1 == '+':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "+",
			Pos:   pos,
		}
	case ch1 == '-':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "-",
			Pos:   pos,
		}
	case ch1 == '.':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: ".",
			Pos:   pos,
		}
	case ch1 == '*':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "*",
			Pos:   pos,
		}
	case ch1 == '/':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "/",
			Pos:   pos,
		}
	case ch1 == '%':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "%",
			Pos:   pos,
		}
	case ch1 == '^':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "^",
			Pos:   pos,
		}
	case ch1 == '|':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "|",
			Pos:   pos,
		}
	case ch1 == '&':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "&",
			Pos:   pos,
		}
	case ch1 == '<':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "<",
			Pos:   pos,
		}
	case ch1 == '>':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: ">",
			Pos:   pos,
		}
	case ch1 == '!':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "!",
			Pos:   pos,
		}
	case ch1 == '[':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "[",
			Pos:   pos,
		}
	case ch1 == ']':
		t.moveTo(ch1Offset)
		return Token{
			Type:  TokenTypeOperator,
			Value: "]",
			Pos:   pos,
		}
	default:
		return Token{
			Type:  TokenTypeError,
			Value: "unknown operator",
			Pos:   pos,
		}
	}
}

func (t *Tokenizer) nextIsNumber() bool {
	ch, _ := t.peekRune(t.offset)
	return isDecimalDigit(ch)
}

func (t *Tokenizer) scanNumber() Token {
	pos := t.currentPosition()
	start := t.offset
	end := t.skipDigits(start)
	if ch, next := t.peekRune(end); ch == '.' {
		end = t.skipDigits(next)
	}
	if ch, _ := t.peekRune(end); ch == '.' || isIdentifierChar(ch, 1) {
		return Token{
			Type:  TokenTypeError,
			Value: "invalid number literal",
			Pos:   pos,
		}
	}
	t.moveTo(end)
	return Token{
		Type:  TokenTypeNumber,
		Value: t.source[start:t.offset],
		Pos:   pos,
	}
}

func (t *Tokenizer) scanUnknown() Token {
	pos := t.currentPosition()
	return Token{
		Type:  TokenTypeError,
		Value: "unknown code sequence",
		Pos:   pos,
	}
}

func (t *Tokenizer) skipDigits(offset int) int {
	for {
		ch, next := t.peekRune(offset)
		if !isDecimalDigit(ch) {
			return offset
		}
		offset = next
	}
}

// encodingErrorAt returns a message describing why the character at the given
// offset is not allowed in the source code, or an empty string if it is
// allowed. A correctly encoded U+FFFD in the source is allowed.
func (t *Tokenizer) encodingErrorAt(offset int) string {
	ch, newOffset := t.peekRune(offset)
	switch {
	case ch == utf8.RuneError && newOffset-offset == 1:
		return "invalid UTF-8 encoding"
	case strings.HasPrefix(t.source[offset:], byteOrderMark):
		return "illegal byte order mark"
	default:
		return ""
	}
}

func (t *Tokenizer) peekRune(offset int) (rune, int) {
	if offset >= len(t.source) {
		return utf8.RuneError, offset
	}
	r, size := utf8.DecodeRuneInString(t.source[offset:])
	return r, offset + size
}

func isWhitespaceChar(ch rune) bool {
	return ch == ' ' || ch == '\t'
}

func isNewLineChar(ch rune) bool {
	return ch == '\n' || ch == '\r'
}

func isIdentifierChar(ch rune, pos int) bool {
	return unicode.IsLetter(ch) || ch == '_' || (pos > 0 && unicode.IsDigit(ch)) || (pos == 0 && ch == '#')
}

func isOperatorChar(ch rune) bool {
	return slices.Contains(operatorChars, ch)
}

func isDecimalDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}
