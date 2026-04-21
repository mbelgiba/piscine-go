#!/bin/bash
curl -s https://01yessenov.yu.edu.kz/assets/superhero/all.json | jq -r '.[] | select(.id == 70 ) | .name'
