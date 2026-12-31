package jet

import (
	"github.com/go-jet/jet/v2/postgres"
)

// Helper functions for Jet SQL integration
// These functions provide convenient wrappers around Jet SQL expressions

// operand turns a value into a query parameter. The parameter has no explicit
// type, so PostgreSQL infers it from the column it is compared with. Jet
// expressions, such as another column, are used as they are.
func operand(value interface{}) postgres.Expression {
	if expr, ok := value.(postgres.Expression); ok {
		return expr
	}
	return postgres.Raw("#value", postgres.RawArgs{"#value": value})
}

func operands(values []interface{}) []postgres.Expression {
	exprs := make([]postgres.Expression, len(values))
	for i, v := range values {
		exprs[i] = operand(v)
	}
	return exprs
}

func compare(column postgres.Column, operator string, value interface{}) postgres.BoolExpression {
	return postgres.BoolExp(postgres.CustomExpression(column, postgres.Token(operator), operand(value)))
}

// Equal creates an equality condition
func Equal(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, "=", value)
}

// NotEqual creates a not-equal condition
func NotEqual(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, "!=", value)
}

// GreaterThan creates a greater-than condition
func GreaterThan(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, ">", value)
}

// GreaterThanOrEqual creates a greater-than-or-equal condition
func GreaterThanOrEqual(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, ">=", value)
}

// LessThan creates a less-than condition
func LessThan(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, "<", value)
}

// LessThanOrEqual creates a less-than-or-equal condition
func LessThanOrEqual(column postgres.Column, value interface{}) postgres.BoolExpression {
	return compare(column, "<=", value)
}

// Like creates a LIKE condition
func Like(column postgres.Column, pattern string) postgres.BoolExpression {
	return compare(column, "LIKE", pattern)
}

// ILike creates an ILIKE condition (case-insensitive)
func ILike(column postgres.Column, pattern string) postgres.BoolExpression {
	return compare(column, "ILIKE", pattern)
}

// In creates an IN condition. It matches nothing when there are no values.
func In(column postgres.Column, values ...interface{}) postgres.BoolExpression {
	if len(values) == 0 {
		return postgres.Bool(false)
	}
	return column.IN(operands(values)...)
}

// NotIn creates a NOT IN condition. It matches everything when there are no values.
func NotIn(column postgres.Column, values ...interface{}) postgres.BoolExpression {
	if len(values) == 0 {
		return postgres.Bool(true)
	}
	return column.NOT_IN(operands(values)...)
}

// IsNull creates an IS NULL condition
func IsNull(column postgres.Column) postgres.BoolExpression {
	return column.IS_NULL()
}

// IsNotNull creates an IS NOT NULL condition
func IsNotNull(column postgres.Column) postgres.BoolExpression {
	return column.IS_NOT_NULL()
}

// Between creates a BETWEEN condition
func Between(column postgres.Column, min, max interface{}) postgres.BoolExpression {
	return postgres.BoolExp(postgres.CustomExpression(
		column, postgres.Token("BETWEEN"), operand(min), postgres.Token("AND"), operand(max),
	))
}

// And combines multiple conditions with AND
func And(conditions ...postgres.BoolExpression) postgres.BoolExpression {
	if len(conditions) == 0 {
		return postgres.Bool(true)
	}
	if len(conditions) == 1 {
		return conditions[0]
	}
	result := conditions[0]
	for i := 1; i < len(conditions); i++ {
		result = result.AND(conditions[i])
	}
	return result
}

// Or combines multiple conditions with OR
func Or(conditions ...postgres.BoolExpression) postgres.BoolExpression {
	if len(conditions) == 0 {
		return postgres.Bool(false)
	}
	if len(conditions) == 1 {
		return conditions[0]
	}
	result := conditions[0]
	for i := 1; i < len(conditions); i++ {
		result = result.OR(conditions[i])
	}
	return result
}

// Not negates a condition
func Not(condition postgres.BoolExpression) postgres.BoolExpression {
	return postgres.NOT(condition)
}

// OrderBy creates an ORDER BY clause
// Returns the column with ASC or DESC applied
func OrderBy(column postgres.Column, ascending bool) postgres.OrderByClause {
	if ascending {
		return column.ASC()
	}
	return column.DESC()
}

// Limit creates a LIMIT clause value
func Limit(count int) int64 {
	return int64(count)
}

// Offset creates an OFFSET clause value
func Offset(count int) int64 {
	return int64(count)
}

// Join creates an INNER JOIN clause
// Returns a join that can be used in FROM clause
func Join(leftTable, rightTable postgres.ReadableTable, condition postgres.BoolExpression) postgres.ReadableTable {
	return leftTable.INNER_JOIN(rightTable, condition)
}

// LeftJoin creates a LEFT JOIN clause
func LeftJoin(leftTable, rightTable postgres.ReadableTable, condition postgres.BoolExpression) postgres.ReadableTable {
	return leftTable.LEFT_JOIN(rightTable, condition)
}

// RightJoin creates a RIGHT JOIN clause
func RightJoin(leftTable, rightTable postgres.ReadableTable, condition postgres.BoolExpression) postgres.ReadableTable {
	return leftTable.RIGHT_JOIN(rightTable, condition)
}

// FullJoin creates a FULL OUTER JOIN clause
func FullJoin(leftTable, rightTable postgres.ReadableTable, condition postgres.BoolExpression) postgres.ReadableTable {
	return leftTable.FULL_JOIN(rightTable, condition)
}

// GroupBy creates a GROUP BY clause
// Returns columns that can be used in GROUP BY
func GroupBy(columns ...postgres.Column) []postgres.Column {
	return columns
}

// Having creates a HAVING clause condition
func Having(condition postgres.BoolExpression) postgres.BoolExpression {
	return condition
}

// Aggregate functions

// Count creates a COUNT expression
func Count(column postgres.Column) postgres.IntegerExpression {
	return postgres.COUNT(column)
}

// CountStar creates a COUNT(*) expression
func CountStar() postgres.IntegerExpression {
	return postgres.COUNT(postgres.STAR)
}

// Sum creates a SUM expression
func Sum(column postgres.Column) postgres.Expression {
	return postgres.SUM(column)
}

// Avg creates an AVG expression
func Avg(column postgres.Column) postgres.NumericExpression {
	return postgres.AVG(column)
}

// Min creates a MIN expression
func Min(column postgres.Column) postgres.Expression {
	return postgres.MIN(column)
}

// Max creates a MAX expression
func Max(column postgres.Column) postgres.Expression {
	return postgres.MAX(column)
}

// Distinct creates a DISTINCT expression
func Distinct(column postgres.Column) postgres.Expression {
	return postgres.DISTINCT(column)
}

// Window functions

// RowNumber creates a ROW_NUMBER() window function. Call OVER on the result.
var RowNumber = postgres.ROW_NUMBER

// Rank creates a RANK() window function. Call OVER on the result.
var Rank = postgres.RANK

// DenseRank creates a DENSE_RANK() window function. Call OVER on the result.
var DenseRank = postgres.DENSE_RANK

// Subquery helpers

// Exists creates an EXISTS subquery
func Exists(stmt postgres.SelectStatement) postgres.BoolExpression {
	return postgres.EXISTS(stmt)
}

// NotExists creates a NOT EXISTS subquery
func NotExists(stmt postgres.SelectStatement) postgres.BoolExpression {
	return postgres.NOT(postgres.EXISTS(stmt))
}

// InSubquery creates an IN subquery condition
func InSubquery(column postgres.Column, stmt postgres.SelectStatement) postgres.BoolExpression {
	return column.IN(stmt)
}

// NotInSubquery creates a NOT IN subquery condition
func NotInSubquery(column postgres.Column, stmt postgres.SelectStatement) postgres.BoolExpression {
	return column.NOT_IN(stmt)
}
