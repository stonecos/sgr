// Package termimage providers a function that can be used to print low
// resolution images on the terminal.  The exact method of presentation
// will depend on the image type and the terminal's capabilities.
//
// An image's width in pixels must not exceed the width of the terminal, or
// the function will fail.  If the writer is not connected to a terminal, or
// if the width of the terminal cannot be determined, then the width will
// default to 255 characters.
package termimage
