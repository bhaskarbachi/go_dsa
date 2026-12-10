package stack

import (
	"errors"
	"fmt"
)

var ErrNoOpeningBracket = errors.New("opening bracket should present")
var ErrNoClosingBracket = errors.New("closing bracket should present")
var ErrExtraBracket = errors.New("extra bracket should not present")

var openingBrackets = map[rune]struct{}{'(': struct{}{}, '[': struct{}{}, '{': struct{}{}}
var closingBrackets = map[rune]struct{}{')': struct{}{}, ']': struct{}{}, '}': struct{}{}}
var matchingBarckets = map[rune]rune{'(': ')', '[': ']', '{': '}'}

// BracketLinter return true when mathcing brackets are present (in order).
func BracketLinter(code string) (bool, error) {
	//bracket stack
	bs := New[rune]()

	for _, r := range code {
		if isOpeningBracket(r) {
			bs.Push(r)
		} else if isClosingBracket(r) {
			lastOpeningBracket, err := bs.Pop()
			if err != nil {
				return false, fmt.Errorf("closing bracket %q has no opening bracket:%w", r, ErrNoOpeningBracket)
			}

			if !isBracketsMatched(lastOpeningBracket, r) {
				return false, fmt.Errorf("opening bracket %q not mathced with closing bracket %q :%w", lastOpeningBracket, r, ErrNoClosingBracket)

			}
		}
	}

	if bs.Size() > 0 {
		return false, fmt.Errorf("extra opening brackets should not present %q: %w", bs.data, ErrExtraBracket)
	}

	return true, nil
}

func isOpeningBracket(r rune) bool {
	_, ok := openingBrackets[r]
	return ok
}

func isClosingBracket(r rune) bool {
	_, ok := closingBrackets[r]
	return ok
}

func isBracketsMatched(openBracket, closeBracket rune) bool {
	matchingCloseBracket := matchingBarckets[openBracket]
	return matchingCloseBracket == closeBracket
}
