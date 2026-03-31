package search

import (
	"strings"

	"job-search/internal/models"

	"gorm.io/gorm"
)

func tokenizeQuery(query string) []string {
	var tokens []string
	var b strings.Builder
	inQuotes := false
	quoteChar := byte(0)

	flush := func() {
		if b.Len() == 0 {
			return
		}
		s := strings.TrimSpace(b.String())
		if s == "" {
			b.Reset()
			return
		}
		u := strings.ToUpper(s)
		if u == "AND" || u == "OR" || u == "NOT" || s == "(" || s == ")" {
			tokens = append(tokens, u)
		} else {
			tokens = append(tokens, s)
		}
		b.Reset()
	}

	q := query
	for i := 0; i < len(q); i++ {
		c := q[i]
		if inQuotes {
			if c == quoteChar {
				inQuotes = false
				continue
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case '"', '\'':
			inQuotes = true
			quoteChar = c
		case '(', ')':
			flush()
			tokens = append(tokens, string(c))
		case ' ', '\t', '\n', '\r':
			flush()
		default:
			b.WriteByte(c)
		}
	}
	flush()
	return tokens
}

func normalizeTokens(tokens []string) []string {
	var out []string
	lastKey := ""
	prev := ""

	experienceTerms := map[string]bool{
		"intern": true, "associate": true, "junior": true, "senior": true, "staff": true, "principal": true, "distinguished": true, "fellow": true, "lead": true, "chief": true,
	}

	isOperator := func(t string) bool {
		return t == "AND" || t == "OR" || t == "NOT"
	}

	for _, t := range tokens {
		if t == "(" || t == ")" || isOperator(t) {
			out = append(out, t)
			prev = t
			continue
		}

		key := ""
		value := t
		if i := strings.Index(t, ":"); i > 0 {
			key = strings.ToLower(strings.TrimSpace(t[:i]))
			value = strings.TrimSpace(t[i+1:])
			lastKey = key
		} else {
			trim := strings.TrimPrefix(t, "-")
			lower := strings.ToLower(trim)
			if experienceTerms[lower] || strings.Contains(lower, "engineer") || lower == "software" {
				key = "experience"
			} else if lastKey != "" && prev != "OR" {
				key = lastKey
			} else {
				key = "title"
			}
		}

		operand := t
		if key != "" {
			neg := false
			val := value
			if strings.HasPrefix(val, "-") {
				neg = true
				val = strings.TrimPrefix(val, "-")
			}
			operand = key + ":" + val
			if neg {
				operand = "-" + operand
			}
		}

		if prev != "" && prev != "(" && prev != "AND" && prev != "OR" && prev != "NOT" {
			out = append(out, "AND")
		}

		out = append(out, operand)
		prev = operand
	}

	var withParens []string
	for i := 0; i < len(out); i++ {
		withParens = append(withParens, out[i])
		if i < len(out)-1 {
			if (out[i] == ")" && out[i+1] == "(") || (out[i] == ")" && !isOperator(out[i+1]) && out[i+1] != ")") || (!isOperator(out[i]) && out[i] != "(" && out[i+1] == "(") {
				withParens = append(withParens, "AND")
			}
		}
	}
	return withParens
}

func toRPN(tokens []string) []string {
	precedence := map[string]int{"NOT": 3, "AND": 2, "OR": 1}
	var output []string
	var stack []string
	for _, t := range tokens {
		switch t {
		case "AND", "OR", "NOT":
			for len(stack) > 0 {
				top := stack[len(stack)-1]
				if top == "(" {
					break
				}
				if precedence[top] >= precedence[t] {
					output = append(output, top)
					stack = stack[:len(stack)-1]
				} else {
					break
				}
			}
			stack = append(stack, t)
		case "(":
			stack = append(stack, t)
		case ")":
			for len(stack) > 0 && stack[len(stack)-1] != "(" {
				output = append(output, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			if len(stack) > 0 && stack[len(stack)-1] == "(" {
				stack = stack[:len(stack)-1]
			}
		default:
			output = append(output, t)
		}
	}
	for i := len(stack) - 1; i >= 0; i-- {
		output = append(output, stack[i])
	}
	return output
}

func buildSQLFromRPN(rpn []string) (string, []interface{}) {
	termClause := func(term string) (string, []interface{}) {
		negated := false
		if strings.HasPrefix(term, "-") {
			negated = true
			term = strings.TrimPrefix(term, "-")
		}
		alts := strings.Split(term, "||")
		var parts []string
		var args []interface{}
		baseKey := ""
		for idxAlt, alt := range alts {
			alt = strings.TrimSpace(alt)
			key := ""
			value := alt
			if i := strings.Index(alt, ":"); i > 0 {
				key = strings.ToLower(strings.TrimSpace(alt[:i]))
				value = strings.TrimSpace(alt[i+1:])
				baseKey = key
			} else if idxAlt > 0 && baseKey != "" {
				key = baseKey
				value = alt
			}
			if len(value) >= 2 {
				if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
					value = value[1 : len(value)-1]
				}
			}
			like := "%" + value + "%"
			clause := "(title LIKE ? OR description LIKE ? OR location LIKE ? OR source LIKE ? OR company LIKE ? OR tags LIKE ?)"
			cargs := []interface{}{like, like, like, like, like, like}
			switch key {
			case "title":
				clause = "(title LIKE ?)"
				cargs = []interface{}{like}
			case "experience":
				labels := mapExperienceQueryValues(value)
				if len(labels) > 0 {
					placeholders := make([]string, 0, len(labels))
					var inArgs []interface{}
					for _, lab := range labels {
						placeholders = append(placeholders, "LOWER(experience) = ?")
						inArgs = append(inArgs, strings.ToLower(lab))
					}
					clause = "(" + strings.Join(placeholders, " OR ") + ")"
					cargs = inArgs
				} else {
					clause = "(LOWER(experience) LIKE ?)"
					cargs = []interface{}{"%" + strings.ToLower(value) + "%"}
				}
			case "company":
				clause = "(LOWER(company) LIKE ?)"
				cargs = []interface{}{"%" + strings.ToLower(value) + "%"}
			case "source":
				clause = "(LOWER(source) LIKE ?)"
				cargs = []interface{}{"%" + strings.ToLower(value) + "%"}
			case "location":
				clause = "(LOWER(location) LIKE ?)"
				cargs = []interface{}{"%" + strings.ToLower(value) + "%"}
			case "tags":
				clause = "(LOWER(tags) LIKE ?)"
				cargs = []interface{}{"%" + strings.ToLower(value) + "%"}
			}
			lv := strings.ToLower(value)
			if lv == "agency" || lv == "recruiting" || lv == "staffing" {
				clause = "(LOWER(description) LIKE ? OR LOWER(company) LIKE ?)"
				cargs = []interface{}{"%" + lv + "%", "%" + lv + "%"}
			}
			parts = append(parts, "("+clause+")")
			args = append(args, cargs...)
		}
		expr := strings.Join(parts, " OR ")
		if negated {
			expr = "NOT (" + expr + ")"
		}
		return expr, args
	}

	type node struct {
		clause string
		args   []interface{}
	}
	var stack []node
	for _, t := range rpn {
		switch t {
		case "AND", "OR":
			if len(stack) < 2 {
				return "", nil
			}
			b := stack[len(stack)-1]
			a := stack[len(stack)-2]
			stack = stack[:len(stack)-2]
			joined := "(" + a.clause + ") " + t + " (" + b.clause + ")"
			stack = append(stack, node{joined, append(a.args, b.args...)})
		case "NOT":
			if len(stack) < 1 {
				return "", nil
			}
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, node{"NOT (" + a.clause + ")", a.args})
		default:
			c, a := termClause(t)
			stack = append(stack, node{c, a})
		}
	}
	if len(stack) != 1 {
		return "", nil
	}
	return stack[0].clause, stack[0].args
}

func SearchJobsBoolean(db *gorm.DB, query string) []models.Job {
	var jobs []models.Job
	q := strings.TrimSpace(query)
	if q == "" {
		db.Order(ExperienceOrderClause).Order("created_at DESC").Limit(200).Find(&jobs)
		return jobs
	}

	tokens := tokenizeQuery(q)
	tokens = normalizeTokens(tokens)

	hasExperienceFilter := false
	for _, t := range tokens {
		st := strings.TrimPrefix(t, "-")
		if strings.HasPrefix(strings.ToLower(st), "experience:") {
			hasExperienceFilter = true
			break
		}
	}

	rpn := toRPN(tokens)
	clause, args := buildSQLFromRPN(rpn)
	if clause == "" {
		var terms []string
		for _, t := range tokens {
			if t != "AND" && t != "OR" && t != "NOT" && t != "(" && t != ")" {
				terms = append(terms, t)
			}
		}
		var whereParts []string
		var whereArgs []interface{}
		for _, term := range terms {
			wc, wa := buildSQLFromRPN([]string{term})
			if wc != "" {
				whereParts = append(whereParts, wc)
				whereArgs = append(whereArgs, wa...)
			}
		}
		if len(whereParts) == 0 {
			qdb := db.Order(ExperienceOrderClause).Order("created_at DESC")
			if hasExperienceFilter {
				qdb = qdb.Where("TRIM(experience) <> ''")
			}
			qdb.Find(&jobs)
			return jobs
		}
		clause = strings.Join(whereParts, " AND ")
		args = whereArgs
	}

	qdb := db.Where(clause, args...).Order(ExperienceOrderClause).Order("created_at DESC")
	if hasExperienceFilter {
		qdb = qdb.Where("TRIM(experience) <> ''")
	}
	qdb.Find(&jobs)
	return jobs
}
