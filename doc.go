// Package sgr providers formatters to write ANSI escape sequences that can
// format and colorize text.
//
// The exact appearance of text, and whether or not various characteristics are
// even supported, will depend on the terminal capabilities.  In particular,
// writing to a regular file will suppress all ANSI escapes sequences.
//
// Package sgr will default to no-color when there is doubt about whether or
// not the output stream can support ANSI sequences.
//
// There are some convenience methods to print common options, such as bold or
// red text.  To get full control over the color and formatting of some text,
// first create a Style, and then use Formatter.Style.
//
// # Printing
//
// Calls to functions and methods in this package do not directly result in any
// io.  To get the colorized text, the return values of certain methods must
// be printed using package fmt.
//
// For methods simply taking a string, such as Formatter.Bold, the returned
// value must be printed using either the verb %v or %s. All of the
// options for %s are supported, including width, precision, and flags.
//
// For methods that take a format string plus arguments, such as Formatter.Boldf,
// the returned value must still be printed using either %v or %s.  However,
// no options are supported.  To control options such as width and precision,
// use the format string passed to Formatter.Boldf
//
// # Environment Variables
//
// Selection of the correct formatter depends on several environment variables.
// Primarily, package sgr checks the value of TERM to see if any color space
// attributes are present.  ANSI compatibility is always assumed, but the color
// depth will be adjusted.  However, if TERM is equal to 'dumb', then all
// formatting will be suppressed.
//
// Some terminals use COLORTERM to advertise 24-bit capability.  If COLORTERM
// is equal to 'truecolor' or '24bit', then the formatter will support a 24-bit
// color depth.
//
// Finally, if the environment variable NO_COLOR is present, no matter its
// value, the color depth will be 1-bit.  This does not disable all formatting,
// so text attributes such as bold and italic are still possible, but all
// colors will be suppressed.
package sgr
