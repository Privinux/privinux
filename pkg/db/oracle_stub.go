//go:build !oracle

package db

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

func isOracleDSN(dsn string) bool {
	return strings.HasPrefix(dsn, "oracle://") || strings.HasPrefix(dsn, "oracle+")
}

func openOracleDialector(dsn string) (gorm.Dialector, error) {
	return nil, errors.New("Oracle support is not compiled in (experimental; build with -tags oracle)")
}
