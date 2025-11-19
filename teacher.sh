#!/bin/bash

CRITICAL_INTERVIEW=$(find the-final-cl-test/mystery/interviews/ -name "interview-699607" | grep -oE '[0-9]+' | head -n 1)

echo $CRITICAL_INTERVIEW

head the-final-cl-test/mystery/interviews/interview-699607

echo $MAIN_SUSPECT