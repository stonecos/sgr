// Package sgr providers formatters to write ANSI escape sequences that can
// format and colorize text.
//
// The exact appearance of text, and whether or not various characteristics are
// even supported, will depend on the terminal capabilities.  In particular,
// writing to a regular file will suppress all ANSI escapes sequences.
//
// This package does not attempt to recreate all of the formatting options
// provided by the package fmt.  In simple cases, you might be able to use
// the width and precision specifiers when printing a formatted object.  For
// more complicated cases, this will lead to an error.
//
// Package sgr will default to no-color when there is doubt about whether or
// or not the output stream can support ANSI sequences.
package sgr
