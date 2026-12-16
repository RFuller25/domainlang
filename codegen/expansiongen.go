package codegen

import (
	"strconv"
	"strings"

	"domain/ast"
)

// expansionFunc emits a user-defined Domain Expansion as one top-level Go
// function, once, and returns its name. A memoized definition gets a map
// beside it; a recursive one counts its depth against ast.MaxExpansionDepth.
func (g *gen) expansionFunc(d *ast.ExpansionDef) string {
	if name, ok := g.exps[d]; ok {
		return name
	}
	if g.exps == nil {
		g.exps = map[*ast.ExpansionDef]string{}
	}
	name := "dmExp_" + d.Name
	if strings.Contains(d.Name, ".") {
		name = "dmLin_" + strings.ReplaceAll(d.Name, ".", "_") // a Technique, or an Order By key
	}
	g.exps[d] = name // before the body, which may call itself

	env := make(exprEnv, len(d.Params))
	params := make([]string, len(d.Params))
	keys, keyGo := make([]string, len(d.Params)), make([]string, len(d.Params))
	for i, p := range d.Params {
		v, goT := "p"+strconv.Itoa(i), g.goType(d.In[i])
		params[i] = v + " " + goT
		env[p.Name] = exprBinding{expr: v, typ: d.In[i]}
		if d.Memo {
			keys[i], keyGo[i] = g.hashKey(d.In[i], v, goT)
		}
	}
	savedAmb, savedBinds := g.ambient, g.bindNames
	g.ambient, g.bindNames = nil, nil
	body, _ := g.compileExpr(d.Linked, env)
	g.ambient, g.bindNames = savedAmb, savedBinds

	out := g.goType(d.Out)
	var b strings.Builder
	b.WriteString("func " + name + "(" + strings.Join(params, ", ") + ") " + out + " {\n")
	memo := name + "Memo"
	if d.Memo {
		kt, kv := keyGo[0], keys[0]
		if len(keys) > 1 {
			kt = name + "Key"
			var fields strings.Builder
			for i, t := range keyGo {
				fields.WriteString("k" + strconv.Itoa(i) + " " + t + "; ")
			}
			g.decls = append(g.decls, "type "+kt+" struct{ "+fields.String()+"}")
			kv = kt + "{" + strings.Join(keys, ", ") + "}"
		}
		g.decls = append(g.decls, "var "+memo+" = map["+kt+"]"+out+"{}")
		b.WriteString("\tk := " + kv + "\n\tif v, ok := " + memo + "[k]; ok {\n\t\treturn v\n\t}\n")
	}
	if d.Recursive {
		g.helper("dmFail", declFail, "fmt", "os")
		g.helper("dmExpDepth", "var dmExpDepth int")
		b.WriteString("\tif dmExpDepth++; dmExpDepth > " + strconv.Itoa(ast.MaxExpansionDepth) +
			" {\n\t\tdmFail(\"%s\", " + goStr(ast.ExpansionDepthError(d.Name)) + ")\n\t}\n")
	}
	b.WriteString("\tr := " + body + "\n")
	if d.Recursive {
		b.WriteString("\tdmExpDepth--\n")
	}
	if d.Memo {
		b.WriteString("\t" + memo + "[k] = r\n")
	}
	b.WriteString("\treturn r\n}")
	g.decls = append(g.decls, b.String())
	return name
}
