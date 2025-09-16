Program creates a .csv file with the name, status, description, and loaded path of all services installed on device.


Usage:
./serviceBuster.exe -f [filename]

You can include .csv in the filename or not, the program works regardless

I only attached the .go file for this program, so you must manually create the .mod file and package it.
Make sure you have GO installed

To create the mod file:
  "go mod init [filename]"

To package the .go file into a .exe:
  "go build -o [filename].exe"
