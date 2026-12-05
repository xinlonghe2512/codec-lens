package sqlerrs

// Code describes a specific type of database error.
type Code string

const (
	// Other represents an unclassified database error.
	Other Code = "other"

	// NotNullViolation represents a NOT NULL constraint violation.
	NotNullViolation Code = "not_null_violation"

	// ForeignKeyViolation represents a foreign key constraint violation.
	ForeignKeyViolation Code = "foreign_key_violation"

	// UniqueViolation represents a unique constraint violation.
	UniqueViolation Code = "unique_violation"

	// CheckViolation represents a CHECK constraint violation.
	CheckViolation Code = "check_violation"
)

// Error represents a normalized database error.
type Error struct {
	// Code identifies the general classification of the error.
	Code Code

	// DriverCode contains the database driver's specific error code.
	DriverCode int

	// Message contains the original database error message.
	Message string

	// driverErr contains the underlying database driver error.
	driverErr error
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	return e.Message
}

// Unwrap returns the underlying database driver error.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.driverErr
}
