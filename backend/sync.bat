@echo off
setlocal

REM Source directory (adjust "User" if your username differs)
set "SOURCE_DIR=C:\Users\User\Documents\go\MolecularComplexity-Bioactivity-Correlation"

REM Create target directory structure
rmdir /s /q "%CD%\internal"
mkdir "%CD%\internal" 2>nul

REM Copy individual files
copy /Y "%SOURCE_DIR%\go.mod" "%CD%\go.mod"
copy /Y "%SOURCE_DIR%\go.sum" "%CD%\go.sum"
copy /Y "%SOURCE_DIR%\main.go" "%CD%\main.go"

REM Copy contents of internal\utils (including subdirectories)
xcopy /E /Y /I "%SOURCE_DIR%\internal" "%CD%\internal"

if exist main.exe (
    del main.exe
)

rmdir /s /q temp
mkdir temp

echo Synchronization completed.
