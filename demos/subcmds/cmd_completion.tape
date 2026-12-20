# Demo: treemand completion - Tab completion for treemand's own commands
Require treemand
Require zsh

Source demos/subcmds/_settings.tape
Set Shell zsh

Hide
Type `autoload -U compinit && compinit -u && source <(treemand completion zsh)`
Enter
Type "clear"
Enter
Type "treemand completion zsh | head -4"
Enter
Sleep 1.5s
Show
Sleep 2s

Type "treemand con"
Sleep 500ms
Tab
Sleep 1.2s
Type " "
Tab
Sleep 3s
Ctrl+C
Type "treemand cache "
Sleep 500ms
Tab
Sleep 3s
Ctrl+C
Sleep 500ms
