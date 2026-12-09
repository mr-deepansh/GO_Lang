@echo off
REM =============================================================================
REM Go Engineering Mastery - Format & Lint Script (Windows CMD)
REM =============================================================================

if "%1"=="" goto help
if "%1"=="format" goto format
if "%1"=="lint" goto lint
if "%1"=="lint-full" goto lint-full
if "%1"=="test" goto test
if "%1"=="install-tools" goto install-tools
goto help

:format
echo Formatting Go code...
gofmt -s -w .
echo Organizing imports...
goimports -w -local github.com/mr-deepansh/go-mastery .
echo [OK] Code formatted successfully
goto end

:lint
echo Running golangci-lint (fast mode)...
golangci-lint run --fast --config=.golangci.yml ./...
goto end

:lint-full
echo Running golangci-lint (full analysis)...
golangci-lint run --config=.golangci.yml ./...
goto end

:test
echo Running tests with race detector...
go test -v -race -cover ./...
goto end

:install-tools
echo Installing Go development tools...
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/tools/gopls@latest
echo [OK] All tools installed successfully
goto end

:help
echo ==========================================================
echo        GOLANG ENGINEERING MASTERY - COMMANDS
echo ==========================================================
echo.
echo   format        Format all code (gofmt + goimports)
echo   lint          Run golangci-lint (fast mode)
echo   lint-full     Run golangci-lint (full analysis)
echo   test          Run all unit tests with race detector
echo   install-tools Install all required tools
echo ==========================================================
goto end

:end
