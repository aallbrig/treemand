# Demo: treemand config - view, change and validate settings
Require treemand

Source demos/subcmds/_settings.tape

Hide
Type "clear"
Enter
Type "treemand config view | head -8"
Enter
Sleep 1.5s
Show
Sleep 2s

Type "treemand config set icons ascii"
Enter
Sleep 2s
Type "treemand config validate"
Enter
Sleep 2s
Type "treemand --depth=1 git | head -6"
Enter
Sleep 4s
