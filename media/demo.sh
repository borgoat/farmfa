# Sourced by media/*.tape before recording: a throwaway oracle, players and Tocs,
# so recordings never touch your own Tocs, tmux, clipboard or oracle.
# Needs farmfa, ssh-keygen and tmux on PATH. Entry point: make media.

tmux -L farmfa-demo kill-server 2>/dev/null
demo=$(mktemp -d /tmp/farmfa-demo.XXXX)
cd "$demo" || return

# Each player has their own home, with an SSH key where farmfa looks by default.
unset XDG_CONFIG_HOME
for p in alice bob carol; do
  mkdir -p "$p/.ssh"
  ssh-keygen -q -t ed25519 -N '' -C "$p" -f "$p/.ssh/id_ed25519"
  cp "$p/.ssh/id_ed25519.pub" "$p.pub"
done

# A clipboard that goes nowhere: farmfa copies the TOTP it reveals.
mkdir bin
for c in pbcopy clip wl-copy xclip; do printf '#!/bin/sh\ncat >/dev/null\n' >"bin/$c"; chmod +x "bin/$c"; done
export PATH="$demo/bin:$PATH"

export FARMFA_ADDRESS=http://127.0.0.1:18089
farmfa server --bind-address 127.0.0.1:18089 >/dev/null 2>&1 &

cat >rc <<'RC'
PS1="$PLAYER \$ " PS2="  "
# The join token on Alice's screen, as she would paste it in a chat.
token() { tmux -L farmfa-demo capture-pane -p -J -t demo:0.0 | grep -o 'http[^ ]*#age1[a-z0-9]*' | head -1; }
# Types Bob's join command at his prompt, token included, once the prompt is back.
prefill_join() { tmux -L farmfa-demo run-shell -b "sleep 0.5; tmux -L farmfa-demo send-keys -t demo:0.1 'farmfa session join $(token)'"; }
RC
export PLAYER=alice HOME="$demo/alice"
PS1="alice \$ " PS2="  "

# Two groups dealt to Alice, Bob and Carol, imported by Alice and Bob.
demo_deal() {
  echo HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ | farmfa dealer -t 2 -c "AWS root" \
    -p "alice=$(cat alice.pub)" -p "bob=$(cat bob.pub)" -p "carol=$(cat carol.pub)" >tocs.json
  echo JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP | farmfa dealer -t 2 -c "GitHub org" \
    -p "alice=$(cat alice.pub)" -p "carol=$(cat carol.pub)" >tocs-github.json
  HOME="$demo/alice" farmfa toc import tocs.json >/dev/null
  HOME="$demo/alice" farmfa toc import tocs-github.json >/dev/null
  HOME="$demo/bob" farmfa toc import tocs.json >/dev/null
}

# Alice on top, Bob below.
demo_tmux() {
  local t="tmux -L farmfa-demo"
  $t -f /dev/null new-session -d -s demo -x 200 -y 50 "env PLAYER=alice HOME=$demo/alice bash --rcfile $demo/rc -i"
  $t split-window -v -t demo "env PLAYER=bob HOME=$demo/bob bash --rcfile $demo/rc -i"
  $t set -g status off \; set -g pane-border-status top \; set -g pane-border-format ' #{pane_title} ' \; set -s escape-time 0
  $t select-pane -t demo:0.1 -T 'Bob, a constituent' \; select-pane -t demo:0.0 -T 'Alice, the applicant' \; select-pane -t demo:0.0
  $t attach -t demo
}
