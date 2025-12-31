package errors

import (
	"fmt"
	"strings"
)

// FormatUserError formats an error for display to the user
func FormatUserError(err error) string {
	if err == nil {
		return ""
	}

	// Check if it's a FillerError
	if fillerErr, ok := err.(*FillerError); ok {
		return formatFillerError(fillerErr)
	}

	// Fallback to standard error string
	return fmt.Sprintf("Error: %v", err)
}

// formatFillerError formats a FillerError with context
func formatFillerError(err *FillerError) string {
	var sb strings.Builder

	// Error header with type
	sb.WriteString(fmt.Sprintf("Error [%s]: %s\n", err.Type, err.Message))

	// Add context if available
	if len(err.Context) > 0 {
		sb.WriteString("\nDetails:\n")

		// Special handling for "hint"
		if hint, ok := err.Context["hint"]; ok {
			sb.WriteString(fmt.Sprintf("  💡 Hint: %v\n", hint))
		}

		// Show other context
		for key, value := range err.Context {
			if key != "hint" {
				sb.WriteString(fmt.Sprintf("  • %s: %v\n", key, value))
			}
		}
	}

	// Add underlying cause if available
	if err.Cause != nil {
		sb.WriteString(fmt.Sprintf("\nCause: %v\n", err.Cause))
	}

	// Add suggestions based on error type
	suggestion := getSuggestion(err)
	if suggestion != "" {
		sb.WriteString(fmt.Sprintf("\n%s\n", suggestion))
	}

	return sb.String()
}

// getSuggestion provides helpful suggestions based on error type
func getSuggestion(err *FillerError) string {
	switch err.Type {
	case ErrorTypeConnection:
		return "Suggestions:\n" +
			"  • Check that your database is running\n" +
			"  • Verify the DSN connection string is correct\n" +
			"  • Ensure network connectivity to the database host\n" +
			"  • Check database credentials (username/password)"

	case ErrorTypeSchema:
		return "Suggestions:\n" +
			"  • Check for circular foreign key dependencies\n" +
			"  • Verify the database schema is valid\n" +
			"  • Try running 'go-sql-filler generate' again"

	case ErrorTypeConstraint:
		return "Suggestions:\n" +
			"  • Increase the number of unique retries (--unique-retries flag)\n" +
			"  • Reduce the row count if hitting unique constraints\n" +
			"  • Ensure parent tables have sufficient data for foreign keys\n" +
			"  • Consider making nullable columns if appropriate"

	case ErrorTypeValidation:
		return "Suggestions:\n" +
			"  • Check command-line arguments and flags\n" +
			"  • Verify configuration file format\n" +
			"  • Review the error details above for specific issues"

	case ErrorTypeFileSystem:
		return "Suggestions:\n" +
			"  • Check file/directory permissions\n" +
			"  • Verify the path exists and is accessible\n" +
			"  • Ensure sufficient disk space"

	case ErrorTypeConfiguration:
		return "Suggestions:\n" +
			"  • Review your configuration file syntax\n" +
			"  • Check that all required fields are present\n" +
			"  • Refer to the documentation for configuration examples"

	case ErrorTypeGeneration:
		return "Suggestions:\n" +
			"  • Check generator configurations in generated files\n" +
			"  • Verify data constraints are satisfiable\n" +
			"  • Reduce batch size if encountering memory issues"

	case ErrorTypeTransaction:
		return "Suggestions:\n" +
			"  • Try running without --transaction flag\n" +
			"  • Check database transaction isolation settings\n" +
			"  • Verify database has sufficient resources"

	default:
		return ""
	}
}

// PrintError prints a formatted error to the user
func PrintError(err error) {
	if err == nil {
		return
	}
	fmt.Println(FormatUserError(err))
}
