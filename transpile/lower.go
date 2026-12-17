package transpile

import (
	"fmt"
	"go/scanner"
	"go/token"
	"strings"
)

// loweredSite records original .gollm source location for a lowered construct.
type loweredSite struct {
	kind string // "from" or "adapt"
	line int
	col  int
}

type lexToken struct {
	pos token.Pos
	tok token.Token
	lit string
	off int
	end int
}

// lowerSource rewrites .gollm contextual `from` constructs into valid Go syntax
// using synthetic markers (__gollm_from__ and __gollm_adapt__) so Go's own parser
// and type checker can analyze the file.
//
// Supported .gollm constructs:
//   - Field: from <expr>           -> Field: __gollm_from__(<expr>)
//   - Type from <expr> { ... }     -> __gollm_adapt__(Type{...}, <expr>)
//   - Type from <expr>             -> __gollm_adapt__(Type{}, <expr>)
func lowerSource(filename string, src []byte) ([]byte, []loweredSite, bool, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(filename, fset.Base(), len(src))

	var s scanner.Scanner
	var scanErr error
	s.Init(file, src, func(pos token.Position, msg string) {
		if scanErr == nil {
			scanErr = fmt.Errorf("%s:%d:%d: %s", filename, pos.Line, pos.Column, msg)
		}
	}, scanner.ScanComments)

	var toks []lexToken
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.COMMENT {
			continue
		}
		off := file.Offset(pos)
		end := off + tokenLen(tok, lit)
		toks = append(toks, lexToken{pos: pos, tok: tok, lit: lit, off: off, end: end})
	}
	if scanErr != nil {
		return nil, nil, false, scanErr
	}

	var out strings.Builder
	var sites []loweredSite
	cursor := 0
	hasLowered := false

	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		if tk.tok != token.IDENT || tk.lit != "from" {
			continue
		}

		// Case 1: `Field: from <expr>` (preceded by `:`, followed by an expression)
		if i > 0 && toks[i-1].tok == token.COLON && i+1 < len(toks) && isExprStart(toks[i+1]) {
			exprEndIdx := scanExprEnd(toks, i+1, false)
			exprStartOff := toks[i+1].off
			exprEndOff := toks[exprEndIdx].end
			pos := fset.Position(tk.pos)

			out.Write(src[cursor:tk.off])
			out.WriteString("__gollm_from__(")
			out.Write(src[exprStartOff:exprEndOff])
			out.WriteByte(')')

			sites = append(sites, loweredSite{kind: "from", line: pos.Line, col: pos.Column})
			cursor = exprEndOff
			i = exprEndIdx
			hasLowered = true
			continue
		}

		// Case 2: `<Type> from <expr>` or `<Type> from <expr> { ... }`
		// Supports struct types (`UserDTO`), slice types (`[]OrderSummary`),
		// and map types (`map[string]UserDTO`).
		if i > 0 && isTypeEnd(toks[i-1]) && i+1 < len(toks) && isExprStart(toks[i+1]) {
			typeStartIdx, isSliceType := scanTypeStartBackward(toks, i-1)
			if typeStartIdx > 0 {
				prev := toks[typeStartIdx-1].tok
				if prev == token.TYPE || prev == token.FUNC || prev == token.VAR || prev == token.CONST || prev == token.PACKAGE {
					continue
				}
			}

			exprEndIdx := scanExprEnd(toks, i+1, true)
			typeStartOff := toks[typeStartIdx].off
			typeEndOff := toks[i-1].end
			typeText := string(src[typeStartOff:typeEndOff])
			exprStartOff := toks[i+1].off
			exprEndOff := toks[exprEndIdx].end
			exprText := string(src[exprStartOff:exprEndOff])
			pos := fset.Position(tk.pos)

			// Check if followed by an override block `{ ... }`.
			overrideBlock := "{}"
			hasOverride := false
			nextIdx := exprEndIdx + 1
			finalEndOff := exprEndOff
			finalIdx := exprEndIdx
			if nextIdx < len(toks) && toks[nextIdx].tok == token.LBRACE {
				closeIdx, err := findMatchingBrace(toks, nextIdx)
				if err != nil {
					return nil, nil, false, fmt.Errorf("%s:%d:%d: %w", filename, pos.Line, pos.Column, err)
				}
				overrideBlock = string(src[toks[nextIdx].off:toks[closeIdx].end])
				hasOverride = true
				finalEndOff = toks[closeIdx].end
				finalIdx = closeIdx
			}

			out.Write(src[cursor:typeStartOff])
			if isSliceType && hasOverride {
				elemType := strings.TrimPrefix(typeText, "[]")
				out.WriteString("__gollm_slice_adapt__(")
				out.WriteString(typeText)
				out.WriteString("{}, ")
				out.WriteString(exprText)
				out.WriteString(", func() ")
				out.WriteString(elemType)
				out.WriteString(" { var item = (")
				out.WriteString(exprText)
				out.WriteString(")[0]; _ = item; return ")
				out.WriteString(elemType)
				out.WriteString(overrideBlock)
				out.WriteString(" })")
			} else {
				out.WriteString("__gollm_adapt__(")
				out.WriteString(typeText)
				out.WriteString(overrideBlock)
				out.WriteString(", ")
				out.WriteString(exprText)
				out.WriteByte(')')
			}

			sites = append(sites, loweredSite{kind: "adapt", line: pos.Line, col: pos.Column})
			cursor = finalEndOff
			i = finalIdx
			hasLowered = true
			continue
		}
	}

	out.Write(src[cursor:])
	if hasLowered {
		out.WriteString("\n" + syntheticDecls)
	}
	return []byte(out.String()), sites, hasLowered, nil
}

const syntheticDecls = `
func __gollm_from__(src any) any { return nil }
func __gollm_adapt__[Dst any](dst Dst, src any) Dst { return dst }
func __gollm_slice_adapt__[Dst any](dst []Dst, src any, _ func() Dst) []Dst { return dst }
`

// scanTypeStartBackward finds the starting token index of a Go type ending at endIdx:
//   - Ident or pkg.Ident
//   - []T (slice type)
//   - map[K]V (map type)
func scanTypeStartBackward(toks []lexToken, endIdx int) (startIdx int, isSlice bool) {
	idx := endIdx
	if idx >= 2 && toks[idx-1].tok == token.PERIOD && toks[idx-2].tok == token.IDENT {
		idx -= 2
	}
	if idx >= 1 && toks[idx-1].tok == token.MUL {
		idx--
	}
	if idx >= 2 && toks[idx-1].tok == token.RBRACK && toks[idx-2].tok == token.LBRACK {
		return idx - 2, true
	}
	if idx >= 4 && toks[idx-1].tok == token.RBRACK {
		depth := 0
		for j := idx - 1; j >= 0; j-- {
			if toks[j].tok == token.RBRACK {
				depth++
			} else if toks[j].tok == token.LBRACK {
				depth--
				if depth == 0 {
					if j >= 1 && toks[j-1].tok == token.MAP {
						return j - 1, false
					}
					break
				}
			}
		}
	}
	return idx, false
}

func tokenLen(tok token.Token, lit string) int {
	if lit != "" && tok != token.SEMICOLON {
		return len(lit)
	}
	if tok == token.SEMICOLON {
		if lit == ";" {
			return 1
		}
		return 0 // implicit newline semicolon
	}
	return len(tok.String())
}

func isTypeEnd(tk lexToken) bool {
	return tk.tok == token.IDENT
}

func isExprStart(tk lexToken) bool {
	switch tk.tok {
	case token.IDENT, token.LPAREN, token.MUL, token.AND:
		return true
	}
	return false
}

// scanExprEnd scans a simple Go source expression (identifiers, selectors, calls,
// indexing, derefs) stopping before `,`, `;`, `}`, `)`, or `{` (when stopAtBrace is true).
func scanExprEnd(toks []lexToken, start int, stopAtBrace bool) int {
	depthParen := 0
	depthBrack := 0
	depthBrace := 0
	last := start
	for i := start; i < len(toks); i++ {
		tk := toks[i]
		if depthParen == 0 && depthBrack == 0 && depthBrace == 0 {
			switch tk.tok {
			case token.COMMA, token.SEMICOLON, token.RBRACE, token.RPAREN:
				return last
			case token.LBRACE:
				if stopAtBrace {
					return last
				}
			}
		}
		switch tk.tok {
		case token.LPAREN:
			depthParen++
		case token.RPAREN:
			if depthParen == 0 {
				return last
			}
			depthParen--
		case token.LBRACK:
			depthBrack++
		case token.RBRACK:
			if depthBrack == 0 {
				return last
			}
			depthBrack--
		case token.LBRACE:
			depthBrace++
		case token.RBRACE:
			if depthBrace == 0 {
				return last
			}
			depthBrace--
		}
		last = i
	}
	return last
}

func findMatchingBrace(toks []lexToken, openIdx int) (int, error) {
	depth := 0
	for i := openIdx; i < len(toks); i++ {
		switch toks[i].tok {
		case token.LBRACE:
			depth++
		case token.RBRACE:
			depth--
			if depth == 0 {
				return i, nil
			}
		}
	}
	return -1, fmt.Errorf("unclosed '{' in adapt override block")
}
