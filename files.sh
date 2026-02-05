#!/bin/bash

touch a 
touch \! 
touch \\
touch \"

mkdir -p \`

cp '!' '`'

 if [ "$MOVE_A" = "yes" ]; then mv a '`'
 elif [ "$MOVE_A" = "no" ]; then rm -f a
 fi
