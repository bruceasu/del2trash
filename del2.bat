@echo off
REM Batch deletion to the recycle bin, supporting both files and directories.
REM Usage: del2trash.bat file1 dir1 *.txt

if "%~1"=="" (
    echo Usage: %~nx0 fileOrDir1 fileOrDir2 ...
    exit /b 1
)

for %%F in (%*) do (
    if exist "%%~fF\" (
        echo Deleting directory: %%F
        del2trash.exe "%%~fF"
    ) else if exist "%%~fF" (
        echo Deleting file: %%F
        del2trash.exe "%%~fF"
    ) else (
        echo Not found: %%F
    )
)

