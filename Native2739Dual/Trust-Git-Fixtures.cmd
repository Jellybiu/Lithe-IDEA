@echo off
setlocal EnableExtensions DisableDelayedExpansion

rem Check both repositories before changing the current user's Git config.
for %%I in ("%~dp0Native2739Dual") do set "FIXTURE_DIR=%%~fI"
call :check_fixtures
if not errorlevel 1 goto found

for %%I in ("%~dp0.") do set "FIXTURE_DIR=%%~fI"
call :check_fixtures
if errorlevel 1 goto fixtures_missing

:found
for %%G in (git.exe) do set "GIT_EXE=%%~$PATH:G"
if not defined GIT_EXE if exist "%ProgramFiles%\Git\cmd\git.exe" set "GIT_EXE=%ProgramFiles%\Git\cmd\git.exe"
if not defined GIT_EXE if exist "%LocalAppData%\Programs\Git\cmd\git.exe" set "GIT_EXE=%LocalAppData%\Programs\Git\cmd\git.exe"
if not defined GIT_EXE if not "%ProgramFiles(x86)%"=="" if exist "%ProgramFiles(x86)%\Git\cmd\git.exe" set "GIT_EXE=%ProgramFiles(x86)%\Git\cmd\git.exe"
if not defined GIT_EXE goto git_missing
"%GIT_EXE%" --version >nul
if errorlevel 1 goto git_missing

set "RESULT=0"
set "REPO_TO_TRUST=%REPO_A:\=/%"
call :trust_repo
if errorlevel 1 set "RESULT=1"
set "REPO_TO_TRUST=%REPO_B:\=/%"
call :trust_repo
if errorlevel 1 set "RESULT=1"

echo(
echo A branches ^(expected: main and only-A^)
"%GIT_EXE%" --no-pager -C "%REPO_A%" branch --list
if errorlevel 1 set "RESULT=1"
echo(
echo B branches ^(expected: main and only-B^)
"%GIT_EXE%" --no-pager -C "%REPO_B%" branch --list
if errorlevel 1 set "RESULT=1"

echo(
if "%RESULT%"=="0" (
    echo Success. Reopen Native2739Dual in Lithe and check B/f.txt.
) else (
    echo Failed. See the Git messages above.
)
pause
exit /b %RESULT%

:check_fixtures
set "REPO_A=%FIXTURE_DIR%\A"
set "REPO_B=%FIXTURE_DIR%\B"
if not exist "%REPO_A%\.git\HEAD" exit /b 1
if not exist "%REPO_A%\.git\refs\heads\only-A" exit /b 1
if not exist "%REPO_B%\.git\HEAD" exit /b 1
if not exist "%REPO_B%\.git\refs\heads\only-B" exit /b 1
exit /b 0

:trust_repo
"%GIT_EXE%" config --global --fixed-value --get-all safe.directory "%REPO_TO_TRUST%" >nul
if errorlevel 2 goto config_failed
if not errorlevel 1 exit /b 0
"%GIT_EXE%" config --global --add safe.directory "%REPO_TO_TRUST%"
if errorlevel 1 goto config_failed
exit /b 0

:config_failed
echo Could not update Git safe.directory for "%REPO_TO_TRUST%".
exit /b 1

:fixtures_missing
echo Could not find both Git fixtures, A ^(only-A^) and B ^(only-B^).
echo Fully extract the ZIP, then put this script next to README.txt
echo or next to A and B inside Native2739Dual and try again.
pause
exit /b 1

:git_missing
echo Git for Windows was not found or could not start.
echo Install Git for Windows and make sure git.exe is on PATH, then try again.
pause
exit /b 1
