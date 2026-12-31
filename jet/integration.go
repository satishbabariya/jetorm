package jet

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/satishbabariya/jetorm/core"
)

// JetRepository provides Jet SQL integration for repositories
// Note: Jet SQL tables must be generated from your database schema using the Jet generator
type JetRepository[T any, ID comparable] struct {
	repo core.Repository[T, ID]
	db   qrm.DB
	// table is not stored here as it must be passed per query
	// Jet SQL tables are generated from database schema
}

// NewJetRepository creates a new Jet SQL integrated repository
func NewJetRepository[T any, ID comparable](
	repo core.Repository[T, ID],
	db qrm.DB,
) *JetRepository[T, ID] {
	return &JetRepository[T, ID]{
		repo: repo,
		db:   db,
	}
}

// FindByID finds an entity by ID using Jet SQL. It returns core.ErrNotFound if
// there is no such row.
func (jr *JetRepository[T, ID]) FindByID(ctx context.Context, table postgres.Table, idColumn postgres.Column, id ID) (*T, error) {
	return queryOne[T](ctx, jr.db, selectFrom(table, nil).WHERE(Equal(idColumn, id)))
}

// FindAll finds all entities using Jet SQL
func (jr *JetRepository[T, ID]) FindAll(ctx context.Context, table postgres.Table) ([]*T, error) {
	return queryAll[T](ctx, jr.db, selectFrom(table, nil))
}

// FindWithJetQuery finds entities using a Jet SQL query
func (jr *JetRepository[T, ID]) FindWithJetQuery(ctx context.Context, stmt postgres.SelectStatement) ([]*T, error) {
	return queryAll[T](ctx, jr.db, stmt)
}

// FindOneWithJetQuery finds one entity using a Jet SQL query. It returns
// core.ErrNotFound if the query has no rows.
func (jr *JetRepository[T, ID]) FindOneWithJetQuery(ctx context.Context, stmt postgres.SelectStatement) (*T, error) {
	return queryOne[T](ctx, jr.db, stmt)
}

// CountWithJetQuery counts entities using a Jet SQL query
func (jr *JetRepository[T, ID]) CountWithJetQuery(ctx context.Context, table postgres.Table, where postgres.BoolExpression) (int64, error) {
	return count(ctx, jr.db, table, where)
}

// ExecuteJetQuery executes a Jet SQL statement
func (jr *JetRepository[T, ID]) ExecuteJetQuery(ctx context.Context, stmt postgres.Statement) error {
	_, err := stmt.ExecContext(ctx, jr.db)
	return err
}

// QueryBuilder provides Jet SQL query building utilities
// Note: This is a simplified wrapper. For full functionality, use Jet SQL directly
type QueryBuilder struct {
	table postgres.Table
}

// NewQueryBuilder creates a new Jet SQL query builder
func NewQueryBuilder(table postgres.Table) *QueryBuilder {
	return &QueryBuilder{
		table: table,
	}
}

// Select creates a SELECT statement
// columns should be projections (columns or expressions). With no columns it
// selects all of them.
func (qb *QueryBuilder) Select(columns ...postgres.Projection) postgres.SelectStatement {
	return selectFrom(qb.table, columns)
}

// SelectAll creates a SELECT statement for all the table's columns
func (qb *QueryBuilder) SelectAll() postgres.SelectStatement {
	return selectFrom(qb.table, nil)
}

// Insert creates an INSERT statement for the given columns
func (qb *QueryBuilder) Insert(columns ...postgres.Column) postgres.InsertStatement {
	return qb.table.INSERT(postgres.ColumnList(columns))
}

// Update creates an UPDATE statement for the given columns
func (qb *QueryBuilder) Update(columns ...postgres.Column) postgres.UpdateStatement {
	return qb.table.UPDATE(postgres.ColumnList(columns))
}

// Delete creates a DELETE statement
func (qb *QueryBuilder) Delete() postgres.DeleteStatement {
	return qb.table.DELETE()
}

// SpecificationToJet converts a core.Specification to Jet SQL WHERE clause
// This is a placeholder - full implementation would parse the specification tree
func SpecificationToJet[T any](spec core.Specification[T], table postgres.Table) (postgres.BoolExpression, error) {
	if spec == nil {
		return postgres.Bool(true), nil
	}

	// This is a simplified conversion
	// Full implementation would parse the specification tree and convert to Jet expressions
	return postgres.Bool(true), fmt.Errorf("specification conversion not yet implemented")
}

// JetToSpecification converts a Jet SQL WHERE clause to core.Specification
// This is a placeholder - full implementation would convert Jet expressions to specifications
func JetToSpecification[T any](expr postgres.BoolExpression) core.Specification[T] {
	// This would convert Jet expressions to specifications
	// Simplified version
	return nil
}

// JetQueryExecutor provides execution utilities for Jet SQL queries
type JetQueryExecutor struct {
	db qrm.DB
}

// NewJetQueryExecutor creates a new Jet query executor
func NewJetQueryExecutor(db qrm.DB) *JetQueryExecutor {
	return &JetQueryExecutor{
		db: db,
	}
}

// Execute executes a Jet SQL statement
func (jqe *JetQueryExecutor) Execute(ctx context.Context, stmt postgres.Statement) error {
	_, err := stmt.ExecContext(ctx, jqe.db)
	return err
}

// Query executes a SELECT statement and scans results
func (jqe *JetQueryExecutor) Query(ctx context.Context, stmt postgres.SelectStatement, dest interface{}) error {
	return stmt.QueryContext(ctx, jqe.db, dest)
}

// QueryOne executes a SELECT statement and scans one result
func (jqe *JetQueryExecutor) QueryOne(ctx context.Context, stmt postgres.SelectStatement, dest interface{}) error {
	return stmt.QueryContext(ctx, jqe.db, dest)
}

// Count executes a COUNT query
func (jqe *JetQueryExecutor) Count(ctx context.Context, table postgres.Table, where postgres.BoolExpression) (int64, error) {
	return count(ctx, jqe.db, table, where)
}

// Transaction runs fn in a database transaction. It commits if fn returns nil,
// and rolls back if fn returns an error or panics. If the executor already uses
// a *sql.Tx, fn joins that transaction and the caller commits it.
func (jqe *JetQueryExecutor) Transaction(ctx context.Context, fn func(*JetQueryExecutor) error) error {
	if _, ok := jqe.db.(*sql.Tx); ok {
		return fn(jqe)
	}

	beginner, ok := jqe.db.(interface {
		BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	})
	if !ok {
		return fmt.Errorf("jet: %T does not support transactions", jqe.db)
	}
	tx, err := beginner.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // no effect after Commit

	if err := fn(NewJetQueryExecutor(tx)); err != nil {
		return err
	}
	return tx.Commit()
}
