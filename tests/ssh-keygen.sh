#!/usr/bin/env bash

echo "ssh-keygen $*" >>"$SMOKE_LOG"
while (($#)); do
	case $1 in
	-C) comment=$2 ;;
	-f) file=$2 ;;
	esac
	shift
done
echo smoke-private-key >"$file"
echo "ssh-ed25519 AAAAsmoke $comment" >"$file.pub"
