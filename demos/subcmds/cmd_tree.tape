# Demo: treemand <cli> - tree output, styles and filters
Require treemand

Source demos/subcmds/_settings.tape

Hide
Type "clear"
Enter
Type "treemand --depth=1 --commands-only git | head -16"
Enter
Sleep 3s
Show
Sleep 3s

Type "treemand --tree-style=graph --depth=1 --commands-only git | head -12"
Enter
Sleep 3s
Type "treemand --filter=remote --depth=2 git"
Enter
Sleep 4s
