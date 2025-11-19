#!/bin/bash

CRITICAL_INTERVIEW=$(head -n 179 training/mystery/streets/Buckingham_Place | tail -n 1 | grep -oE '[0-9]+' | head -n 1)

echo $CRITICAL_INTERVIEW

head training/mystery/interviews/interview-$CRITICAL_INTERVIEW

echo $MAIN_SUSPECT