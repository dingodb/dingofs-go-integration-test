#!/bin/bash
# Only the ordinary cluster40 helper transport. Keep environment lock channels independent.
case " $* " in
  *" --internal-environment "*|*" --internal-regression "*) ;;
  *" dingofs@10.220.32.4"[012]" "*) exec /usr/bin/ssh -o ControlMaster=auto -o ControlPersist=30 -o "ControlPath=$DINGOFS_MUX/%C" "$@" ;;
esac
exec /usr/bin/ssh "$@"
