package clause

// Select select attrs when querying, updating, creating
type Select struct {
	Distinct   bool
	Columns    []Column
	Expression Expression
}

func (s Select) Name() string {
	return "SELECT"
}

func (s Select) Build(builder Builder) {
	if len(s.Columns) > 0 {
		if s.Distinct {
			builder.WriteString("DISTINCT ")
		}

		for idx, column := range s.Columns {
			if idx > 0 {
				builder.WriteByte(',')
			}
			builder.WriteQuoted(column)
		}
	} else {
		builder.WriteByte('*')
	}
}

func (s Select) MergeClause(clause *Clause) {
	if clause.Expression != nil {
		if existingSelect, ok := clause.Expression.(Select); ok {
			// Merge with existing Select
			if s.Distinct {
				existingSelect.Distinct = true
			}
			existingSelect.Columns = append(existingSelect.Columns, s.Columns...)
			if s.Expression != nil {
				existingSelect.Expression = s.Expression
			}
			clause.Expression = existingSelect
			return
		}
	}
	// No existing Select clause, set this one
	clause.Expression = s
}

// CommaExpression represents a group of expressions separated by commas.
type CommaExpression struct {
	Exprs []Expression
}

func (comma CommaExpression) Build(builder Builder) {
	for idx, expr := range comma.Exprs {
		if idx > 0 {
			_, _ = builder.WriteString(", ")
		}
		expr.Build(builder)
	}
}
