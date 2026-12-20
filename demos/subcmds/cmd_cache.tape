# Demo: treemand cache - list and clear cached discovery results
Require treemand

Source demos/subcmds/_settings.tape

Hide
Type "clear"
Enter
Type "treemand --depth=1 git > /dev/null && treemand --depth=1 go > /dev/null"
Enter
Sleep 4s
Type "clear"
Enter
Type "treemand cache list"
Enter
Sleep 1s
Show
Sleep 2s

Type "treemand cache clear go"
Enter
Sleep 2s
Type "treemand cache list"
Enter
Sleep 3s
