#!/bin/bash

head -n 20 ./the-final-cl-test/mystery/people

grep "CLUE" ./the-final-cl-test/mystery/crimescene

grep -wFf ./the-final-cl-test/mystery/memberships/AAA ./the-final-cl-test/mystery/memberships/Delta_SkyMiles | grep -wFf ./the-final-cl-test/mystery/memberships/Terminal_City_Library | grep -wFf ./the-final-cl-test/mystery/memberships/Museum_of_Bash_History > common_text.txt

grep "Annabel" ./the-final-cl-test/mystery/people

head -n 26 ./the-final-cl-test/mystery/streets/Hart_Place | tail -n 1 

head -n 176 ./the-final-cl-test/mystery/streets/Haley_Street | tail -n 1

head  ./the-final-cl-test/mystery/interviews/interview-871877 #> interview.txt