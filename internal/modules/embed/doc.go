// Package embed backs the widget that shows another web page in a frame
// (#990). The server never requests that page; it only serves a small
// document of its own whose Content-Security-Policy allows exactly the
// configured origin.
package embed
