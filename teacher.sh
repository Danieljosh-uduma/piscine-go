#!/bin/bash

CRITICAL_INTERVIEW=$(grep -H "license" mystery/interviews/* | grep "L337" | cut -f1 -d ":" | rev | cut -f1 -d "-" | rev)

echo  $CRITICAL_INTERVIEW

head mystery/interviews/interview-$CRITICAL_INTERVIEW

echo $MAIN_SUSPECT