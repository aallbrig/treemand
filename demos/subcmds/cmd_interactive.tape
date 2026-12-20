# Demo: treemand -i - the interactive TUI
Require treemand

Source demos/subcmds/_settings.tape

# The first frame already shows the explorer.
Hide
Type "treemand git > /dev/null"
Enter
Sleep 3s
Type "clear"
Enter
Type "treemand -i git"
Enter
Sleep 3s
Show

Sleep 1s
Down
Sleep 400ms
Down
Sleep 400ms
Down
Sleep 400ms
Right
Sleep 1s
Right
Sleep 800ms
Enter
Sleep 1s
Type "f"
Sleep 2s
Down
Sleep 300ms
Down
Sleep 300ms
Enter
Sleep 1s
Escape
Sleep 1s
Type "T"
Sleep 1.5s
Type "T"
Sleep 1.5s
Type "?"
Sleep 2s
Escape
Sleep 800ms
Type "q"
Sleep 500ms
