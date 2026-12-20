# Demo: --output - JSON and YAML for scripts and agents
Require treemand

Source demos/subcmds/_settings.tape

Hide
Type "clear"
Enter
Type "treemand --output=json --depth=1 git | head -14"
Enter
Sleep 3s
Show
Sleep 3s

Type "treemand --output=json --depth=1 git | jq -c '[.children[].name][:8]'"
Enter
Sleep 3s
Type "treemand --output=yaml --depth=1 git | head -8"
Enter
Sleep 3s
