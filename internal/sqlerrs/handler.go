package sqlerrs

import (
	"database/sql"
	"errors"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/xinlonghe2512/codec-lens/internal/errs"
)

// HandleError converts SQLite errors into application errors.
func HandleError(err error) error {
	if err == nil {
		return nil
	}

	// Preserve existing application errors.
	if _, ok := errors.AsType[*errs.HTTPError](err); ok {
		return err
	}

	// Handle missing records.
	if errors.Is(err, sql.ErrNoRows) {
		return errs.NewNotFoundError(
			"Resource not found",
			false,
			nil,
		)
	}

	// Handle SQLite-specific errors.
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		return handleSQLiteError(sqliteErr)
	}

	return errs.NewInternalServerError()
}

// handleSQLiteError converts SQLite errors into application errors.
func handleSQLiteError(err *sqlite.Error) error {
	switch err.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE,
		sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:

		return errs.NewBadRequestError(
			"A record with this identifier already exists",
			true,
			nil,
			nil,
			nil,
		)

	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return errs.NewBadRequestError(
			"The referenced record does not exist",
			false,
			nil,
			nil,
			nil,
		)

	case sqlite3.SQLITE_CONSTRAINT_NOTNULL:
		return errs.NewBadRequestError(
			"A required field is missing",
			true,
			nil,
			nil,
			nil,
		)

	case sqlite3.SQLITE_CONSTRAINT_CHECK:
		return errs.NewBadRequestError(
			"One or more values do not meet required conditions",
			true,
			nil,
			nil,
			nil,
		)

	default:
		return errs.NewInternalServerError()
	}
}

// ErrCode reports the normalized database error code.
func ErrCode(err error) Code {
	if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
		return mapSQLiteCode(sqliteErr.Code())
	}

	return Other
}

// mapSQLiteCode maps SQLite extended result codes to normalized codes.
func mapSQLiteCode(code int) Code {
	switch code {
	case sqlite3.SQLITE_CONSTRAINT_NOTNULL:
		return NotNullViolation

	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return ForeignKeyViolation

	case sqlite3.SQLITE_CONSTRAINT_UNIQUE,
		sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return UniqueViolation

	case sqlite3.SQLITE_CONSTRAINT_CHECK:
		return CheckViolation

	default:
		return Other
	}
}
