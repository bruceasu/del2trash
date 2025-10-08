@echo off
setlocal
set CWD=%CD%
cd /d "%~dp0"
if exist del2trash.exe del /q del2trash.exe
go build -o del2trash.exe del2trash.go
call cpFile del2trash.exe c:\green
call cpFile del2.bat c:\green
cd %CWD%
endlocal
