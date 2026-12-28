// Package fakecli installs the shell scripts tests use as stand-in CLIs.
//
// On Unix a script is simply an executable file. Windows can start neither a
// shebang script nor a file without an extension, so there the script gets a
// small launcher (package shim) that runs it with the sh of Git for Windows.
package fakecli

import "strings"

const shebang = "#!/bin/sh\n"

// Script returns body as a shell script, adding the shebang if it has none.
func Script(body string) string {
	if strings.HasPrefix(body, "#!") {
		return body
	}
	return shebang + body
}
