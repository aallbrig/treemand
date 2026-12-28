package e2e

// fakeCLIs are the stand-in tools, keyed by executable name. Each prints the
// help style of a real framework, so the whole path (exec, parse, render) is
// exercised without any real CLI installed.
var fakeCLIs = map[string]string{
	// More first-level commands than a Subcommands section opens by itself,
	// and more flags than a Flags section does.
	"fakewide": `case "$1" in
c[0-9]*) printf 'Run %s\n\nUsage:\n  fakewide %s [flags]\n\nFlags:\n  -h, --help   help for %s\n' "$1" "$1" "$1";;
*) printf 'fakewide has many commands\n\nUsage:\n  fakewide [command]\n\nAvailable Commands:\n'
  for n in 01 02 03 04 05 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30; do printf '  c%s         Run number %s\n' "$n" "$n"; done
  printf '\nFlags:\n  -h, --help   help for fakewide\n'
  for n in a b c d e f; do printf '      --opt-%s   option %s\n' "$n" "$n"; done;;
esac
`,

	// "move" has a few flags with long names; "plain" has no description.
	"fakeshape": `case "$1" in
move) printf 'Usage:\n  fakeshape move\n\nFlags:\n      --overwrite-existing string   when to overwrite\n      --keep-permissions string     which to keep\n      --follow-symlinks string      how to follow\n';;
plain) printf 'Usage:\n  fakeshape plain\n\nFlags:\n      --quiet   say less\n';;
*) printf 'fakeshape shapes rows\n\nUsage:\n  fakeshape [command]\n\nAvailable Commands:\n  move        Move a file\n  plain\n\nFlags:\n  -h, --help   help for fakeshape\n';;
esac
`,

	// Commands whose descriptions name "commit" come before commit itself,
	// as in git.
	"fakerank": `case "$1" in
bisect|commit|diff|log|push) printf 'Usage:\n  fakerank %s [flags]\n\nFlags:\n  -h, --help   help for %s\n' "$1" "$1";;
*) printf 'fakerank keeps history\n\nUsage:\n  fakerank [command]\n\nAvailable Commands:\n  bisect      Find the commit that broke it\n  diff        Show changes between commits\n  log         Show commit logs\n  commit      Record changes\n  push        Update the remote\n\nFlags:\n  -h, --help   help for fakerank\n';;
esac
`,

	// The root answers at once; every subcommand takes $FAKE_DELAY seconds,
	// like a big CLI whose full crawl is slow. Logs to $FAKE_LOG.
	"fakeslow": `[ -n "$FAKE_LOG" ] && echo "$*" >>"$FAKE_LOG"
case "$1" in
alpha|beta)
  sleep "${FAKE_DELAY:-0}"
  if [ "$2" = deep ]; then printf 'deep things\n\nUsage:\n  fakeslow %s deep\n\nFlags:\n  -h, --help   help\n      --deep-flag  very deep\n' "$1"
  else printf '%s things\n\nUsage:\n  fakeslow %s [command]\n\nAvailable Commands:\n  deep        go deeper\n\nFlags:\n  -h, --help   help\n      --%s-flag  only for %s\n' "$1" "$1" "$1" "$1"; fi;;
*) printf 'fakeslow is slow below the root\n\nUsage:\n  fakeslow [command]\n\nAvailable Commands:\n  alpha       first\n  beta        second\n\nFlags:\n  -h, --help   help for fakeslow\n';;
esac
`,

	// The root waits for $FAKE_ROOT_GATE to exist, when set, and "waits" for
	// $FAKE_GATE; "quick" answers at once and "broken" prints nothing.
	"fakestream": `hold() { i=0; while [ -n "$1" ] && [ ! -e "$1" ] && [ $i -lt 90 ]; do sleep 0.05; i=$((i+1)); done; }
case "$1" in
quick) printf 'Answer at once\n\nUsage:\n  fakestream quick [flags]\n\nFlags:\n  -h, --help        help for quick\n      --quick-flag  only for quick\n';;
waits) hold "$FAKE_GATE"; printf 'Answer late\n\nUsage:\n  fakestream waits [flags]\n\nFlags:\n  -h, --help        help for waits\n      --late-flag   only for waits\n';;
broken|help) exit 2;;
*) hold "$FAKE_ROOT_GATE"; printf 'fakestream answers bit by bit\n\nUsage:\n  fakestream [command]\n\nAvailable Commands:\n  quick       Listed as quick\n  waits       Listed as waits\n  broken      Listed as broken\n\nFlags:\n  -h, --help   help for fakestream\n';;
esac
`,

	// Its "sprout" command gains --grown-flag once the file $FAKE_GROWN exists,
	// like a CLI upgraded while the TUI is open.
	"fakegrow": `case "$1" in
sprout) printf 'Sprout things\n\nUsage:\n  fakegrow sprout [flags]\n\nFlags:\n  -h, --help   help for sprout\n      --old-flag     there from the start\n'
  [ -n "$FAKE_GROWN" ] && [ -e "$FAKE_GROWN" ] && printf '      --grown-flag   added by the upgrade\n';;
*) printf 'fakegrow grows things\n\nUsage:\n  fakegrow [command]\n\nAvailable Commands:\n  sprout      Sprout things\n\nFlags:\n  -h, --help   help for fakegrow\n';;
esac
`,

	// Its "ripen" command, once $FAKE_ARM exists, waits for $FAKE_GATE before
	// answering, then adds --late-flag and touches $FAKE_DONE: a slow
	// re-discovery whose result lands while the test holds a dialog open.
	"fakelate": `case "$1" in
ripen) if [ -n "$FAKE_ARM" ] && [ -e "$FAKE_ARM" ]; then
    i=0; while [ ! -e "$FAKE_GATE" ] && [ $i -lt 200 ]; do sleep 0.05; i=$((i+1)); done
    late=1
  fi
  printf 'Ripen things\n\nUsage:\n  fakelate ripen [flags]\n\nFlags:\n  -h, --help   help for ripen\n      --early-flag   there from the start\n'
  [ -n "$late" ] && printf '      --late-flag    added after the wait\n' && touch "$FAKE_DONE";;
*) printf 'fakelate waits on things\n\nUsage:\n  fakelate [command]\n\nAvailable Commands:\n  ripen       Ripen things\n\nFlags:\n  -h, --help   help for fakelate\n';;
esac
`,

	// Logs every invocation to $FAKE_LOG, so cache tests can prove a run never
	// touched the CLI. Three cobra-style commands, each with one subcommand.
	"fakecache": `[ -n "$FAKE_LOG" ] && echo "$*" >>"$FAKE_LOG"
case "$1" in
alpha|beta|gamma) printf '%s things\n\nUsage:\n  fakecache %s [command]\n\nAvailable Commands:\n  deep        go deeper\n\nFlags:\n  -h, --help   help for %s\n      --%s-only  only for %s\n' "$1" "$1" "$1" "$1" "$1";;
*) printf 'fakecache caches things\n\nUsage:\n  fakecache [command]\n\nAvailable Commands:\n  alpha       first\n  beta        second\n  gamma       third\n\nFlags:\n  -h, --help   help for fakecache\n';;
esac
`,

	// Writes into HOME, XDG_CONFIG_HOME and TMPDIR on every start, like a tool
	// that creates config or caches on first run, and logs the HOME and TMPDIR
	// it saw to $FAKE_LOG.
	"fakewriter": `[ -n "$FAKE_LOG" ] && echo "$HOME $TMPDIR" >>"$FAKE_LOG"
touch "$HOME/.fakewriter-state" "${TMPDIR:-/tmp}/fakewriter-tmp"
mkdir -p "${XDG_CONFIG_HOME:-$HOME/.config}/fakewriter" && touch "${XDG_CONFIG_HOME:-$HOME/.config}/fakewriter/config"
case "$1" in
sync) printf 'Sync things\n\nUsage:\n  fakewriter sync [flags]\n\nFlags:\n  -h, --help   help for sync\n';;
*) printf 'fakewriter writes state\n\nUsage:\n  fakewriter [command]\n\nAvailable Commands:\n  sync        Sync things\n\nFlags:\n  -h, --help   help for fakewriter\n';;
esac
`,

	// Its help lists only "build"; its fish completion script (written by
	// scripts_test.go) also knows "deploy". Logs to $FAKE_LOG.
	"fakescripted": `[ -n "$FAKE_LOG" ] && echo "$*" >>"$FAKE_LOG"
case "$1" in
build) printf 'Build things\n\nUsage:\n  fakescripted build [flags]\n\nFlags:\n  -h, --help   help for build\n';;
*) printf 'fakescripted ships things\n\nUsage:\n  fakescripted [command]\n\nAvailable Commands:\n  build       Build things\n\nFlags:\n  -h, --help   help for fakescripted\n';;
esac
`,

	// Two subcommands that each declare their own --all, like git's commit
	// and diff with --unified.
	"fakesibling": `case "$1" in
commit) printf 'Record changes\n\nUsage:\n  fakesibling commit [flags]\n\nFlags:\n      --all    stage every change\n  -h, --help   help for commit\n';;
diff) printf 'Show changes\n\nUsage:\n  fakesibling diff [flags]\n\nFlags:\n      --all    compare every file\n  -h, --help   help for diff\n';;
*) printf 'fakesibling has siblings\n\nUsage:\n  fakesibling [command]\n\nAvailable Commands:\n  commit      Record changes\n  diff        Show changes\n\nFlags:\n  -h, --help   help for fakesibling\n';;
esac
`,

	// cobra (Go): "Available Commands:" and "Flags:" sections.
	"fakecobra": `case "$1" in
build) cat <<'H'
Build things

Usage:
  fakecobra build [flags]

Flags:
  -h, --help            help for build
  -o, --output string   output file
H
;;
deploy) cat <<'H'
Deploy things

Usage:
  fakecobra deploy [flags]

Flags:
      --dry-run   do not apply
  -h, --help      help for deploy
H
;;
*) cat <<'H'
fakecobra does cobra-style things

Usage:
  fakecobra [command]

Available Commands:
  build       Build things
  deploy      Deploy things

Flags:
  -h, --help      help for fakecobra
  -v, --verbose   verbose output
  -q, --quiet     suppress output
      --no-cache  disable cache
H
;;
esac
`,

	// argparse (Python): subcommands in a positional-arguments block.
	"fakeargp": `case "$1" in
init) printf 'usage: fakeargp init [-h] [--force]\n\nInitialise a project\n\noptions:\n  -h, --help  show this help message and exit\n  --force     overwrite\n';;
run) printf 'usage: fakeargp run [-h] [--jobs N]\n\nRun it\n\noptions:\n  -h, --help  show this help message and exit\n  --jobs N    parallel jobs\n';;
*) printf 'usage: fakeargp [-h] [--config FILE] {init,run} ...\n\nFake argparse tool\n\npositional arguments:\n  {init,run}\n    init      initialise a project\n    run       run it\n\noptions:\n  -h, --help     show this help message and exit\n  --config FILE  config file\n';;
esac
`,

	// clap (Rust): name+version first line, SUBCOMMANDS section.
	"fakeclap": `case "$1" in
add) printf 'fakeclap-add 1.0\nAdd a thing\n\nUSAGE:\n    fakeclap add [OPTIONS] <NAME>\n\nOPTIONS:\n    -h, --help    Print help information\n    -f, --force   Overwrite\n';;
list) printf 'fakeclap-list 1.0\nList things\n\nUSAGE:\n    fakeclap list\n\nOPTIONS:\n    -h, --help    Print help information\n';;
*) printf 'fakeclap 1.0\nA fake clap tool\n\nUSAGE:\n    fakeclap [OPTIONS] <SUBCOMMAND>\n\nOPTIONS:\n    -h, --help       Print help information\n    -V, --version    Print version information\n\nSUBCOMMANDS:\n    add     Add a thing\n    list    List things\n';;
esac
`,

	// A CLI whose --version is slow (like aws or pip, which start an interpreter):
	// a cache hit must never pay for it.
	"fakeslowver": `if [ "$1" = "--version" ]; then sleep 3; echo "fakeslowver 1.0"; exit 0; fi
case "$1" in
alpha) printf 'Alpha thing\n\nFlags:\n  -h, --help   help\n';;
*) printf 'fakeslowver does things\n\nUsage:\n  fakeslowver [command]\n\nAvailable Commands:\n  alpha   Alpha thing\n\nFlags:\n  -h, --help   help\n';;
esac
`,

	// A root help page far taller than the help pane, ending in a marker line,
	// for the help pane's scroll keys.
	"fakelonghelp": `case "$1" in
only) printf 'Only thing\n\nUsage:\n  fakelonghelp only\n\nFlags:\n  -h, --help   help for only\n';;
*) printf 'fakelonghelp has a long help page\n\nUsage:\n  fakelonghelp [command]\n\nAvailable Commands:\n  only        Only thing\n\nFlags:\n  -h, --help   help for fakelonghelp\n\nNotes:\n'
  i=1; while [ "$i" -le 80 ]; do printf '  note line %s\n' "$i"; i=$((i + 1)); done
  printf '  end of the long help\n';;
esac
`,

	// Its "bisect" command's help is a man page, as git's is.
	"fakeman": `case "$1" in
bisect) printf 'FAKEMAN-BISECT(1)              Fake Manual              FAKEMAN-BISECT(1)\n\nNAME\n       fakeman-bisect - Find the bad change\n\nSYNOPSIS\n       fakeman bisect [options]\n\nOPTIONS\n       --first-parent\n           First parent only.\n\nNOTES\n'
  for n in 1 2 3 4 5 6 7 8 9 10 11 12; do printf '       Note %s.\n\n' "$n"; done
  printf '       The prose of the manual.\n\nFake 1.0                       2026-10-17                FAKEMAN-BISECT(1)\n';;
*) printf 'fakeman has man pages\n\nUsage:\n  fakeman [command]\n\nAvailable Commands:\n  bisect      Find the bad change\n\nFlags:\n  -h, --help   help for fakeman\n';;
esac
`,

	// A CLI that never answers: --timeout must bound discovery.
	"fakehang": "exec sleep 600\n",

	// Hangs on its first two calls (the racing --help and -h of the root, as
	// kubectl on a loaded CI runner) and answers after that. Logs to $FAKE_LOG.
	"fakeslowstart": `echo "$*" >>"$FAKE_LOG"
[ "$(wc -l <"$FAKE_LOG")" -le 2 ] && exec sleep 600
case "$1" in
alpha) printf 'alpha things\n\nUsage:\n  fakeslowstart alpha\n\nFlags:\n  -h, --help   help for alpha\n';;
*) printf 'fakeslowstart starts slowly\n\nUsage:\n  fakeslowstart [command]\n\nAvailable Commands:\n  alpha       first\n\nFlags:\n  -h, --help   help for fakeslowstart\n';;
esac
`,

	// Prints errors and exits non-zero for any help request.
	"fakenohelp": "echo 'unknown flag' >&2\nexit 2\n",

	// BSD find (#274): rejects --help and prints only a usage synopsis, with
	// clustered letters, alternatives and a wrapped second form, to stderr.
	"fakebsd": `echo 'fakebsd: illegal option -- -' >&2
echo 'usage: fakebsd [-H | -L | -P] [-EXdsx] [-f path] path ... [expression]' >&2
echo '       fakebsd [-H | -L | -P] [-EXdsx] -f path [path ...] [expression]' >&2
exit 1
`,

	// apt (#65): no help lists an option. Its commands print the general
	// help of the tool they forward to, or fail when the Linux Mint wrapper
	// needs sudo; only the man page names the options (fakeAptMan).
	"fakeapt": `case "$1" in
install) echo 'sudo: a terminal is required to read the password' >&2; exit 1;;
list|show) cat <<'H'
apt 2.6.2 (arm64)
Usage: apt [options] command

Most used commands:
  list - list packages based on package names
  show - show package details
  install - install packages

See apt(8) for more information about the available commands.
H
;;
*) cat <<'H'
Usage: fakeapt command [options]

Commands:
  install          - Install and/or upgrade packages
  list             - List packages handled by the system
  show             - Display detailed information about a package
H
;;
esac
`,

	// The go command (#66): "<cmd> --help" prints a usage line and a pointer
	// to "help <cmd>", whose long text documents the flags as tab-indented
	// rows, one-per-bracket usage options and "The -x flag" prose.
	"fakegotool": `case "$1 $2" in
"help build") printf 'usage: fakegotool build [-o output] [packages]\n\nBuild compiles packages.\n\n\t-race\n\t\tenable data race detection.\n';;
"help tidy") printf 'usage: fakegotool tidy [-e] [-v] [-diff]\n\nTidy tidies.\n\nThe -compat=version flag keeps checksums.\n';;
"build --help"|"tidy --help") printf "usage: fakegotool $1 ...\nRun 'fakegotool help $1' for details.\n"; exit 2;;
*) printf 'Fakegotool manages source.\n\nUsage:\n\n\tfakegotool <command> [arguments]\n\nThe commands are:\n\n\tbuild       compile packages\n\ttidy        tidy modules\n\nUse "fakegotool help <command>" for more information about a command.\n';;
esac
`,

	// fakegotool with twenty commands c01..c20 (#334): each "<cmd> --help"
	// points at "help <cmd>", which documents the flag -only-<cmd>. Logs to
	// $FAKE_LOG.
	"fakegomany": `[ -n "$FAKE_LOG" ] && echo "$*" >>"$FAKE_LOG"
case "$1 $2" in
"help c"*) printf 'usage: fakegomany %s [-x]\n\n\t-only-%s\n\t\tdocumented by help.\n' "$2" "$2";;
"c"*" --help") printf "usage: fakegomany $1 [-x]\nRun 'fakegomany help $1' for details.\n"; exit 2;;
*) printf 'Fakegomany manages source.\n\nUsage:\n\n\tfakegomany <command> [arguments]\n\nThe commands are:\n\n'
   for i in 01 02 03 04 05 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20; do printf '\tc%s         command %s\n' "$i" "$i"; done;;
esac
`,

	// Homebrew style (#276): no command list, only example invocations under
	// "Example usage:" and "Troubleshooting:". Each command's own examples
	// repeat its name, which must not read as children.
	"fakebrew": `case "$1" in
search|install|update|doctor) printf 'Do %s things\n\nExamples:\n  fakebrew %s one\n  fakebrew %s two\n  fakebrew %s three\n' "$1" "$1" "$1" "$1";;
*) printf 'Example usage:\n  fakebrew search TEXT|/REGEX/\n  fakebrew install FORMULA|CASK...\n  fakebrew update\n\nTroubleshooting:\n  fakebrew doctor\n\nFurther help:\n  man fakebrew\n';;
esac
`,

	// git on macOS (#319): each command's help is its man page, rendered by
	// mandoc, which first warns on stderr that it may display it incorrectly.
	"fakemandoc": `case "$1" in
status|reset) echo 'This manpage is not compatible with mandoc(1) and might display incorrectly.' >&2
  up=$(echo "$1" | tr a-z A-Z)
  printf 'FAKEMANDOC-%s(1)        Fake Manual        FAKEMANDOC-%s(1)\n\nNAME\n       fakemandoc-%s - The real %s text\n\nSYNOPSIS\n       fakemandoc %s [--quiet]\n\nOPTIONS\n       --quiet\n           Say less.\n' "$up" "$up" "$1" "$1" "$1";;
*) printf 'usage: fakemandoc <command>\n\nCommands:\n  status\n  reset\n';;
esac
`,

	// bsdtar style (#277): several "-x Word" mode pairs on one row, and
	// one-word descriptions after a gap of spaces.
	"fakebsdtar": `printf 'fakebsdtar: manipulate archive files\nFirst option must be a mode specifier:\n  -c Create  -r Add/Replace  -t List  -u Update  -x Extract\nCommon Options:\n  -v    Verbose\n  -w    Interactive\n'
`,

	// A CLI with one subcommand of each kind treemand doctor reports: a good
	// one, one without flags, one whose help never comes back in time, and
	// one that answers every help form with an error.
	"fakedoctor": `case "$1" in
good) printf 'Good things\n\nUsage:\n  fakedoctor good [flags]\n\nFlags:\n  -h, --help   help for good\n      --fine   all fine\n';;
bare) printf 'Usage:\n  fakedoctor bare\n';;
slow) sleep 8; printf 'Slow things\n';;
broken|help) echo "Error: unknown command \"$1\"" >&2; exit 1;;
*) printf 'fakedoctor checks things\n\nUsage:\n  fakedoctor [command]\n\nAvailable Commands:\n  good        Good things\n  bare        Bare things\n  slow        Slow things\n  broken      Broken things\n\nFlags:\n  -h, --help   help for fakedoctor\n';;
esac
`,

	// Its help fails (a message on stderr, exit 2) until the file $FAKE_FIXED
	// exists, like a CLI with a broken install that the user then repairs.
	"fakebroken": `if [ -n "$FAKE_FIXED" ] && [ -e "$FAKE_FIXED" ]; then
  case "$1" in
  mend) printf 'Mend things\n\nUsage:\n  fakebroken mend [flags]\n\nFlags:\n  -h, --help   help for mend\n';;
  *) printf 'fakebroken works again\n\nUsage:\n  fakebroken [command]\n\nAvailable Commands:\n  mend        Mend things\n\nFlags:\n  -h, --help   help for fakebroken\n';;
  esac
  exit 0
fi
echo "fakebroken: cannot load plugin registry" >&2
exit 2
`,
}

// fakeAptMan is man as it answers for fakeapt. TestApt_* put it first on
// PATH; every other test keeps the real man, for which no fake has a page.
const fakeAptMan = `#!/bin/sh
[ "$1" = fakeapt ] || exit 16
cat <<'M'
FAKEAPT(8)                            APT                           FAKEAPT(8)

NAME
       fakeapt - command-line interface

SYNOPSIS
       fakeapt [-h] [-o=config_string] [-c=config_file] [-t=target_release]
           [-a=architecture] {list | show | install pkg}

DESCRIPTION
       fakeapt provides a high-level commandline interface.
M
`
