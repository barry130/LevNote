package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type formulaParser struct {
	rest  string
	nodes int
}

var formulaSymbols = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ", "varepsilon": "ε",
	"zeta": "ζ", "eta": "η", "theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ",
	"lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "omicron": "ο", "pi": "π", "varpi": "ϖ",
	"rho": "ρ", "varrho": "ϱ", "sigma": "σ", "varsigma": "ς", "tau": "τ", "upsilon": "υ",
	"phi": "ϕ", "varphi": "φ", "chi": "χ", "psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π",
	"Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	"times": "×", "cdot": "·", "div": "÷", "pm": "±", "mp": "∓", "le": "≤", "leq": "≤",
	"ge": "≥", "geq": "≥", "ne": "≠", "neq": "≠", "approx": "≈", "equiv": "≡", "propto": "∝",
	"sum": "∑", "prod": "∏", "int": "∫", "oint": "∮", "infty": "∞", "partial": "∂",
	"nabla": "∇", "forall": "∀", "exists": "∃", "in": "∈", "notin": "∉", "subset": "⊂",
	"subseteq": "⊆", "cup": "∪", "cap": "∩", "emptyset": "∅", "land": "∧", "lor": "∨",
	"to": "→", "rightarrow": "→", "leftarrow": "←", "Rightarrow": "⇒", "Leftrightarrow": "⇔",
	"ldots": "…", "cdots": "⋯", "dots": "…", "circ": "∘", "perp": "⊥", "angle": "∠",
	"sin": "sin", "cos": "cos", "tan": "tan", "log": "log", "ln": "ln", "lim": "lim",
	"exp": "exp", "min": "min", "max": "max", "langle": "⟨", "rangle": "⟩", "vert": "|",
	"lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈", "rceil": "⌉",
}

var formulaSpaces = map[string]float32{
	",": 3.0 / 18, ":": 4.0 / 18, ";": 5.0 / 18, " ": .33,
	"quad": 1, "qquad": 2, "enspace": .5, "thinspace": 3.0 / 18,
}

func (p *formulaParser) spaces() {
	p.rest = strings.TrimLeft(p.rest, " \t\r\n")
}

// Spaces before a script belong to its base. Leave other separators for
// sequence so the inline reading retains word and operator boundaries.
func (p *formulaParser) nextScript() bool {
	rest := strings.TrimLeft(p.rest, " \t\r\n")
	if len(rest) == 0 || rest[0] != '^' && rest[0] != '_' {
		return false
	}
	p.rest = rest
	return true
}

// Take one literal or one complete control word. A backslash followed by
// punctuation is a single control symbol, never an arbitrary escape.
func (p *formulaParser) token() string {
	if p.rest == "" {
		return ""
	}
	_, n := utf8.DecodeRuneInString(p.rest)
	if p.rest[0] == '\\' && len(p.rest) > 1 {
		for n < len(p.rest) {
			c := p.rest[n]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				break
			}
			n++
		}
		if n == 1 {
			_, size := utf8.DecodeRuneInString(p.rest[1:])
			n += size
		}
	}
	token := p.rest[:n]
	p.rest = p.rest[n:]
	return token
}

// A sequence ends at its own closing delimiter. Every descent through a
// group, radical, fraction or unbraced script consumes depth and node budget.
func (p *formulaParser) sequence(size float32, depth int, close string) (formulaBox, error) {
	if depth > formulaMaxDepth {
		return formulaBox{}, errFormulaLimit
	}
	var line formulaBox
	var plain strings.Builder
	for {
		beforeSpace := p.rest
		p.spaces()
		separated := len(p.rest) != len(beforeSpace)
		token := p.token()
		if token == "\\right" && strings.HasPrefix(close, "\\right") {
			p.spaces()
			token += p.token()
		}
		if token == close {
			break
		}
		if token == "" {
			return formulaBox{}, errFormulaSyntax
		}
		atom, err := p.atom(token, size, depth)
		if err != nil {
			return formulaBox{}, err
		}
		if separated && plain.Len() > 0 && !strings.HasSuffix(plain.String(), " ") && atom.plain != "" {
			plain.WriteByte(' ')
		}
		if p.nextScript() {
			if len(atom.glyphs) == 0 {
				return formulaBox{}, errFormulaSyntax
			}
			if token == "{" || token == "\\frac" || token == "\\dfrac" || token == "\\tfrac" {
				atom.plain = "(" + atom.plain + ")"
			}
			atom, err = p.scripts(atom, size, depth)
			if err != nil {
				return formulaBox{}, err
			}
		}
		line.place(atom, line.width, 0)
		plain.WriteString(atom.plain)
		if !line.fits() || plain.Len() > formulaMaxPlain {
			return formulaBox{}, errFormulaLimit
		}
	}
	if len(line.glyphs) == 0 {
		return formulaBox{}, errFormulaSyntax
	}
	line.plain = strings.TrimSpace(plain.String())
	return line, nil
}

func (p *formulaParser) group(size float32, depth int) (formulaBox, error) {
	p.spaces()
	if p.token() != "{" {
		return formulaBox{}, errFormulaSyntax
	}
	return p.sequence(size, depth+1, "}")
}

func (p *formulaParser) scripts(base formulaBox, size float32, depth int) (formulaBox, error) {
	var sub, sup formulaBox
	var plain strings.Builder
	for {
		upper := p.rest[0] == '^'
		if upper && sup.plain != "" || !upper && sub.plain != "" {
			return formulaBox{}, errFormulaSyntax
		}
		p.rest = p.rest[1:]
		p.spaces()
		argument, err := p.atom(p.token(), max(10, size*.72), depth+1)
		if err != nil {
			return formulaBox{}, err
		}
		if len(argument.glyphs) == 0 {
			return formulaBox{}, errFormulaSyntax
		}
		if upper {
			sup = argument
		} else {
			sub = argument
		}
		plain.WriteString(formulaScriptText(argument.plain, upper))
		if !p.nextScript() {
			break
		}
	}
	base = formulaScripts(base, sub, sup, size)
	base.plain += plain.String()
	return base, nil
}

func (p *formulaParser) atom(token string, size float32, depth int) (formulaBox, error) {
	p.nodes++
	if p.nodes > formulaMaxNodes || depth > formulaMaxDepth {
		return formulaBox{}, errFormulaLimit
	}
	switch token {
	case "", "}", ")", "]", "^", "_", "\\", "&", "#", "$", "~", "\\right", "\\rfloor", "\\rceil":
		return formulaBox{}, errFormulaSyntax
	case "{":
		return p.sequence(size, depth+1, "}")
	case "(", "[", "\\left":
		return p.delimited(token, size, depth)
	case "\\lfloor", "\\lceil":
		return p.delimited(token, size, depth)
	case "\\frac", "\\dfrac", "\\tfrac":
		childSize := max(11, size*.89)
		if token == "\\dfrac" {
			childSize = size
		} else if token == "\\tfrac" {
			childSize = max(10, size*.75)
		}
		top, err := p.group(childSize, depth)
		if err != nil {
			return formulaBox{}, err
		}
		bottom, err := p.group(childSize, depth)
		if err != nil {
			return formulaBox{}, err
		}
		return formulaFraction(top, bottom, size), nil
	case "\\sqrt":
		inner, err := p.group(size, depth)
		if err != nil {
			return formulaBox{}, err
		}
		return formulaRadical(inner, size), nil
	case "\\text":
		return p.text(size)
	}
	if strings.HasPrefix(token, "\\") {
		name := token[1:]
		if em, ok := formulaSpaces[name]; ok {
			return formulaBox{width: em * size, plain: " "}, nil
		}
		if len(name) == 1 && strings.Contains("{}%_$&", name) {
			return formulaText(name, size), nil
		}
		var ok bool
		token, ok = formulaSymbols[name]
		if !ok {
			return formulaBox{}, errFormulaSyntax
		}
	} else {
		r, _ := utf8.DecodeRuneInString(token)
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.Is(unicode.Sm, r) &&
			!strings.ContainsRune("+-=*/.,:;!?|'·，。；：、（）【】∞…", r) {
			return formulaBox{}, errFormulaSyntax
		}
	}
	if token == "∑" || token == "∏" || token == "∫" || token == "∮" {
		size *= 1.28
	}
	b := formulaText(token, size)
	if strings.Contains("+-=<>×·÷±∓≤≥≠≈≡∝∈∉→←⇒⇔", token) {
		b.shift(.1*size, 0)
		b.width += .2 * size
	}
	return b, nil
}

func (p *formulaParser) delimited(open string, size float32, depth int) (formulaBox, error) {
	paired := open == "\\left"
	if paired {
		p.spaces()
		open = p.token()
	}
	var right string
	switch open {
	case "(":
		right = ")"
	case "[":
		right = "]"
	case "\\{":
		open, right = "{", "\\}"
	case "|":
		right = "|"
	case "\\lfloor", "\\lceil":
		right = "\\r" + open[2:]
	default:
		return formulaBox{}, errFormulaSyntax
	}
	close := right
	if paired {
		close = "\\right" + right
	}
	inner, err := p.sequence(size, depth+1, close)
	if err != nil {
		return formulaBox{}, err
	}
	if open == "\\lfloor" || open == "\\lceil" {
		open, right = formulaSymbols[open[1:]], formulaSymbols[right[1:]]
	} else {
		right = strings.TrimPrefix(right, "\\")
	}
	if paired {
		size = min(24, max(size, (inner.above+inner.below)*.93))
	}
	center := (inner.below - inner.above) / 2
	b := formulaBox{plain: open + inner.plain + right}
	b.place(formulaText(open, size), 0, center)
	b.place(inner, b.width, 0)
	b.place(formulaText(right, size), b.width, center)
	return b, nil
}

func (p *formulaParser) text(size float32) (formulaBox, error) {
	p.spaces()
	if p.token() != "{" {
		return formulaBox{}, errFormulaSyntax
	}
	var text strings.Builder
	for p.rest != "" {
		token := p.token()
		if token == "}" {
			if strings.TrimSpace(text.String()) == "" {
				return formulaBox{}, errFormulaSyntax
			}
			return formulaText(text.String(), size), nil
		}
		if strings.HasPrefix(token, "\\") {
			if len(token) != 2 || !strings.Contains("{}%_#$& ", token[1:]) {
				return formulaBox{}, errFormulaSyntax
			}
			token = token[1:]
		} else {
			r, _ := utf8.DecodeRuneInString(token)
			if !unicode.IsPrint(r) || strings.ContainsRune("{$%#^_", r) {
				return formulaBox{}, errFormulaSyntax
			}
		}
		text.WriteString(token)
	}
	return formulaBox{}, errFormulaSyntax
}
