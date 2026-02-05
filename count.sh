#!/bin/bash

tf=$(find . | wc -l)
calc=$((tf*5))
printf "\t\vTotal files * 5: %d\v\n" "$calc"

