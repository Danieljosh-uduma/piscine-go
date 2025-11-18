#!/bin/bash

curl https://acad.learn2earn.ng/assets/superhero/all.json | jq --argjson target "$HERO_ID" -r ' .[] | select(.id == $target) | .connections.relatives | @json ' | sed 's/"//'