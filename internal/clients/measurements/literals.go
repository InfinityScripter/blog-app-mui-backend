package measurements

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/js"
)

// firstKey is how the object with the measurements begins.
const firstKey = "fetchedAt"

var errUnsupported = errors.New("only plain data is allowed")

// literals are the three objects of the script: the measurements and two tables that describe model families.
type literals struct {
	data    any
	tiers   any
	notable any
}

// readLiterals finds the data in the script of the source. It reads the syntax tree and never runs the code.
func readLiterals(script []byte) (literals, error) {
	tree, err := js.Parse(parse.NewInputBytes(script), js.Options{})
	if err != nil {
		return literals{}, fmt.Errorf("parse the script: %w", err)
	}

	search := &finder{}
	js.Walk(search, tree)

	// The bundler may put helpers between the tables, so only objects count.
	if len(search.objects) < 3 {
		return literals{}, errors.New("the script has no measurements or no tables of families")
	}

	values := make([]any, 3)

	for i := range values {
		if values[i], err = evaluate(search.objects[i]); err != nil {
			return literals{}, err
		}
	}

	return literals{data: values[0], tiers: values[1], notable: values[2]}, nil
}

// finder collects the objects of the declaration that starts with the measurements.
type finder struct {
	objects []*js.ObjectExpr
}

// Enter implements js.IVisitor.
func (f *finder) Enter(node js.INode) js.IVisitor {
	if len(f.objects) > 0 {
		return nil
	}

	declaration, ok := node.(*js.VarDecl)
	if !ok {
		return f
	}

	for _, item := range declaration.List {
		object, ok := item.Default.(*js.ObjectExpr)
		if ok && (len(f.objects) > 0 || startsWithData(object)) {
			f.objects = append(f.objects, object)
		}
	}

	return f
}

// Exit implements js.IVisitor.
func (f *finder) Exit(js.INode) {}

func startsWithData(object *js.ObjectExpr) bool {
	return len(object.List) > 0 && object.List[0].Name != nil && object.List[0].Name.IsIdent([]byte(firstKey))
}

// evaluate turns a literal into the types of encoding/json. A name, a call or a computed key is an error.
func evaluate(node js.IExpr) (any, error) {
	switch value := node.(type) {
	case *js.ObjectExpr:
		return evaluateObject(value)
	case *js.ArrayExpr:
		return evaluateArray(value)
	case *js.TemplateExpr:
		if value.Tag != nil || len(value.List) > 0 {
			return nil, errUnsupported
		}

		return unquote(value.Tail)
	case *js.LiteralExpr:
		return evaluateLiteral(value)
	case *js.UnaryExpr:
		// Minifiers write true as !0 and false as !1.
		if number, ok := value.X.(*js.LiteralExpr); ok && value.Op == js.NotToken {
			switch string(number.Data) {
			case "0":
				return true, nil
			case "1":
				return false, nil
			}
		}
	}

	return nil, errUnsupported
}

func evaluateObject(object *js.ObjectExpr) (any, error) {
	values := make(map[string]any, len(object.List))

	for _, field := range object.List {
		if field.Name == nil || field.Name.IsComputed() || field.Spread || field.Init != nil {
			return nil, errUnsupported
		}

		key := string(field.Name.Literal.Data)

		if field.Name.Literal.TokenType == js.StringToken {
			text, err := unquote(field.Name.Literal.Data)
			if err != nil {
				return nil, err
			}

			key = text
		}

		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("the key %q repeats", key)
		}

		value, err := evaluate(field.Value)
		if err != nil {
			return nil, err
		}

		values[key] = value
	}

	return values, nil
}

func evaluateArray(array *js.ArrayExpr) (any, error) {
	values := make([]any, 0, len(array.List))

	for _, item := range array.List {
		if item.Value == nil || item.Spread {
			return nil, errUnsupported
		}

		value, err := evaluate(item.Value)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

func evaluateLiteral(literal *js.LiteralExpr) (any, error) {
	switch literal.TokenType {
	case js.NullToken:
		return nil, nil
	case js.TrueToken:
		return true, nil
	case js.FalseToken:
		return false, nil
	case js.StringToken:
		return unquote(literal.Data)
	case js.DecimalToken, js.IntegerToken:
		return strconv.ParseFloat(string(literal.Data), 64)
	case js.HexadecimalToken:
		// Minifiers write large numbers this way.
		return strconv.ParseUint(string(literal.Data), 0, 64)
	default:
		return nil, errUnsupported
	}
}
