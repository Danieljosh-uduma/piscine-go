#!/bin/bash

COUNT=$(find . -type f | wc -l)
echo $((COUNT + 1))