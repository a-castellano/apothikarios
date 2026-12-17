#!/usr/bin/zsh -f
# Checks the completion that the apothikarios package installs (decision
# 0014) in the real shells: it starts each one given as an argument (bash,
# zsh, fish) in a terminal of its own, types the start of a command, presses
# the tab key and then Enter, and checks the arguments that the shell runs
# the command with. packaging/install-test.sh runs it, as root, in the
# container where it has installed the package.
#
# The command that runs after Enter is a replacement of apothikarios, first
# in the PATH, that only writes down its arguments. The requests of the
# completion scripts still go to the installed executable.
#
# Written by an AI agent (Claude).

zmodload zsh/zpty

work=$(mktemp -d)
trap 'rm -rf $work' EXIT
mkdir $work/bin $work/directory
arguments=$work/arguments

cat >$work/bin/apothikarios <<SCRIPT
#!/bin/bash
if [[ "\$1" == __complete ]]; then
  exec /usr/bin/apothikarios "\$@"
fi
printf '%s\n' "\$@" >$arguments
SCRIPT
chmod +x $work/bin/apothikarios

# A configuration whose names need quoting in a shell. Each mirror has an
# origin of its own, since two mirrors cannot share it.
configuration=$work/config.yaml
{
  print 'api:\n  url: http://localhost:8080\nmirrors:'
  number=0
  for name in 'nodejs' '"with space"' '"a:colon"' '"it'\''s"' "'dq\"x'" '"do$lar"'; do
    number=$((number + 1))
    print -r -- "  $name:"
    print "    original_repo:"
    print "      url: http://repo$number.example.com/debian"
    print "      distribution: stable"
    print "      components: [main]"
    print "    snapshot_trigger: snapshot_on_new_packages"
  done
} >$configuration
/usr/bin/apothikarios config check --config $configuration || exit 1

# Each case is what is typed before the tab key, "=>", and the arguments that
# the command gets, separated by "|". The shells start in a directory that
# only holds the file onlyfile, which nothing must suggest. A configuration
# that does not exist leaves the names as they were typed.
touch $work/directory/onlyfile
cases=(
  'mirror insp=>mirror|inspect'
  'mirror list --out=>mirror|list|--output'
  'mirror inspect nod=>mirror|inspect|nodejs'
  'mirror inspect with=>mirror|inspect|with space'
  'mirror inspect a:c=>mirror|inspect|a:colon'
  'mirror inspect it=>mirror|inspect|it'\''s'
  'mirror inspect dq=>mirror|inspect|dq"x'
  'mirror inspect do=>mirror|inspect|do$lar'
  'snapshot create lo=>snapshot|create|local-repo'
  'snapshot create mirror nod=>snapshot|create|mirror|nodejs'
  'mirror list --output only=>mirror|list|--output|only'
  '--config only=>--config|only'
  '--config /nonexistent mirror insp=>--config|/nonexistent|mirror|inspect'
  '--config /nonexistent mirror inspect nod=>--config|/nonexistent|mirror|inspect|nod'
)

# How each shell is started. A login shell of bash loads bash-completion,
# and an interactive zsh runs compinit in Ubuntu.
typeset -A shell_commands
shell_commands=(bash 'bash --login -i' zsh 'zsh -i' fish 'fish -i')

# Without a .zshrc, zsh asks the new user to create one instead of starting.
touch ${ZDOTDIR:-$HOME}/.zshrc

export APOTHIKARIOS_CONFIG=$configuration PATH=$work/bin:$PATH TERM=xterm

# drain discards what the shell has written to its terminal, which would
# block it once the terminal is full.
drain() {
  local output
  while zpty -rt terminal output 2>/dev/null; do :; done
}

# press types a line, presses the tab key and Enter, and prints the arguments
# that the command got. The second argument is how many seconds the shell has
# for each step.
press() {
  rm -f $arguments
  zpty -wn terminal "apothikarios $1"$'\t'
  sleep $2
  drain
  zpty -wn terminal $'\r'
  sleep $2
  drain
  [[ -f $arguments ]] && paste -sd'|' $arguments
}

failures=0
cd $work/directory
for shell in "$@"; do
  zpty terminal "stty rows 50 cols 200; exec $shell_commands[$shell]"
  sleep 2
  drain
  for case in $cases; do
    typed=${case%%=>*}
    want=${case#*=>}
    # A slow machine, or a shell that is still starting, gets more time.
    for seconds in 0.5 2 5 10; do
      got=$(press "$typed" $seconds)
      [[ "$got" == "$want" ]] && break
    done
    if [[ "$got" == "$want" ]]; then
      print -r -- "$shell: apothikarios $typed<TAB> runs $got"
    else
      print -r -- "$shell: apothikarios $typed<TAB> runs \"$got\", want \"$want\"" >&2
      failures=$((failures + 1))
    fi
  done
  zpty -d terminal
done
exit $((failures > 0))
