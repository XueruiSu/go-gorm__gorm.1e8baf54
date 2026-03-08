package clause

// Limit limit clause
type Limit struct {
	Limit  *int
	Offset int
}

// Name where clause name
func (limit Limit) Name() string {
	return "LIMIT"
}

// Build build where clause
func (limit Limit) Build(builder Builder) {
	if limit.Limit != nil && *limit.Limit >= 0 {
		builder.WriteString("LIMIT ")
		builder.AddVar(builder, *limit.Limit)
	}
	if limit.Offset > 0 {
		if limit.Limit != nil && *limit.Limit >= 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString("OFFSET ")
		builder.AddVar(builder, limit.Offset)
	}
}

// MergeClause merge order by clauses
func (limit Limit) MergeClause(clause *Clause) {
	if clause.Expression == nil {
		clause.Expression = limit
	} else {
		if existingLimit, ok := clause.Expression.(Limit); ok {
			// Merge the limit value - use new if provided, otherwise keep existing
			if limit.Limit != nil {
				existingLimit.Limit = limit.Limit
			}
			// Merge the offset value - use new if provided, otherwise keep existing
			if limit.Offset > 0 {
				existingLimit.Offset = limit.Offset
			}
			clause.Expression = existingLimit
		} else {
			clause.Expression = limit
		}
	}
}
