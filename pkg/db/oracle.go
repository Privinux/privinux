//go:build oracle

// Experimental, NOT functional Oracle support. Only compiled with `-tags oracle`.
// Known problems (see docs/PROJECT_STATUS.md): OpenOracle wraps the go-ora connection in the
// Postgres dialector (generates Postgres SQL) and the custom dialector below has bugs in
// BindVar/VARCHAR2 sizing. The default build uses PostgreSQL only.
package db

import (
	"database/sql"
	"strings"

	_ "github.com/sijms/go-ora/v2" // Oracle driver for database/sql
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// oracleDialector implements gorm.Dialector for Oracle via go-ora
type oracleDialector struct {
	dsn string
}

func NewOracleDialector(dsn string) gorm.Dialector {
	return &oracleDialector{dsn: dsn}
}

func (d *oracleDialector) Name() string { return "oracle" }

func (d *oracleDialector) Initialize(db *gorm.DB) error {
	return nil
}

func (d *oracleDialector) Migrator(db *gorm.DB) gorm.Migrator {
	return db.Migrator()
}

func (d *oracleDialector) DataTypeOf(field *schema.Field) string {
	switch field.DataType {
	case schema.Bool:
		return "NUMBER(1)"
	case schema.Int, schema.Uint:
		return "NUMBER(38)"
	case schema.Float:
		return "BINARY_DOUBLE"
	case schema.String:
		if field.Size > 0 && field.Size <= 4000 {
			return "VARCHAR2(" + string(rune('0'+field.Size%10)) + ")"
		}
		return "CLOB"
	case schema.Time:
		return "TIMESTAMP WITH TIME ZONE"
	case schema.Bytes:
		return "BLOB"
	default:
		return "VARCHAR2(4000)"
	}
}

func (d *oracleDialector) DefaultValueOf(field *schema.Field) clause.Expression {
	return clause.Expr{SQL: ""}
}

func (d *oracleDialector) BindVar(i int) string { return ":" + string(rune('0'+i%10)) }

func (d *oracleDialector) BindVarTo(writer clause.Writer, stmt *gorm.Statement, v interface{}) {
	writer.WriteString(d.BindVar(len(stmt.Vars)))
}

func (d *oracleDialector) QuoteTo(buf clause.Writer, str string) {
	buf.WriteByte('"')
	buf.WriteString(str)
	buf.WriteByte('"')
}

func (d *oracleDialector) Explain(sql string, vars ...interface{}) string {
	return "EXPLAIN PLAN FOR " + sql
}

// OpenOracle opens a *sql.DB with go-ora and wraps it for GORM
func OpenOracle(dsn string) (gorm.Dialector, *sql.DB, error) {
	sqlDB, err := sql.Open("oracle", dsn)
	if err != nil {
		return nil, nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, nil, err
	}
	dialector := postgres.New(postgres.Config{
		Conn: sqlDB,
	})
	return dialector, sqlDB, nil
}

func isOracleDSN(dsn string) bool {
	return strings.HasPrefix(dsn, "oracle://") || strings.HasPrefix(dsn, "oracle+")
}

func openOracleDialector(dsn string) (gorm.Dialector, error) {
	d, _, err := OpenOracle(dsn)
	return d, err
}
