" Vim/Neovim syntax highlighting for the Domain language (.domain).
" Mirrors the TextMate grammar in editors/vscode/syntaxes/.
if exists("b:current_syntax")
  finish
endif

" Comments run from their marker to end of line. There are two: `#`, and the
" word `technically` — held to word boundaries so `technicallyOK` stays an
" identifier, and matched without regard to case (\c) so a sentence may open a
" line with it. A marker inside a string is not a comment: the string region
" below starts earlier on such a line and wins, and contains only its own
" escapes and holes.
syn match domainComment /\%(#\|\c\<technically\>\).*$/ contains=@Spell

" Strings, with the standard escapes and Match Pattern typed holes.
syn region domainString start=/"/ skip=/\\./ end=/"/ contains=domainEscape,domainHole
syn match domainEscape /\\[nt\\"]/ contained
" One level of nesting: a repeated group's inner template has holes of its own,
" `{ds:( {n:int} {c:word} )+ sep=", "}`, and /{[^}]*}/ stopped at the first one.
syn match domainHole /{\%([^{}]\|{[^{}]*}\)*}/ contained

" Themed pipeline keywords (statement heads). Matched with \ze so the colon
" and operation phrase keep their own styling. Multi-word forms first.
syn match domainKeyword /^\s*\%(Reverse Cursed Technique\|Inherited Technique\|Maximum Technique\|Channeled Energy\|Cursed Technique\|Domain Expansion\|Cursed Energy\|Cursed Object\|Innate Domain\|Simple Domain\|Binding Vow\|Cursed Tool\|Incarnate\|Shikigami\|Channel\|Reveal\|Part\)\>/

" Foreign-language blocks: `Domain Expansion: Python` (or Go/rask/cRust/Weave) and
" everything indented beneath it, which is that language's source rather than
" Domain. \z( \) captures the opener's indentation and \z1 ends the region at
" the first non-blank line that is not indented past it — the same rule the
" lexer applies. The body is left unhighlighted: colouring another language as
" Domain is worse than not colouring it, and vim has no portable way to embed
" four grammars that may or may not be installed.
syn region domainForeign matchgroup=domainForeignHead
      \ start=/^\z(\s*\)\%(\%(Cursed Energy\|Cursed Technique\|Channeled Energy\|Maximum Technique\|Domain Expansion\|Reverse Cursed Technique\|Simple Domain\|Binding Vow\|Reveal\)\s*:\s*\)\=\%(Python\|Go\|rask\|cRust\|Weave\)\>\%(\s*:.*\)\=$/
      \ end=/^\z1\ze\S/me=s-1
      \ keepend

" Indented named arguments: Using:, Mode:, Seed:, From:, k: ...
" (`\%(=\)\@!` keeps `n := 1` out: that colon opens a walrus, not a label.)
syn match domainArgKey /^\s\+\zs[A-Za-z_][A-Za-z0-9_]*\ze:\%(=\)\@!/

" Local bindings: `Consider NAME As …` / `Consider NAME Of …`. The keywords are
" matched case-insensitively (\c), like the parser does, and the bound name is
" highlighted as the definition it is. Only this exact shape is a binding, so a
" phrase that merely starts with the word keeps its ordinary colouring.
"
" The name and the preposition are found by looking *behind* rather than by
" anchoring to `^` and stepping forward with \zs. They have to be: vim resumes
" matching where the previous item stopped, so a second `^…` rule for the same
" line is never reached once the first has claimed the start of it. The
" bounded form (\@40<=) keeps the backward scan to the width these lines
" actually have.
syn match domainBind /^\s*\c\<consider\>\ze\s\+[A-Za-z_][A-Za-z0-9_]*\s\+\c\%(as\|of\)\>/
syn match domainBindName /\%(^\s*\c\<consider\>\s\+\)\@40<=[A-Za-z_][A-Za-z0-9_]*\ze\s\+\c\%(as\|of\)\>/
syn match domainBindPrep /\%(^\s*\c\<consider\>\s\+[A-Za-z_][A-Za-z0-9_]*\s\+\)\@80<=\c\%(as\|of\)\>/

" Global declarations: `Cursed Object:` declares a global and `Cursed Tool:`
" changes one. Both write the declared name where a statement writes its
" operation phrase, so the name gets the colouring a definition gets and the
" preposition the colouring a keyword gets — as a `Consider` binding's do.
"
"     Cursed Object: total As 0
"     Cursed Tool:   total As total + 1
"
" Looking behind, for the reason given above: the keyword rule has already
" claimed the start of the line by the time these are tried.
syn match domainGlobalName /\%(^\s*\c\%(Cursed Object\|Cursed Tool\)\s*:\s*\)\@40<=[A-Za-z_][A-Za-z0-9_]*\ze\s\+\c\%(as\|of\)\>/
syn match domainGlobalPrep /\%(^\s*\c\%(Cursed Object\|Cursed Tool\)\s*:\s*[A-Za-z_][A-Za-z0-9_]*\s\+\)\@80<=\c\%(as\|of\)\>/

" The block form — a bare `Cursed Object:` and one declaration per indented
" line beneath it:
"
"     Cursed Object:
"         a As numa
"         b As numb
"
" Recognized by shape, and deliberately only for the `As` spelling: nothing
" else in the language writes `NAME As` at the start of an indented line, while
" `NAME of …` is also how an operation phrase reads (`Subsets of 3`), and
" colouring a primitive as a declared name would be worse than leaving the rarer
" `Of` declaration plain. The same rule, for the same reason, is what the
" editor's own highlighter applies (cmd/domain/repl_highlight.go).
" A Lineage: `Lineage "Name":`, `Trait name: Type`, `Heirloom name As …`,
" `Innate Technique "name"`, `Hereditary Technique "name"`, `Order By:`, `Curtain:`.
syn match domainLineage /^Lineage\>/
syn match domainLineage /^\s\+\zs\%(Trait\|Heirloom\|Innate Technique\|Hereditary Technique\|Order By\|Curtain\)\>/
syn match domainTraitName /\%(^\s\+\%(Trait\|Heirloom\)\s\+\)\@30<=[A-Za-z_][A-Za-z0-9_]*/
syn match domainDeclName /^\s\+\zs[A-Za-z_][A-Za-z0-9_]*\ze\s\+\c\<as\>/
syn match domainDeclPrep /\%(^\s\+[A-Za-z_][A-Za-z0-9_]*\s\+\)\@40<=\c\<as\>\ze\s/

" The Go-backed primitives (the operation phrases). Title Case, so they never
" collide with the lowercase builtins. Multi-word phrases first so the longest
" name wins.
syn match domainPrimitive /\<\%(Strongly Connected Components\|Convert To Sparse Grid\|Minimum Spanning Tree\|Compress Coordinates\|Connected Components\|Convert To Adjacency\|Convert To Integers\|Solve Linear System\|Convert To Entries\|Convert To Floats\|Convert To Edges\|Convert To Graph\|Extract Integers\|Topological Sort\|Convert To Grid\|Convert To Rows\|Convert To Map\|Convert To Set\|Count Matching\|Filter Entries\|Largest Clique\|Ragged Columns\|Sliding Reduce\|Sum Each Group\|Accumulate Up\|Evolve Counts\|Match Pattern\|Shortest Path\|Combinations\|Fast Forward\|Longest Path\|Map Elements\|Merge Ranges\|Permutations\|Polygon Area\|Select Top K\|Split Fields\|Binding Vow\|Count Cells\|Extrapolate\|Map Weights\|Minimum Cut\|Read Source\|Rotate Grid\|Sort Nested\|Difference\|Drop While\|Find Cells\|Find Cycle\|Find Index\|Flood Fill\|Map Values\|Product By\|Split Each\|Take While\|All Pairs\|Enumerate\|Flip Grid\|Intersect\|Map Cells\|Map Nodes\|Partition\|Quicksort\|Take Item\|Transpose\|Count By\|Dijkstra\|Group By\|Map Each\|Map Keys\|Pad Grid\|Combine\|Explore\|Flatten\|Iterate\|Product\|Reverse\|Sort By\|Subgrid\|Subsets\|Equals\|Filter\|Max By\|Min By\|Reduce\|Sum By\|Switch\|Unfold\|Unique\|Values\|Window\|Apply\|Chunk\|Count\|Holds\|Pairs\|Range\|Split\|Union\|Emit\|Find\|Fold\|Join\|Root\|Scan\|Sort\|All\|Any\|BFS\|Max\|Min\|Sum\|Zip\)\>/

" The prelude's Shikigami. A Shikigami is called by its bare name, so these
" read like primitives at a call site and are coloured as the operations they
" are. Generated with the lists above.
syn match domainShikigami /\<\%(Digit Grid\|Top K Sum\|Blocks\|Lines\|Ints\)\>/

" The standard source and sink targets: `Cursed Energy: stdin`, `Reveal: stdout`.
syn keyword domainTarget stdin stdout

" Simple Domain loop drivers, and operation connector words.
syn match domainLoop /\<\%(Iterate Until Fixed Point\|Repeat\|While\)\>/
syn keyword domainPreposition by from to with into of

" The expression layer.
syn match domainArrow /->/
syn match domainOperator /<=\|>=\|!=\|[-+*/%=<>]/

" `name := value`: the one expression that writes rather than computes. The
" name it writes is coloured as the target it is, and `:=` gets its own group
" rather than riding along with the arithmetic — reading a lambda means knowing
" at a glance which of its clauses change something.
syn match domainWalrusName /\<[A-Za-z_][A-Za-z0-9_]*\ze\s*:=/
syn match domainWalrus /:=/

syn keyword domainLogical and or not if then else also
syn match domainNumber /\<\d\+\>/

" Builtin functions, only in call position (lowercase, so they never collide
" with the Title Case operation words above).
syn match domainBuiltin /\<\%(countneighbors4\|countneighbors8\|neighborvals4\|neighborvals8\|mergegraphs\|occurrences\|cellpoints\|difference\|emptygraph\|fromdigits\|neighbors4\|neighbors8\|nestedflat\|startswith\|trimprefix\|trimsuffix\|undirected\|chebyshev\|emptylist\|enumerate\|factorial\|flipedges\|intersect\|manhattan\|mapranges\|neighbors\|nestedcmp\|reachable\|transpose\|weightsum\|contains\|divisors\|emptymap\|emptyset\|endswith\|frombase\|hascycle\|inbounds\|indegree\|padright\|popcount\|solve2x2\|subgraph\|textjoin\|weightof\|weightor\|withchar\|addedge\|addnode\|around4\|around8\|bandall\|bxorall\|countof\|deledge\|delnode\|edgesof\|entries\|flatten\|frombin\|fromhex\|hasedge\|indexof\|isalpha\|isdigit\|islower\|isprime\|isupper\|nearby4\|nearby8\|padleft\|product\|randomf\|repeats\|replace\|reverse\|taxicab\|testbit\|tofloat\|windows\|beside\|borall\|charat\|choose\|concat\|degree\|digits\|divmod\|haskey\|insert\|leaves\|length\|margin\|maxcol\|maxrow\|mincol\|minrow\|modinv\|modpow\|pscale\|random\|record\|repeat\|sparse\|sqdist\|tobase\|tojson\|tolist\|totext\|unique\|values\|weight\|align\|atan2\|blank\|cells\|chars\|chunk\|clamp\|dirs4\|dirs8\|edges\|first\|floor\|getor\|graph\|hypot\|isqrt\|log10\|lower\|nodes\|pluck\|point\|range\|roots\|round\|setat\|slice\|split\|stack\|tobin\|tohex\|toint\|tomap\|toset\|trunc\|tuple\|union\|upper\|words\|band\|bnot\|bxor\|ceil\|cols\|draw\|drop\|fill\|item\|keys\|last\|list\|log2\|padd\|pcol\|pick\|prow\|psub\|root\|rotl\|rotr\|rows\|sign\|size\|sort\|sqrt\|take\|text\|trim\|with\|abs\|and\|bor\|box\|chr\|col\|cos\|crt\|del\|exp\|fit\|gcd\|get\|has\|lcm\|log\|max\|md5\|min\|mod\|not\|ord\|pow\|put\|row\|set\|shl\|shr\|sin\|sum\|tan\|xor\|zip\|at\|or\)\ze\s*(/

" Mode: values, order modifiers, and value-kind type names.
syn match domainMode /\%(Mode:\s*\)\@<=\%(One\|Each\|Try\|Scan\|Filter\|Count\|First\|Map\)\>/
syn keyword domainOrder Ascending Descending
syn keyword domainType Int Text Float Bool List Tuple Record Map Set Grid Sparse Graph View

hi def link domainComment  Comment
hi def link domainString   String
hi def link domainEscape   SpecialChar
hi def link domainHole     Special
hi def link domainKeyword     Statement
hi def link domainPrimitive   Function
hi def link domainShikigami   Function
hi def link domainTarget      Constant
hi def link domainLoop        Repeat
hi def link domainPreposition Keyword
hi def link domainArgKey      Identifier
hi def link domainBind        Statement
hi def link domainBindName    Identifier
hi def link domainBindPrep    Statement
hi def link domainGlobalName  Define
hi def link domainGlobalPrep  Statement
hi def link domainDeclName    Define
hi def link domainLineage     Keyword
hi def link domainTraitName   Define
hi def link domainDeclPrep    Statement
hi def link domainWalrusName  Identifier
hi def link domainWalrus      Operator
hi def link domainArrow       Operator
hi def link domainOperator    Operator
hi def link domainLogical     Keyword
hi def link domainNumber      Number
hi def link domainBuiltin     Function
hi def link domainMode        Constant
hi def link domainOrder       Constant
hi def link domainType        Type
hi def link domainForeign     Normal
hi def link domainForeignHead Statement

let b:current_syntax = "domain"
