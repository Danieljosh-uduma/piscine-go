#!/bin/bash

COUNT=$(ls -F . | wc -l)
echo $((COUNT + 1))