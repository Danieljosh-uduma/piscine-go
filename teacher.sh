#!/bin/bash

CRITICAL_INTERVIEW=$(head -n 179 the-final-cl-test/mystery/streets/Buckingham_Place | tail -n 1 | grep -oE '[0-9]+' | head -n 1)

echo $CRITICAL_INTERVIEW

head the-final-cl-test/mystery/interviews/interview-$CRITICAL_INTERVIEW

echo $MAIN_SUSPECT