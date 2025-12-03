@echo off
echo Network Scanner
echo ===============
echo.
echo Make sure you have Go installed and run 'go build -o network-scanner.exe main.go' first
echo.
if exist network-scanner.exe (
    echo Available commands:
    echo   network-scanner discover [network]    - Discover devices on network
    echo   network-scanner scan ^<ip^>             - Scan ports on specific IP  
    echo   network-scanner full [network]        - Full scan (discover + ports)
    echo.
    echo Examples:
    echo   network-scanner discover
    echo   network-scanner scan 192.168.1.1
    echo   network-scanner full
    echo.
    set /p cmd="Enter command: "
    network-scanner.exe %cmd%
) else (
    echo ERROR: network-scanner.exe not found!
    echo Please run: go build -o network-scanner.exe main.go
)
pause
