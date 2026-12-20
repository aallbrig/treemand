# Home page demo: an interactive session, as the home page's caption says.
# Recorded by scripts/demos/record.sh (task demos), which sets the output.
Require treemand

Set Shell bash
Set FontSize 16
Set Width 1000
Set Height 600
Set Theme "Dracula"
Set TypingSpeed 60ms
Set Padding 20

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

Sleep 1.5s
Down
Sleep 400ms
Down
Sleep 400ms
Down
Sleep 400ms
Right
Sleep 1.2s
Down
Sleep 400ms
Down
Sleep 1.2s

# Fuzzy search
Type "/"
Sleep 500ms
Type "rebase"
Sleep 1.5s
Enter
Sleep 1.5s

# Help overlay
Type "?"
Sleep 2.5s
Escape
Sleep 1s
Type "q"
Sleep 500ms
